// Package slim runs pinned Goobers graphs with a single durable controller and
// pull workers. One store is one trust domain and one factory.
package slim

import (
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"slices"
	"strings"
	"time"

	"github.com/goobers/goobers/internal/workflow"
)

// Plan is the fully resolved, inspectable graph shared by both readers.
type Plan struct {
	Name, Start, Foreman, Reviewer string
	Repositories                   []string
	Item                           string
	Capacity                       int
	Trigger                        *Trigger
	Stages                         []Stage
	Roles                          map[string]Role
	Visits                         int
}

// Role contains public instructions and the upper bound on delegated grants.
type Role struct {
	Model, Instructions  string
	Secrets, SpawnableBy []string
	Grants               []string
}

// Stage is a scratch job, an automated check, a human question, or a group.
// Empty Next completes. An ordinary task never continues on failure unless
// its Failure edge explicitly handles that result.
type Stage struct {
	Name, Role, Prompt, Next, Failure, Child string
	Publish                                  string
	Command                                  []string
	ResultFile                               string
	Expected                                 []string
	Inputs                                   map[string]string
	Produces                                 []string
	Needs                                    Resources
	Attempts, InfraAttempts                  int
	Delay, Timeout                           time.Duration
	ReplaySafe, Delegated                    bool
	Check                                    *Check
	Question                                 *Question
	Choices                                  []Choice
	Group                                    *Group
}

// Check reads a stage-qualified number, or the last status.
type Check struct {
	Source, Status string
	AtLeast        float64
}

// Choice is an ordered semantic edge. The worker must explicitly select one.
type Choice struct{ When, Target string }

// Question pauses the run for one authorized actor per visit.
type Question struct {
	Actor, Prompt string
	Answers       map[string]string
}

// Group freezes a map roster or a static set of scratch checks on entry.
type Group struct {
	Arms, Optional []string
	Source         string
	Width          int
	Policy         string
}

// Resources are attested by the operator, never supplied by a polling client.
type Resources struct {
	OS                  string
	CPU, GiB, Integrity int
	DenyNetwork         bool
	Tools, Grants       []string
}

func (r Resources) fits(offer Resources) error {
	switch {
	case r.OS != "" && r.OS != offer.OS:
		return fmt.Errorf("need OS %s", r.OS)
	case r.CPU > offer.CPU || r.GiB > offer.GiB:
		return fmt.Errorf("need %d CPU %d GiB", r.CPU, r.GiB)
	case r.Integrity > offer.Integrity:
		return errors.New("insufficient integrity")
	case r.DenyNetwork && !offer.DenyNetwork:
		return errors.New("cannot enforce network isolation")
	}
	for _, v := range r.Tools {
		if !slices.Contains(offer.Tools, v) {
			return fmt.Errorf("missing tool %s", v)
		}
	}
	for _, v := range r.Grants {
		if !slices.Contains(offer.Grants, v) {
			return fmt.Errorf("missing grant %s", v)
		}
	}
	return nil
}

func digest(b []byte) string { return fmt.Sprintf("%x", sha256.Sum256(b)) }

// ID identifies the graph including execution settings and all role bodies.
func (p Plan) ID() string { b, _ := json.Marshal(p); return digest(b) }

func (p Plan) find(name string) Stage {
	for _, s := range p.Stages {
		if s.Name == name {
			return s
		}
	}
	return Stage{}
}

func terminal(n string) bool { return n == workflow.TerminalComplete || workflow.IsReservedTarget(n) }

func (s Stage) edges() []string {
	if s.Question != nil {
		return slices.Sorted(maps.Values(s.Question.Answers))
	}
	if len(s.Choices) > 0 {
		var names []string
		for _, c := range s.Choices {
			names = append(names, c.Target)
		}
		return names
	}
	if s.Failure != "" {
		return []string{s.Next, s.Failure}
	}
	return []string{s.Next}
}

func (s Stage) placement(p Plan, offer Resources) error {
	if s.Role != "" {
		role, ok := p.Roles[s.Role]
		if !ok {
			return fmt.Errorf("missing role %s", s.Role)
		}
		for _, g := range s.Needs.Grants {
			if !slices.Contains(role.Grants, g) {
				return fmt.Errorf("role %s lacks grant %s", s.Role, g)
			}
		}
	}
	return s.Needs.fits(offer)
}

// Validate is side-effect free. It collects independent errors before apply.
func (p Plan) Validate(offer Resources) error {
	var errs []error
	add := func(name, msg string) { errs = append(errs, fmt.Errorf("stage %s: %s", name, msg)) }
	if p.Name == "" || p.Start == "" || p.find(p.Start).Name == "" {
		add(p.Start, "set a valid entry")
	}
	seen := map[string]bool{}
	for _, s := range p.Stages {
		n := s.Name
		if n == "" || strings.HasPrefix(n, "@") || seen[n] {
			add(n, "use a unique state name")
		}
		seen[n] = true
		p.checkStage(s, add)
		if err := s.placement(p, offer); err != nil {
			add(n, err.Error())
		}
		for _, to := range s.edges() {
			if !terminal(to) && p.find(to).Name == "" {
				add(n, "unknown target "+to)
			}
		}
	}
	// Least fixed point: every state must have a path out of its cycle.
	exits := map[string]bool{}
	for changed := true; changed; {
		changed = false
		for _, s := range p.Stages {
			if !exits[s.Name] {
				for _, to := range s.edges() {
					if terminal(to) || exits[to] {
						exits[s.Name] = true
						changed = true
						break
					}
				}
			}
		}
	}
	for _, s := range p.Stages {
		if !exits[s.Name] {
			add(s.Name, "no path to settlement")
		}
		refs := slices.Sorted(maps.Values(s.Inputs))
		if s.Check != nil && s.Check.Source != "" {
			refs = append(refs, s.Check.Source)
		}
		for _, ref := range refs {
			if path := p.uncovered(s.Name, ref); path != "" {
				add(s.Name, "missing "+ref+" along "+path)
			}
		}
	}
	return errors.Join(errs...)
}

// Find a witness path to the consumer that avoids every known producer.
func (p Plan) uncovered(consumer, ref string) string {
	source, key, qualified := strings.Cut(ref, ".")
	if !qualified {
		key = source
	}
	seen := map[string]bool{}
	var walk func(string, string) string
	walk = func(n, path string) string {
		if terminal(n) || seen[n] {
			return ""
		}
		seen[n] = true
		path += n
		if n == consumer {
			return path
		}
		s := p.find(n)
		if (qualified && n == source) || (!qualified && slices.Contains(s.Produces, key)) {
			return ""
		}
		for _, edge := range s.edges() {
			if found := walk(edge, path+" -> "); found != "" {
				return found
			}
		}
		return ""
	}
	return walk(p.Start, "")
}

func (p Plan) checkStage(s Stage, add func(string, string)) {
	n := s.Name
	if s.Publish != "" && (p.Item == "" || !slices.Contains(s.Needs.Grants, s.Publish) || !slices.Contains([]string{"push", "draft", "enqueue", "close"}, s.Publish)) {
		add(n, "declare item and approved publication action")
	}
	if !p.validBounds(s) {
		add(n, "invalid bounds")
	}
	if (s.Check != nil || s.Group != nil) && s.Failure == "" {
		add(n, "missing fail edge")
	}
	if s.Check != nil && (s.Check.Source == "") == (s.Check.Status == "") {
		add(n, "choose one check source")
	}
	if q := s.Question; q != nil && (q.Actor == "" || len(q.Answers) < 2) {
		add(n, "declare actor and answers")
	}
	if g := s.Group; g != nil {
		if _, err := g.freeze(nil); err != nil {
			add(n, err.Error())
		}
	}
}

func (p Plan) validBounds(s Stage) bool {
	return s.Attempts >= 0 && s.Attempts <= 100 && s.InfraAttempts >= 0 && s.InfraAttempts <= 100 && s.Delay >= 0 && s.Timeout >= 0 && p.Visits >= 0 && p.Visits <= 1000 && p.Capacity >= 0
}
