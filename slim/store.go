package slim

import (
	"bytes"
	"crypto/rand"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sync"
	"time"

	"github.com/goobers/goobers/internal/platform/durability"
	"github.com/goobers/goobers/internal/platform/lock"
)

// Controller serializes transitions. Only durable snapshots can produce replies.
// Keep a single controller per local disk. Workers never mount this directory.
type Controller struct {
	mu           sync.Mutex
	owner        *lock.Handle
	root         string
	now          func() time.Time
	offer        Resources
	initializing bool
}

type state struct {
	Version    int
	Active     Plan
	Runs       []*Run
	Paused     bool
	Schedule   *Schedule
	Deliveries map[string]string
	Claims     map[string]Claim
	Retired    bool
}

func id() string { return rand.Text() }

// Open acquires exclusive custody and verifies the snapshot before serving.
// The supplied clock is only for local fault tests. Pass nil in production.
func Open(root string, offer Resources, clock func() time.Time) (*Controller, error) {
	if clock == nil {
		clock = time.Now
	}
	if err := os.MkdirAll(root, 0700); err != nil {
		return nil, err
	}
	h, err := lock.TryAcquire(filepath.Join(root, "owner"))
	if err != nil {
		return nil, err
	}
	c := &Controller{owner: h, root: root, offer: offer, now: clock}
	info, err := h.File().Stat()
	if err != nil {
		_ = c.Close()
		return nil, err
	}
	c.initializing = info.Size() == 0
	err = c.update(func(s *state) error {
		for _, r := range s.Runs {
			if r.Pin != r.Plan.ID() {
				return fmt.Errorf("%s: damaged generation", r.ID)
			}
			for _, e := range r.Events {
				for _, hash := range e.Artifacts {
					if _, err := c.blob(hash); err != nil {
						return err
					}
				}
			}
		}
		return nil
	})
	if err == nil && c.initializing {
		_, err = h.File().WriteString("slim.v1")
		if err == nil {
			err = h.File().Sync()
		}
		c.initializing = false
	}
	if err != nil {
		_ = c.Close()
		return nil, err
	}
	return c, nil
}

// Close hands off custody. Old handles remain fenced.
func (c *Controller) Close() error {
	c.mu.Lock()
	defer c.mu.Unlock()
	err := c.owner.Release()
	c.owner = nil
	return err
}

func (c *Controller) update(f func(*state) error) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.owner == nil {
		return errors.New("controller closed")
	}
	path := filepath.Join(c.root, "state")
	data, err := os.ReadFile(path)
	s := &state{Version: 1}
	if err == nil {
		hash, body, ok := bytes.Cut(data, []byte("\n"))
		if !ok || string(hash) != digest(body) {
			return errors.New("corrupt state checksum")
		}
		s = &state{}
		if err := json.Unmarshal(body, s); err != nil {
			return err
		}
		if s.Version != 1 {
			return fmt.Errorf("unsupported journal version %d", s.Version)
		}
	} else if !errors.Is(err, os.ErrNotExist) || !c.initializing {
		return err
	}
	if _, e := os.Stat(filepath.Join(c.root, "migrating")); !errors.Is(e, os.ErrNotExist) {
		return errors.New("incomplete migration")
	}
	if err := f(s); err != nil {
		return err
	}
	for item, claim := range s.Claims {
		if r := s.lookup(claim.Key); r != nil && !r.Active() && !r.unresolved() {
			delete(s.Claims, item)
			r.Fence = ""
		}
	}
	body, err := json.Marshal(s)
	if err != nil {
		return err
	}
	next := append([]byte(digest(body)+"\n"), body...)
	if bytes.Equal(data, next) {
		return nil
	}
	return durability.WriteFileAtomic(path, next, 0600)
}

func (c *Controller) blob(hash string) ([]byte, error) {
	if len(hash) != 64 || !filepath.IsLocal(hash) {
		return nil, errors.New("invalid digest")
	}
	b, err := os.ReadFile(filepath.Join(c.root, hash))
	if err != nil || digest(b) != hash {
		return nil, fmt.Errorf("missing or corrupt artifact digest %s", hash)
	}
	return b, nil
}

// Apply validates a complete generation and swaps only the active pin.
func (c *Controller) Apply(p Plan) error {
	if err := p.Validate(c.offer); err != nil {
		return err
	}
	return c.update(func(s *state) error {
		if s.Active.Name != "" && s.Active.Name != p.Name {
			return errors.New("use a separate store for another factory")
		}
		s.Active = p
		return nil
	})
}

// Run includes a receipt, frozen plan and the complete ordered history.
type Run struct {
	ID, Key, Actor, Payload, Pin   string
	Plan                           Plan
	Phase, Reason, Current, Status string
	Events                         []Event
	Visits                         map[string]int
	Outputs                        map[string]map[string]any
	Attempt                        int
	Ready                          time.Time
	Jobs                           []*Job
	Decisions                      map[string]Decision
	CancelKey, SavedHead           string
	Infra                          int
	ClaimKey, Fence                string
	Effects                        []Effect
}

// Event is a durable fact. Seq doubles as the exclusive resume cursor.
type Event struct {
	Seq                 int
	Time                time.Time
	Stage, Kind, Detail string
	Visit, Attempt      int
	Outputs             map[string]any
	Artifacts           map[string]string
}

func (r *Run) emit(now time.Time, kind, detail string) *Event {
	r.Events = append(r.Events, Event{Seq: len(r.Events) + 1, Time: now, Stage: r.Current, Visit: r.Visits[r.Current], Attempt: r.Attempt, Kind: kind, Detail: detail})
	return &r.Events[len(r.Events)-1]
}

func (s *state) lookup(key string) *Run {
	for _, r := range s.Runs {
		if r.Key == key {
			return r
		}
	}
	return nil
}

func (s *state) submit(now time.Time, actor, key, payload string) (*Run, error) {
	if actor == "" || key == "" || s.Active.Start == "" {
		return nil, errors.New("apply a plan and supply actor and key")
	}
	if r := s.lookup(key); r != nil {
		if r.Actor != actor || r.Payload != payload {
			return nil, errors.New("submission conflict")
		}
		return r, nil
	}
	if s.Active.Capacity > 0 {
		free := s.Active.Capacity
		for _, run := range s.Runs {
			if run.Active() {
				free--
			}
		}
		if free <= 0 {
			return nil, errors.New("capacity exhausted")
		}
	}
	if s.Paused || s.Retired {
		return nil, errors.New("intake paused")
	}
	r := &Run{ID: id(), Key: key, Actor: actor, Payload: payload, Plan: s.Active, Pin: s.Active.ID(), Phase: "pending", Current: s.Active.Start, Visits: map[string]int{}, Outputs: map[string]map[string]any{}, Decisions: map[string]Decision{}}
	r.emit(now, "accepted", r.Pin)
	s.Runs = append(s.Runs, r)
	return r, nil
}

// Submit binds the request key to its authenticated caller and payload.
func (c *Controller) Submit(actor, key, payload string) (r *Run, err error) {
	err = c.update(func(s *state) error { var e error; r, e = s.submit(c.now(), actor, key, payload); return e })
	return
}

// Inspect returns a detached view. Use len(Events) as the next cursor.
func (c *Controller) Inspect(key string) (r *Run, err error) {
	err = c.update(func(s *state) error {
		r = s.lookup(key)
		if r == nil {
			return errors.New("unknown request")
		}
		return nil
	})
	return
}
