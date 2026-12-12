package slim

import (
	"errors"
	"fmt"
	"time"
)

// Item is an authoritative exact-target read from a backlog peer.
// A shared deployment must supply independent remote custody evidence.
type Item struct {
	Canonical                    string
	Eligible, Shared, RemoteHeld bool
}

func (s *state) authorized(r *Run, now time.Time) bool {
	if r.Plan.Item == "" {
		return true
	}
	v, ok := s.Claims[r.Plan.Item]
	return ok && v.Key == r.Key && v.Fence == r.Fence && v.Expiry.After(now)
}

// Acquire binds the canonical provider/project/kind/id to this run.
func (c *Controller) Acquire(key string, item Item, ttl time.Duration) error {
	return c.update(func(s *state) error {
		r := s.lookup(key)
		now := c.now()
		if r == nil || r.Phase != "pending" || item.Canonical == "" || item.Canonical != r.Plan.Item || ttl <= 0 {
			return errors.New("wrong target or inactive request")
		}
		if !item.Eligible {
			r.finish(now, "completed", "no-work")
			return nil
		}
		if item.Shared && !item.RemoteHeld {
			r.Reason = "remote ownership unconfirmed"
			r.emit(now, "held", r.Reason)
			return nil
		}
		old, ok := s.Claims[item.Canonical]
		if ok && (old.Expiry.After(now) || s.lookup(old.Key).unresolved()) {
			return errors.New("already owned")
		}
		if s.Claims == nil {
			s.Claims = map[string]Claim{}
		}
		r.ClaimKey = item.Canonical
		r.Fence = id()
		s.Claims[r.ClaimKey] = Claim{Key: key, Fence: r.Fence, Expiry: now.Add(ttl)}
		r.emit(now, "claim", r.ClaimKey)
		return nil
	})
}

// Lease renews a live generation or releases it with ttl zero.
func (c *Controller) Lease(key, fence string, ttl time.Duration) error {
	return c.update(func(s *state) error {
		r := s.lookup(key)
		if r == nil || r.Fence != fence || fence == "" || !s.authorized(r, c.now()) {
			return errors.New("stale lease")
		}
		v := s.Claims[r.ClaimKey]
		if ttl > 0 {
			v.Expiry = c.now().Add(ttl)
			s.Claims[r.ClaimKey] = v
			return nil
		}
		if r.unresolved() {
			return errors.New("unresolved effect")
		}
		delete(s.Claims, r.ClaimKey)
		r.Fence = ""
		return nil
	})
}

// Evidence is refreshed by a trusted code peer before every publication.
type Evidence struct {
	Head, Base, ReviewHead, ReviewBase, TestHead, Reviewer, Writer, CI string
	Approved, Merged                                                   bool
	Findings                                                           int
}

func (e Evidence) check(action string) error {
	switch {
	case e.Head == "" || e.Base == "" || e.ReviewHead != e.Head || e.ReviewBase != e.Base || e.TestHead != e.Head:
		return errors.New("stale revision")
	case !e.Approved:
		return errors.New("missing review")
	case e.Reviewer == "" || e.Reviewer == e.Writer:
		return errors.New("wrong reviewer")
	case e.Findings != 0:
		return errors.New("unresolved findings")
	case e.CI != "green":
		return fmt.Errorf("checks %s", e.CI)
	case action == "close" && !e.Merged:
		return errors.New("merge not confirmed")
	}
	return nil
}

// Publisher is a trusted, operator-supplied adapter. Lookup never writes.
// Write must condition the mutation on the pinned target and revision.
type Publisher interface {
	Observe(item string) (Evidence, error)
	Write(Effect) (string, error)
	Lookup(Effect) (string, error)
}

func (r *Run) unresolved() bool {
	return len(r.Effects) > 0 && r.Effects[len(r.Effects)-1].Receipt == ""
}

// Publish drives one effect. A lost reply can only trigger lookup, never
// another write. The provider call runs outside the snapshot transaction.
func (c *Controller) Publish(key string, peer Publisher) error {
	var effect Effect
	var recoverOnly bool
	err := c.update(func(db *state) error {
		r := db.lookup(key)
		if r == nil || !r.Active() {
			return errors.New("inactive request")
		}
		if r.unresolved() {
			effect = r.Effects[len(r.Effects)-1]
			recoverOnly = true
			return nil
		}
		stage := r.Plan.find(r.Current)
		if stage.Publish == "" || !db.authorized(r, c.now()) {
			return errors.New("no authorized publication")
		}
		if err := stage.placement(r.Plan, c.offer); err != nil {
			return err
		}
		observed, err := peer.Observe(r.ClaimKey)
		if err != nil {
			return err
		}
		if r.Plan.Reviewer != "" && r.Plan.Reviewer != observed.Reviewer {
			return errors.New("wrong reviewer")
		}
		if err := observed.check(stage.Publish); err != nil {
			return err
		}
		if head, ok := r.value(stage.Inputs["head"]); !ok || head != observed.Head {
			return errors.New("candidate changed")
		}
		if !db.authorized(r, c.now()) {
			return errors.New("expired claim")
		}
		effect = Effect{ID: id(), Item: r.ClaimKey, Action: stage.Publish, Head: observed.Head, Base: observed.Base}
		r.Effects = append(r.Effects, effect)
		r.Phase = "reconciling"
		r.emit(c.now(), "intent", effect.Action+" "+effect.ID+" "+effect.Head)
		return nil
	})
	if err != nil {
		return err
	}
	var receipt string
	if recoverOnly {
		receipt, err = peer.Lookup(effect)
	} else {
		receipt, err = peer.Write(effect)
	}
	if err != nil || receipt == "" {
		return errors.New("unresolved publication")
	}
	return c.update(func(db *state) error {
		r := db.lookup(key)
		if r == nil || !r.unresolved() || r.Effects[len(r.Effects)-1].ID != effect.ID {
			return errors.New("stale receipt")
		}
		r.Effects[len(r.Effects)-1].Receipt = receipt
		r.emit(c.now(), "receipt", receipt)
		r.move(c.now(), r.Plan.find(r.Current).Next, effect.Action)
		return nil
	})
}
