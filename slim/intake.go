package slim

import (
	"crypto/hmac"
	"crypto/sha256"
	"errors"
	"fmt"
	"strconv"
	"time"
)

// Schedule remembers the last accounted boundary, including disabled periods.
type Schedule struct {
	Boundary  time.Time
	Every     time.Duration
	RetainAll bool
}

// Tick records elapsed intervals and admissions atomically.
func (c *Controller) Tick(cfg Schedule, enabled bool) (keys []string, err error) {
	if cfg.Every <= 0 {
		return nil, errors.New("invalid interval")
	}
	err = c.update(func(s *state) error {
		if s.Schedule == nil {
			s.Schedule = &cfg
		}
		q := s.Schedule
		now := c.now()
		elapsed := int(now.Sub(q.Boundary) / q.Every)
		if elapsed < 1 {
			return nil
		}
		first := 1
		if !q.RetainAll {
			first = elapsed
		}
		if enabled && !s.Paused && !s.Retired {
			for i := first; i <= elapsed; i++ {
				key := "tick/" + strconv.FormatInt(q.Boundary.Add(q.Every*time.Duration(i)).UnixNano(), 10)
				if _, e := s.submit(now, "timer", key, ""); e != nil {
					return e
				}
				keys = append(keys, key)
			}
		}
		q.Boundary = q.Boundary.Add(q.Every * time.Duration(elapsed))
		return nil
	})
	return
}

// Intake sets the durable admission switch. Active work may drain.
func (c *Controller) Intake(enabled bool) error {
	return c.update(func(s *state) error {
		if s.Retired && enabled {
			return errors.New("intake retired")
		}
		s.Paused = !enabled
		return nil
	})
}

// Refill counts pending receipts toward capacity and never overrides pause.
func (c *Controller) Refill(capacity, desired int, items []string) (keys []string, err error) {
	err = c.update(func(s *state) error {
		if s.Paused || s.Retired {
			return nil
		}
		slots := min(capacity, desired)
		for _, r := range s.Runs {
			if r.Active() {
				slots--
			}
		}
		for _, item := range items {
			if slots <= 0 {
				break
			}
			key := "refill/" + item
			if s.lookup(key) != nil {
				continue
			}
			if _, e := s.submit(c.now(), "refill", key, item); e != nil {
				return e
			}
			keys = append(keys, key)
			slots--
		}
		return nil
	})
	return
}

// Deliver verifies the signed envelope before deduplicating and admitting a
// subscribed project. One controller represents one recipient.
func (c *Controller) Deliver(secret, signature []byte, delivery, project, body, subscribed string) error {
	mac := hmac.New(sha256.New, secret)
	_, _ = fmt.Fprintf(mac, "%q %q %q", delivery, project, body)
	if len(secret) == 0 || !hmac.Equal(mac.Sum(nil), signature) {
		return errors.New("invalid signature")
	}
	return c.update(func(s *state) error {
		if s.Deliveries == nil {
			s.Deliveries = map[string]string{}
		}
		sum := digest(signature)
		if old, ok := s.Deliveries[delivery]; ok {
			if sum != old {
				return errors.New("delivery conflict")
			}
			return nil
		}
		s.Deliveries[delivery] = sum
		if project != subscribed {
			return nil
		}
		_, err := s.submit(c.now(), "event", "event/"+delivery, body)
		return err
	})
}

// Retire refuses to transfer intake with unresolved work.
func (c *Controller) Retire() error {
	return c.update(func(s *state) error {
		if s.Retired {
			return errors.New("already retired")
		}
		for _, r := range s.Runs {
			if r.Active() {
				return fmt.Errorf("pending %s", r.Key)
			}
		}
		if len(s.Claims) != 0 {
			return errors.New("claims remain")
		}
		s.Retired = true
		s.Paused = true
		return nil
	})
}

// Claim is the current item owner, with an opaque generation fence.
type Claim struct {
	Key, Fence string
	Expiry     time.Time
}

// Effect records intent before attempting any external change.
type Effect struct{ ID, Action, Item, Base, Head, Receipt string }
