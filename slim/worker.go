package slim

import (
	"context"
	"encoding/hex"
	"errors"
	"fmt"
	"os/exec"
	"slices"
)

// Snapshot reads the exact committed tree as a tar stream from a worker's
// local object store. Untracked files and dirty changes are never exported.
func Snapshot(ctx context.Context, repo, pin, offered string) ([]byte, error) {
	if _, err := hex.DecodeString(pin); err != nil || len(pin) != 40 || offered != pin {
		return nil, errors.New("revision mismatch")
	}
	cmd := exec.CommandContext(ctx, "git", "--no-replace-objects", "archive", "--format=tar", pin)
	cmd.Dir = repo
	cmd.Env = []string{"GIT_CONFIG_NOSYSTEM=1"}
	return cmd.Output()
}

// Child reserves a single read-only delegation. Evidence goes back to the
// calling parent, with no workspace or provider channel in the child job.
func (c *Controller) Child(j Job, role string, run func(Job) (string, error)) (string, error) {
	var child Job
	err := c.update(func(db *state) error {
		r := db.lookup(j.Key)
		if r == nil || !db.authorized(r, c.now()) {
			return errors.New("inactive parent")
		}
		live := r.live(j.Worker, j.Token, c.now())
		if live == nil || live.ChildState != "" || role == "" || role != live.Stage.Child || role == live.Stage.Role {
			return errors.New("child denied")
		}
		spec, ok := r.Plan.Roles[role]
		if !ok || len(spec.Grants) != 0 || len(spec.Secrets) != 0 {
			return errors.New("child must be read-only")
		}
		live.ChildState = "pending"
		child = Job{Stage: Stage{Name: role, Role: role, Delegated: true}, Deadline: live.Deadline, Role: spec}
		r.emit(c.now(), "child", role)
		return nil
	})
	if err != nil {
		return "", err
	}
	evidence, err := run(child)
	if err != nil {
		return "", err
	}
	err = c.update(func(db *state) error {
		r := db.lookup(j.Key)
		parent := r.live(j.Worker, j.Token, c.now())
		if parent == nil || parent.ChildState != "pending" || !db.authorized(r, c.now()) {
			return errors.New("inactive parent")
		}
		parent.ChildState = "done"
		r.emit(c.now(), "resumed", digest([]byte(evidence)))
		return nil
	})
	if err != nil {
		return "", err
	}
	return evidence, nil
}

// Backlog is the read side of one provider with distinct code and issue grants.
type Backlog struct {
	Provider, Project       string
	IssueGrants, CodeGrants []string
	Read                    func(string) (bool, error)
}

// Target never widens an exact query or infers write permissions from a read.
func (b Backlog) Target(issue string) (Item, error) {
	if issue == "" || b.Provider == "" || b.Project == "" || b.Read == nil || !slices.Contains(b.IssueGrants, "read") {
		return Item{}, fmt.Errorf("%s: missing issue read", b.Provider)
	}
	ok, err := b.Read(issue)
	if err != nil {
		return Item{}, err
	}
	return Item{Canonical: b.Provider + "/" + b.Project + "/issue/" + issue, Eligible: ok}, nil
}

// Supports reports explicit provider authorization by resource.
func (b Backlog) Supports(action string) error {
	grants := b.CodeGrants
	if action == "approve" {
		grants = b.IssueGrants
	}
	if !slices.Contains(grants, action) {
		return fmt.Errorf("%s: missing %s", b.Provider, action)
	}
	return nil
}
