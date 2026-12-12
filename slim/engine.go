package slim

import (
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"github.com/goobers/goobers/internal/fanout"
	"github.com/goobers/goobers/internal/platform/durability"
	"github.com/goobers/goobers/internal/workflow"
)

// Job carries only the inputs of the assigned attempt. Token fences all replies.
type Job struct {
	Key, Token, Worker, Arm, Status, ChildState string
	Item                                        json.RawMessage
	ItemDigest                                  string
	Outputs                                     map[string]any
	Stage                                       Stage
	Role                                        Role
	Visit, Attempt                              int
	Deadline                                    time.Time
	Inputs                                      map[string]any
	Blobs                                       map[string][]byte
}

// Result separates infrastructure rejection from a negative work result.
type Result struct {
	Status, Reason, Choice string
	Reset                  time.Time
	Escalate               bool
	Outputs                map[string]any
	Artifacts              map[string][]byte
}

// Decision addresses one occurrence, even when a graph loops.
type Decision struct {
	Stage, Actor, Answer, Reason string
	Visit                        int
	Override                     bool
}

// Active includes durable waits and pending receipts.
func (r *Run) Active() bool { return r.Current != "" }

func (r *Run) finish(now time.Time, phase, reason string) {
	r.Phase = phase
	r.Reason = reason
	r.Jobs = nil
	r.emit(now, "terminal", phase+" "+reason)
	r.Current = ""
}

func (r *Run) move(now time.Time, target, reason string) {
	r.emit(now, "route", reason+" -> "+target)
	r.Jobs = nil
	switch target {
	case workflow.TerminalComplete:
		r.finish(now, "completed", reason)
	case workflow.TargetAbort:
		r.finish(now, "aborted", reason)
	case workflow.TargetEscalate:
		r.finish(now, "escalated", reason)
	default:
		r.Current = target
		r.Attempt = 0
		r.Infra = 0
		r.SavedHead = ""
		r.Phase = "ready"
	}
}

func (r *Run) value(ref string) (any, bool) {
	source, key, ok := strings.Cut(ref, ".")
	if !ok {
		key = source
		source = ""
	}
	v, ok := r.Outputs[source][key]
	return v, ok
}

func (r *Run) bindings(c *Controller, s Stage) (map[string]any, map[string][]byte, error) {
	values := map[string]any{}
	blobs := map[string][]byte{}
	for name, ref := range s.Inputs {
		v, ok := r.value(ref)
		if !ok {
			source, _, qualified := strings.Cut(ref, ".")
			if !qualified {
				source = ""
			}
			return nil, nil, fmt.Errorf("missing %s, available %v", ref, slices.Sorted(maps.Keys(r.Outputs[source])))
		}
		if artifact, ok := v.(map[string]any); ok && artifact["digest"] != nil {
			hash, _ := artifact["digest"].(string)
			b, err := c.blob(hash)
			if err != nil {
				return nil, nil, err
			}
			blobs[name] = b
		} else {
			values[name] = v
		}
	}
	if s.Delegated && r.Plan.Foreman != "" {
		for i := len(r.Events) - 1; i >= 0; i-- {
			prev := r.Events[i]
			if prev.Kind == "result" {
				if r.Plan.find(prev.Stage).Role == r.Plan.Foreman {
					values["context"] = prev.Outputs
				}
				break
			}
		}
	}
	return values, blobs, nil
}

func (g *Group) freeze(source *slot) ([]*Job, error) {
	if g.Width < 1 || g.Width > 32 || !slices.Contains([]string{"fail-fast", "all-or-nothing", "continue"}, g.Policy) {
		return nil, errors.New("invalid group width or policy")
	}
	var jobs []*Job
	if len(g.Arms) == 0 {
		if g.Source == "" {
			return nil, errors.New("map source required")
		}
		if source == nil {
			return nil, nil
		}
		items, err := fanout.FreezeRoster(source.data, fanout.SourceMediaType)
		if err != nil {
			return nil, err
		}
		for _, v := range items {
			jobs = append(jobs, &Job{Arm: v.Identity, Item: v.Item, ItemDigest: v.Digest})
		}
	} else {
		var selected []string
		if source != nil {
			var err error
			selected, err = g.selectArms(source)
			if err != nil {
				return nil, err
			}
		}
		for i, a := range g.Arms {
			if !fanout.ValidIdentity(a) || slices.Contains(g.Arms[:i], a) {
				return nil, errors.New("invalid arm")
			}
			j := &Job{Arm: a}
			if slices.Contains(g.Optional, a) && !slices.Contains(selected, a) {
				j.Status = "skipped"
			}
			jobs = append(jobs, j)
		}
	}
	return jobs, nil
}

func (r *Run) enter(now time.Time, s Stage, c *Controller) {
	if r.Attempt == 0 {
		if r.Visits[s.Name] >= max(1, r.Plan.Visits) {
			r.finish(now, "escalated", "visit budget exhausted")
			return
		}
		r.Visits[s.Name]++
		r.emit(now, "visit", s.Name)
	}
	r.Attempt++
	r.Phase = "running"
	switch {
	case s.Check != nil:
		pred := s.Check
		val, ok := r.value(pred.Source)
		if pred.Source == "" {
			val = r.Status
			ok = r.Status != ""
		}
		if !ok {
			r.finish(now, "failed", "missing "+pred.Source)
			return
		}
		pass := val == pred.Status
		if pred.Source != "" {
			number, ok := val.(float64)
			if !ok {
				r.finish(now, "failed", "expected number at "+pred.Source)
				return
			}
			pass = number >= pred.AtLeast
		}
		to := s.Failure
		if pass {
			to = s.Next
		}
		r.move(now, to, fmt.Sprintf("%s=%v pass=%t", pred.Source, val, pass))
	case s.Question != nil:
		r.Phase = "waiting"
		r.emit(now, "wait", s.Question.Prompt)
	case s.Group != nil:
		jobs, err := c.freeze(r, s.Group)
		if err != nil {
			r.finish(now, "failed", err.Error())
			return
		}
		r.Jobs = jobs
		r.join(now, s)
	default:
		r.Jobs = []*Job{{}}
	}
}

func (r *Run) join(now time.Time, s Stage) {
	failed := false
	var statuses []string
	for _, j := range r.Jobs {
		if j.Status == "failure" {
			failed = true
		}
	}
	for _, j := range r.Jobs {
		if failed && s.Group.Policy == "fail-fast" && j.Worker == "" {
			j.Status = "cancelled"
		}
		if j.Status != "" {
			statuses = append(statuses, j.Arm+"="+j.Status)
		}
	}
	if len(statuses) != len(r.Jobs) {
		return
	}
	r.emit(now, "join", strings.Join(statuses, ","))
	r.Outputs[s.Name] = summary(r.Jobs, len(s.Group.Arms) == 0)
	if failed && s.Group.Policy != "continue" {
		r.move(now, s.Failure, "failed group")
	} else {
		r.move(now, s.Next, "joined")
	}
}

func (r *Run) retry(now time.Time, s Stage, reason string, infra bool, reset time.Time) {
	exhausted := r.Attempt-r.Infra >= max(1, s.Attempts)
	if infra {
		r.Infra++
		limit := s.InfraAttempts
		if limit == 0 {
			limit = 2
		}
		exhausted = r.Infra >= limit
	}
	if exhausted {
		r.finish(now, "failed", reason)
		return
	}
	r.Ready = now.Add(s.Delay)
	if !reset.IsZero() && r.Ready.Before(reset.Add(2*time.Second)) {
		r.Ready = reset.Add(2 * time.Second)
	}
	r.Jobs = nil
	r.Phase = "retry"
	r.emit(now, "retry", reason)
}

// Pull dispatches one job after rechecking current placement. Expired jobs
// may be replaced only when explicitly safe to replay. Never extend a lease.
func (c *Controller) Pull(worker string, offer Resources) (job *Job, err error) {
	if worker == "" {
		return nil, errors.New("worker required")
	}
	err = c.update(func(db *state) error {
		now := c.now()
		for _, r := range db.Runs {
			if !db.authorized(r, now) || (r.Phase == "pending" && db.Paused) {
				continue
			}
			for r.Active() && r.Phase != "waiting" && r.Phase != "uncertain" && !now.Before(r.Ready) {
				s := r.Plan.find(r.Current)
				if s.Publish != "" {
					break
				}
				if err := s.placement(r.Plan, c.offer); err != nil {
					r.finish(now, "blocked", s.Name+": "+err.Error())
					break
				}
				if s.Needs.fits(offer) != nil {
					break
				}
				if len(r.Jobs) == 0 {
					r.enter(now, s, c)
					if len(r.Jobs) == 0 {
						continue
					}
				}
				next := r.nextJob(now, s)
				if next == nil {
					break
				}
				in, blobs, err := r.bindings(c, s)
				if err != nil {
					r.finish(now, "failed", err.Error())
					break
				}
				timeout := s.Timeout
				if timeout == 0 {
					timeout = time.Minute
				}
				next.Key = r.Key
				next.Worker = worker
				next.Token = id()
				next.Stage = s
				next.Stage.Group = nil
				next.Role = r.Plan.Roles[s.Role]
				next.Role.Grants = s.Needs.Grants
				next.Visit = r.Visits[s.Name]
				next.Attempt = r.Attempt
				next.Deadline = now.Add(timeout)
				r.emit(now, "dispatch", worker+" "+next.Arm)
				copyJob := *next
				copyJob.Inputs = in
				copyJob.Blobs = blobs
				job = &copyJob
				return nil
			}
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	return
}

func (r *Run) live(worker, token string, now time.Time) *Job {
	for _, j := range r.Jobs {
		if j.Token == token && j.Worker == worker && token != "" && j.Status == "" && now.Before(j.Deadline) && r.Phase == "running" {
			return j
		}
	}
	return nil
}

// Confirm records evidence of launch separately from dispatch. A reconnect
// confirms the same execution without changing its original deadline.
func (c *Controller) Confirm(worker, key, token string) error {
	return c.update(func(db *state) error {
		r := db.lookup(key)
		if r == nil || !db.authorized(r, c.now()) || r.live(worker, token, c.now()) == nil {
			return errors.New("stale launch")
		}
		r.emit(c.now(), "confirmed", worker)
		return nil
	})
}

// Complete atomically accepts the fenced worker result and chooses a route.
func (c *Controller) Complete(worker, key, token string, result Result) error {
	return c.update(func(db *state) error {
		now := c.now()
		r := db.lookup(key)
		if r == nil {
			return errors.New("unknown request")
		}
		job := r.live(worker, token, now)
		if job == nil || job.ChildState == "pending" || !db.authorized(r, now) {
			return errors.New("stale attempt")
		}
		s := job.Stage
		if err := s.placement(r.Plan, c.offer); err != nil {
			return err
		}
		if result.Status == "no-work" && r.SavedHead != "" && r.Infra > 0 {
			result.Status = "success"
			result.Outputs = map[string]any{"head": r.SavedHead, "preservedCommittedWork": true}
		}
		if err := result.validate(s); err != nil {
			return err
		}
		e := r.emit(now, "result", result.Status+" "+result.Reason)
		if s := r.Plan.find(r.Current); s.Group != nil {
			job.Outputs = result.Outputs
			job.Status = result.Status
			if job.Status != "success" {
				job.Status = "failure"
			}
			r.join(now, s)
			return nil
		}
		switch result.Status {
		case "transient", "infra":
			r.retry(now, s, result.Reason, result.Status == "infra", result.Reset)
			return nil
		case "no-work":
			r.finish(now, "completed", "no-work")
			return nil
		case "blocked":
			r.finish(now, "escalated", result.Reason)
			return nil
		case "failure":
			if s.Failure == "" {
				r.finish(now, "failed", result.Reason)
				return nil
			}
		}
		if err := c.record(r, s, e, result); err != nil {
			return err
		}
		if len(s.Choices) > 0 && result.Status == "success" {
			for _, edge := range s.Choices {
				if edge.When == result.Choice {
					r.move(now, edge.Target, result.Choice)
					return nil
				}
			}
			r.finish(now, "failed", "invalid worker decision")
			return nil
		}
		if result.Escalate {
			r.finish(now, "escalated", result.Reason)
			return nil
		}
		to := s.Next
		if result.Status == "failure" {
			to = s.Failure
		}
		r.move(now, to, result.Status)
		return nil
	})
}

// Decide is idempotent by occurrence, actor and answer.
func (c *Controller) Decide(key string, d Decision) error {
	return c.update(func(db *state) error {
		r := db.lookup(key)
		if r == nil {
			return errors.New("unknown request")
		}
		occurrence := fmt.Sprintf("%s/%d", d.Stage, d.Visit)
		if prev, ok := r.Decisions[occurrence]; ok {
			if prev == d {
				return nil
			}
			return errors.New("decision conflict")
		}
		q := r.Plan.find(r.Current).Question
		if r.Phase != "waiting" || r.Current != d.Stage || r.Visits[d.Stage] != d.Visit || q == nil {
			return errors.New("stale decision")
		}
		if d.Actor != q.Actor || d.Override {
			return errors.New("unauthorized decision or unsupported override")
		}
		target, ok := q.Answers[d.Answer]
		if !ok {
			return errors.New("invalid answer")
		}
		r.Decisions[occurrence] = d
		r.Outputs[d.Stage] = map[string]any{"answer": d.Answer}
		r.emit(c.now(), "decision", d.Actor+" "+d.Answer+" "+d.Reason)
		r.move(c.now(), target, d.Answer)
		return nil
	})
}

// Cancel retires all outstanding tokens in the same transaction.
func (c *Controller) Cancel(key, request, reason string) error {
	return c.update(func(db *state) error {
		r := db.lookup(key)
		if request == "" || r == nil {
			return errors.New("unknown cancellation")
		}
		if r.CancelKey == request && r.Reason == reason {
			return nil
		}
		if r.unresolved() {
			return errors.New("reconcile publication before cancelling")
		}
		if !r.Active() {
			return errors.New("already settled")
		}
		r.CancelKey = request
		r.finish(c.now(), "cancelled", reason)
		return nil
	})
}

func (r *Run) nextJob(now time.Time, s Stage) *Job {
	active := 0
	var next *Job
	for _, j := range r.Jobs {
		if j.Status != "" {
			continue
		}
		if j.Worker == "" {
			if next == nil {
				next = j
			}
			continue
		}
		if !now.Before(j.Deadline) {
			r.emit(now, "expired", j.Worker)
			if s.ReplaySafe && s.Group == nil {
				r.retry(now, s, "timeout", false, time.Time{})
			} else {
				r.Phase = "uncertain"
				r.Reason = "verify lost execution"
			}
			next = nil
			break
		}
		active++
	}
	if next == nil || (s.Group != nil && active >= s.Group.Width) {
		return nil
	}
	return next
}

func (result *Result) validate(s Stage) error {
	if !slices.Contains([]string{"success", "failure", "blocked", "no-work", "transient", "infra"}, result.Status) {
		return errors.New("invalid result")
	}
	for _, v := range result.Outputs {
		switch v.(type) {
		case string, bool, int, float64:
		default:
			return errors.New("expected scalar output")
		}
	}
	if result.Status == "success" {
		for _, name := range s.Expected {
			if _, ok := result.Outputs[name]; !ok {
				result.Status = "failure"
				result.Reason = "missing_expected_outputs " + name
				break
			}
		}
	}
	return nil
}

// Checkpoint records a worker-verified new commit before its session returns.
// A preparation stage's commit never becomes the next stage's checkpoint.
func (c *Controller) Checkpoint(j Job, base, head string) error {
	return c.update(func(s *state) error {
		r := s.lookup(j.Key)
		if r == nil || !s.authorized(r, c.now()) || r.live(j.Worker, j.Token, c.now()) == nil || len(head) != 40 || base == head {
			return errors.New("invalid checkpoint")
		}
		r.SavedHead = head
		r.emit(c.now(), "checkpoint", head)
		return nil
	})
}

func (c *Controller) record(r *Run, s Stage, e *Event, result Result) error {
	e.Outputs = maps.Clone(result.Outputs)
	out := map[string]any{}
	maps.Copy(out, result.Outputs)
	e.Artifacts = map[string]string{}
	for name, b := range result.Artifacts {
		if _, exists := out[name]; exists || len(b) > 1<<20 {
			return errors.New("invalid artifact")
		}
		hash := digest(b)
		if err := durability.WriteFileAtomic(filepath.Join(c.root, hash), b, 0600); err != nil {
			return err
		}
		e.Artifacts[name] = hash
		out[name] = map[string]any{"digest": hash}
	}
	r.Outputs[s.Name] = out
	if r.Outputs[""] == nil {
		r.Outputs[""] = map[string]any{}
	}
	last := r.Outputs[""]
	for _, k := range s.Produces {
		delete(last, k)
	}
	maps.Copy(last, out)
	r.Status = result.Status
	return nil
}

// SessionLost is a positive failure signal from the trusted supervisor, not a
// client timeout. Only report it when the identified worker has stopped.
func (c *Controller) SessionLost(j Job) error {
	return c.update(func(db *state) error {
		r := db.lookup(j.Key)
		now := c.now()
		if r == nil || !db.authorized(r, now) {
			return errors.New("inactive run")
		}
		live := r.live(j.Worker, j.Token, now)
		if live == nil || live.Arm != "" || live.ChildState == "pending" {
			return errors.New("cannot confirm loss")
		}
		r.emit(now, "lost", j.Worker)
		r.retry(now, live.Stage, "session lost", true, time.Time{})
		return nil
	})
}
