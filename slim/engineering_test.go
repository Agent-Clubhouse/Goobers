package slim_test

import (
	"archive/tar"
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/goobers/goobers/slim"
)

type forge struct {
	evidence     slim.Evidence
	writes       []slim.Effect
	receipts     string
	stored, drop chan struct{}
	unavailable  bool
}

func (p *forge) Observe(string) (slim.Evidence, error) { return p.evidence, nil }
func (p *forge) Write(e slim.Effect) (string, error) {
	p.writes = append(p.writes, e)
	receipt := map[string]string{"push": "branch", "draft": "31", "enqueue": "queued", "close": "closed"}[e.Action]
	if e.Action == "draft" {
		e.Receipt = receipt
		b, err := json.Marshal(e)
		if err != nil {
			return "", err
		}
		if err := os.WriteFile(p.receipts, b, 0600); err != nil {
			return "", err
		}
		if p.stored != nil {
			close(p.stored)
			<-p.drop
			return "", errors.New("reply lost")
		}
	}
	return receipt, nil
}
func (p *forge) Lookup(e slim.Effect) (string, error) {
	if p.unavailable {
		return "", errors.New("503")
	}
	b, err := os.ReadFile(p.receipts)
	if err != nil {
		return "", err
	}
	var stored slim.Effect
	if err := json.Unmarshal(b, &stored); err != nil {
		return "", err
	}
	e.Receipt = stored.Receipt
	if stored != e {
		return "", errors.New("different intent")
	}
	return stored.Receipt, nil
}
func publication(t *testing.T, base, head string, eligible bool, actions ...string) (*fixture, *forge) {
	p := graph(slim.Stage{Name: "maker", Next: "review"}, slim.Stage{Name: "review", Next: "test", Inputs: map[string]string{"head": "maker.head", "base": "maker.base"}}, slim.Stage{Name: "test", Next: actions[0], Inputs: map[string]string{"head": "maker.head"}})
	p.Item = item
	p.Reviewer = "reader"
	for i, a := range actions {
		s := slim.Stage{Name: a, Publish: a, Needs: slim.Resources{Grants: []string{a}}, Inputs: map[string]string{"head": "maker.head"}}
		if i+1 < len(actions) {
			s.Next = actions[i+1]
		}
		p.Stages = append(p.Stages, s)
	}
	f := newFixture(t, slim.Resources{Grants: actions})
	f.apply(p)
	f.submit("K")
	must(t, f.c.Acquire("K", slim.Item{Canonical: item, Eligible: eligible}, 30*time.Second))
	peer := &forge{receipts: filepath.Join(t.TempDir(), "pr"), evidence: slim.Evidence{Head: head, Base: base, ReviewHead: head, ReviewBase: base, TestHead: head, Reviewer: "reader", Writer: "maker", Approved: true, CI: "green"}}
	if !eligible {
		return f, peer
	}
	equal(t, len(events(f.run(), "claim")), 1)
	f.reply(f.pull("maker"), slim.Result{Status: "success", Outputs: map[string]any{"head": head, "base": base}})
	review, err := f.c.Pull("reader", f.offer)
	must(t, err)
	equal(t, review.Inputs["head"], head)
	equal(t, review.Inputs["base"], base)
	f.reply(review, slim.Result{Status: "success"})
	job := f.pull("test")
	equal(t, job.Inputs["head"], head)
	f.reply(job, slim.Result{Status: "success"})
	return f, peer
}

func TestE01(t *testing.T) {
	b, h, _ := revisions(t)
	for _, eligible := range []bool{true, false} {
		f, p := publication(t, b, h, eligible, "push", "draft")
		if eligible {
			must(t, f.c.Publish("K", p))
			must(t, f.c.Publish("K", p))
			equal(t, len(p.writes), 2)
			equal(t, p.writes[0].Action, "push")
			equal(t, p.writes[1].Action, "draft")
			for _, e := range p.writes {
				equal(t, e.Head, h)
				equal(t, e.Item, item)
				equal(t, e.Base, b)
			}
			equal(t, f.run().Effects[1].Receipt, "31")
			equal(t, f.run().Fence, "")
		} else {
			f.pull("")
			equal(t, f.run().Reason, "no-work")
			equal(t, len(p.writes), 0)
		}
		f.terminal("completed")
	}
}

func TestE02(t *testing.T) {
	b, h, _ := revisions(t)
	for _, lost := range []bool{false, true} {
		f, p := publication(t, b, h, true, "push", "draft")
		must(t, f.c.Publish("K", p))
		p.stored = make(chan struct{})
		p.drop = make(chan struct{})
		done := make(chan error, 1)
		owner := f.c
		go func() { done <- owner.Publish("K", p) }()
		select {
		case <-p.stored:
		case <-time.After(time.Minute):
			t.Fatal("no stored receipt")
		}
		must(t, owner.Close())
		close(p.drop)
		refused(t, <-done, "unresolved")
		f.restart()
		if lost {
			p.unavailable = true
			refused(t, f.c.Publish("K", p), "unresolved")
			equal(t, f.run().Phase, "reconciling")
			f.pull("")
			p.unavailable = false
		}
		must(t, f.c.Publish("K", p))
		equal(t, len(p.writes), 2)
		equal(t, f.run().Effects[1].Receipt, "31")
		f.terminal("completed")
	}
}

func TestE03(t *testing.T) {
	b, h, h2 := revisions(t)
	for _, fault := range []string{"stale revision", "checks cancelled", "missing review", "wrong reviewer", "unresolved findings", "evicted", "merged"} {
		f, p := publication(t, b, h2, true, "enqueue", "close")
		switch fault {
		case "stale revision":
			p.evidence.ReviewHead = h
		case "checks cancelled":
			p.evidence.CI = "cancelled"
		case "missing review":
			p.evidence.Approved = false
		case "wrong reviewer":
			p.evidence.Reviewer = "unauthorized"
		case "unresolved findings":
			p.evidence.Findings = 1
		case "merged", "evicted":
			must(t, f.c.Publish("K", p))
			equal(t, p.writes[0].Action, "enqueue")
			if fault == "evicted" {
				refused(t, f.c.Publish("K", p), "not confirmed")
				equal(t, len(p.writes), 1)
				continue
			}
			p.evidence.Merged = true
			must(t, f.c.Publish("K", p))
			equal(t, len(p.writes), 2)
			equal(t, p.writes[1].Action, "close")
			f.terminal("completed")
			continue
		}
		refused(t, f.c.Publish("K", p), fault)
		equal(t, len(p.writes), 0)
	}
}

func TestE04(t *testing.T) {
	dir, b, h, _ := repo(t)
	must(t, os.WriteFile(filepath.Join(dir, "untracked"), []byte("local"), 0600))
	view := func(data []byte, want string) {
		ar := tar.NewReader(bytes.NewReader(data))
		var paths []string
		for {
			hdr, err := ar.Next()
			if errors.Is(err, io.EOF) {
				break
			}
			must(t, err)
			if hdr.Typeflag == tar.TypeReg {
				paths = append(paths, hdr.Name)
				raw, err := io.ReadAll(ar)
				must(t, err)
				equal(t, string(raw), want)
			}
		}
		equal(t, paths, []string{"file"})
	}
	base, err := slim.Snapshot(t.Context(), dir, b, b)
	must(t, err)
	view(base, "B")
	tree, err := slim.Snapshot(t.Context(), dir, h, h)
	must(t, err)
	f := start(t, graph(slim.Stage{Name: "writer", Next: "reader"}, slim.Stage{Name: "reader", Inputs: map[string]string{"tree": "writer.tree"}}))
	f.reply(f.pull("writer"), slim.Result{Status: "success", Artifacts: map[string][]byte{"tree": tree}})
	j, err := f.c.Pull("remote", f.offer)
	must(t, err)
	view(j.Blobs["tree"], "H1")
	f.reply(j, slim.Result{Status: "success"})
	_, err = slim.Snapshot(t.Context(), dir, h, b)
	refused(t, err, "revision mismatch")
	raw, err := os.ReadFile(filepath.Join(dir, "untracked"))
	must(t, err)
	equal(t, string(raw), "local")
}
func TestE05(t *testing.T) {
	q := approval()
	q.Question.Answers["accept"] = "edit"
	p := graph(q, slim.Stage{Name: "edit", Next: "approve"})
	p.Visits = 2
	f := start(t, p)
	f.pull("")
	d := accept()
	must(t, f.c.Decide("K", d))
	must(t, f.c.Decide("K", d))
	changed := d
	changed.Answer = "reject"
	refused(t, f.c.Decide("K", changed), "conflict")
	f.answer("edit", "success")
	f.pull("")
	must(t, f.c.Decide("K", d))
	equal(t, f.run().Phase, "waiting")
	changed.Visit = 2
	changed.Actor = "maker"
	refused(t, f.c.Decide("K", changed), "unauthorized")
	changed.Actor = "reader"
	changed.Override = true
	refused(t, f.c.Decide("K", changed), "override")
	changed.Override = false
	must(t, f.c.Decide("K", changed))
	f.terminal("aborted")
	equal(t, len(f.run().Decisions), 2)
}

var success = slim.Result{Status: "success", Outputs: map[string]any{"done": true}}

func TestE06(t *testing.T) {
	for _, policy := range []string{"fail-fast", "all-or-nothing", "continue"} {
		f := start(t, graph(slim.Stage{Name: "work", Failure: "@abort", Group: &slim.Group{Width: 2, Policy: policy, Arms: []string{"A", "B", "C"}}}))
		x := f.pull("work")
		y := f.pull("work")
		equal(t, x.Arm == y.Arm, false)
		f.pull("")
		f.reply(y, slim.Result{Status: "failure"})
		equal(t, len(events(f.run(), "result")), 1)
		if policy == "fail-fast" {
			f.pull("")
		}
		f.reply(x, success)
		if policy != "fail-fast" {
			f.reply(f.pull("work"), success)
		}
		equal(t, len(events(f.run(), "join")), 1)
		if policy == "continue" {
			f.terminal("completed")
			equal(t, events(f.run(), "join")[0], "A=success,B=failure,C=success")
		} else {
			f.terminal("aborted")
		}
	}
}

const selected = `{"schemaVersion":1,"branches":[{"name":"C"}]}`
const roster = `{"schemaVersion":1,"items":[{"identity":"z","item":{}},{"identity":"a","item":{}}]}`
const digestZ = "sha256:6e8a4b5a85eab2907dcb6018210080150caddf4e6414e7154185365958d4973b"

func group(t *testing.T, data string) *fixture {
	g := &slim.Group{Width: 1, Policy: "continue", Source: "source.json"}
	if strings.Contains(data, "branches") {
		g.Arms = []string{"A", "B", "C"}
		g.Optional = []string{"B", "C"}
	}
	inputs := map[string]string{"mapCompleteness": "group.mapCompleteness", "mapResults": "group.mapResults"}
	if len(g.Arms) > 0 {
		inputs = map[string]string{"branchCompleteness": "group.branchCompleteness"}
	}
	f := start(t, graph(slim.Stage{Name: "source", Next: "group"}, slim.Stage{Name: "group", Group: g, Next: "join", Failure: "@abort"}, slim.Stage{Name: "join", Inputs: inputs}))
	f.reply(f.pull("source"), slim.Result{Status: "success", Artifacts: map[string][]byte{"json": []byte(data)}})
	return f
}
func TestE07(t *testing.T) {
	for _, tc := range []struct {
		source string
		arms   []string
		file   string
	}{{selected, []string{"A", "C"}, "branch"}, {roster, []string{"a", "z"}, "map"}, {`{"schemaVersion":1,"branches":[]}`, []string{"A"}, ""}, {`{"schemaVersion":1,"items":[]}`, nil, "empty"}} {
		f := group(t, tc.source)
		for _, arm := range tc.arms {
			j := f.pull("group")
			equal(t, j.Arm, arm)
			if arm == "z" {
				tc.source = `{"schemaVersion":1,"items":[]}`
				f.restart()
				f.pull("")
			}
			f.reply(j, success)
		}
		j := f.pull("join")
		if tc.file != "" {
			data, err := os.ReadFile("testdata/" + tc.file + ".json")
			must(t, err)
			var expected map[string]any
			must(t, json.Unmarshal(data, &expected))
			equal(t, j.Inputs, expected)
		}
		f.reply(j, success)
		f.terminal("completed")
		equal(t, len(events(f.run(), "join")), 1)
	}
	var entries []string
	for i := 1; i <= 33; i++ {
		entries = append(entries, fmt.Sprintf(`{"identity":"i%02d","item":{}}`, i))
	}
	for _, bad := range []string{strings.ReplaceAll(selected, `{"name":"C"}`, `"C"`), strings.ReplaceAll(selected, `{"name":"C"}`, `{"name":"C"},{"name":"C"}`), strings.ReplaceAll(selected, "C", "D"), strings.ReplaceAll(roster, `"z"`, `"a"`), strings.ReplaceAll(roster, `"identity":"a"`, `"identity":"a","digest":"`+digestZ+`"`), `{"schemaVersion":1,"items":[` + strings.Join(entries, ",") + "]}"} {
		f := group(t, bad)
		f.pull("")
		f.terminal("failed")
		equal(t, len(events(f.run(), "dispatch")), 1)
	}
}
func TestE08(t *testing.T) {
	p := graph(slim.Stage{Name: "parent", Role: "lead", Child: "reader"})
	p.Roles = map[string]slim.Role{"lead": {}, "reader": {}}
	for _, cancel := range []bool{false, true} {
		f := start(t, p)
		j := f.pull("parent")
		calls := 0
		run := func(child slim.Job) (string, error) {
			calls++
			equal(t, len(child.Role.Grants), 0)
			equal(t, child.Key, "")
			f.pull("")
			_, err := f.c.Child(child, "reader", nil)
			refused(t, err, "inactive")
			if cancel {
				must(t, f.c.Cancel("K", "stop", "stop"))
			}
			return "evidence", nil
		}
		_, err := f.c.Child(*j, "writer", run)
		refused(t, err, "denied")
		result, err := f.c.Child(*j, "reader", run)
		if cancel {
			refused(t, err, "inactive")
			f.terminal("cancelled")
			continue
		}
		must(t, err)
		equal(t, result, "evidence")
		_, err = f.c.Child(*j, "reader", run)
		refused(t, err, "denied")
		equal(t, calls, 1)
		f.reply(j, success)
		f.terminal("completed")
		equal(t, len(events(f.run(), "resumed")), 1)
	}
}
func TestE09(t *testing.T) {
	for _, provider := range []string{"github", "azure-devops"} {
		var calls []string
		b := slim.Backlog{Provider: provider, Project: "demo/offline", IssueGrants: []string{"read"}, CodeGrants: []string{"push"}, Read: func(id string) (bool, error) { calls = append(calls, id); return id == "7", nil }}
		for _, id := range []string{"8", "7"} {
			target, err := b.Target(id)
			must(t, err)
			p := hello()
			p.Item = target.Canonical
			f := start(t, p)
			must(t, f.c.Acquire("K", target, time.Minute))
			if id == "8" {
				f.pull("")
				equal(t, f.run().Reason, "no-work")
			} else {
				f.answer("hello", "success")
			}
		}
		equal(t, calls, []string{"8", "7"})
		refused(t, b.Supports("approve"), "approve")
		refused(t, b.Supports("merge"), "merge")
	}
}
