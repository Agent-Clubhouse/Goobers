package main

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"

	"github.com/goobers/goobers/slim"
)

// recordingForge has no network access. Its only mutations are in memory.
type recordingForge struct {
	evidence slim.Evidence
	receipts map[string]string
}

func (f *recordingForge) Observe(string) (slim.Evidence, error) { return f.evidence, nil }
func (f *recordingForge) Lookup(e slim.Effect) (string, error)  { return f.receipts[e.ID], nil }
func (f *recordingForge) Write(e slim.Effect) (string, error) {
	switch e.Action {
	case "push":
		f.receipts[e.ID] = e.Head
	case "draft":
		f.receipts[e.ID] = "31"
		return "", errors.New("demo: lost response")
	default:
		return "", errors.New("unauthorized action")
	}
	return f.receipts[e.ID], nil
}

func demoProject(dir string) (string, string, error) {
	git := func(args ...string) (string, error) {
		cmd := exec.Command("git", args...)
		cmd.Dir = dir
		cmd.Env = []string{"HOME=" + dir, "GIT_CONFIG_NOSYSTEM=1"}
		output, err := cmd.Output()
		return strings.TrimSpace(string(output)), err
	}
	if _, err := git("init", "--quiet"); err != nil {
		return "", "", err
	}
	commit := func(text string) (string, error) {
		if err := os.WriteFile(filepath.Join(dir, "note"), []byte(text), 0600); err != nil {
			return "", err
		}
		if _, err := git("add", "note"); err != nil {
			return "", err
		}
		if _, err := git("-c", "user.name=fixture", "-c", "user.email=fixture@example.invalid", "commit", "-qm", text); err != nil {
			return "", err
		}
		return git("rev-parse", "HEAD")
	}
	base, err := commit("before")
	if err != nil {
		return "", "", err
	}
	head, err := commit("after")
	return base, head, err
}

// demo exercises the operator API against a synthetic backlog and Git tree.
func demo() error {
	root, err := os.MkdirTemp("", "slim-demo-")
	if err != nil {
		return err
	}
	defer func() { _ = os.RemoveAll(root) }()
	base, head, err := demoProject(root)
	if err != nil {
		return err
	}
	backlog := slim.Backlog{Provider: "fixture", Project: "demo/offline", IssueGrants: []string{"read"}, CodeGrants: []string{"push", "draft"}, Read: func(n string) (bool, error) { return n == "7", nil }}
	item, err := backlog.Target("7")
	if err != nil {
		return err
	}
	plan := slim.Plan{Name: "demo", Start: "make", Item: item.Canonical, Stages: []slim.Stage{
		{Name: "make", Next: "review"}, {Name: "review", Inputs: map[string]string{"snapshot": "make.snapshot"}, Next: "test"},
		{Name: "test", Inputs: map[string]string{"snapshot": "make.snapshot"}, Next: "push"},
	}}
	for _, op := range backlog.CodeGrants {
		if err := backlog.Supports(op); err != nil {
			return err
		}
		s := slim.Stage{Name: op, Publish: op, Needs: slim.Resources{Grants: []string{op}}, Inputs: map[string]string{"head": "make.head"}}
		if op == "push" {
			s.Next = "draft"
		}
		plan.Stages = append(plan.Stages, s)
	}
	store := filepath.Join(root, "state")
	offer := slim.Resources{Grants: backlog.CodeGrants}
	c, err := slim.Open(store, offer, nil)
	if err != nil {
		return err
	}
	defer func() { _ = c.Close() }()
	if err := c.Apply(plan); err != nil {
		return err
	}
	if _, err := c.Submit("operator", "demo", "7"); err != nil {
		return err
	}
	if err := c.Acquire("demo", item, time.Minute); err != nil {
		return err
	}
	snapshot, err := slim.Snapshot(context.Background(), root, head, head)
	if err != nil {
		return err
	}
	for _, name := range []string{"maker", "reader", "checker"} {
		job, err := c.Pull(name, slim.Resources{})
		if err != nil {
			return err
		}
		if job == nil {
			return errors.New("no assignment")
		}
		result := slim.Result{Status: "success"}
		if name == "maker" {
			result.Outputs = map[string]any{"head": head}
			result.Artifacts = map[string][]byte{"snapshot": snapshot}
		} else if !bytes.Equal(snapshot, job.Blobs["snapshot"]) {
			return errors.New("tree mismatch")
		}
		if err := c.Complete(name, job.Key, job.Token, result); err != nil {
			return err
		}
		fmt.Println(name, job.Stage.Name, head)
	}
	peer := &recordingForge{receipts: map[string]string{}, evidence: slim.Evidence{Head: head, ReviewHead: head, TestHead: head, Base: base, ReviewBase: base, Writer: "maker", Reviewer: "reader", Approved: true, CI: "green"}}
	if err := c.Publish("demo", peer); err != nil {
		return err
	}
	if err := c.Publish("demo", peer); err == nil {
		return errors.New("expected lost response")
	}
	fmt.Println("Fixture stored draft PR. Reopening controller after lost reply.")
	if err := c.Close(); err != nil {
		return err
	}
	restored, err := slim.Open(store, offer, nil)
	if err != nil {
		return err
	}
	defer func() { _ = restored.Close() }()
	if err := restored.Publish("demo", peer); err != nil {
		return err
	}
	r, err := restored.Inspect("demo")
	if err != nil {
		return err
	}
	fmt.Printf("Issue 7 → mock draft PR %s, %s. %d recorded writes.\n", r.Effects[1].Receipt, r.Phase, len(peer.receipts))
	return nil
}
