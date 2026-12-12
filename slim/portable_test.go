package slim_test

import (
	"encoding/json"
	"os"

	"path/filepath"
	"reflect"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/goobers/goobers/internal/testgit"
	"github.com/goobers/goobers/slim"
)

type fixture struct {
	t     *testing.T
	dir   string
	now   time.Time
	c     *slim.Controller
	offer slim.Resources
}

func must(t *testing.T, err error) {
	t.Helper()
	if err != nil {
		t.Fatal(err)
	}
}
func refused(t *testing.T, err error, part string) {
	t.Helper()
	if err == nil || !strings.Contains(err.Error(), part) {
		t.Fatalf("want refusal containing %q, got %v", part, err)
	}
}
func equal(t *testing.T, got, want any) {
	t.Helper()
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("got %#v want %#v", got, want)
	}
}

func newFixture(t *testing.T, offer slim.Resources) *fixture {
	t.Helper()
	f := &fixture{t: t, dir: t.TempDir(), now: time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC), offer: offer}
	f.restart()
	t.Cleanup(func() { must(t, f.c.Close()) })
	return f
}
func (f *fixture) restart() {
	if f.c != nil {
		must(f.t, f.c.Close())
	}
	var err error
	f.c, err = slim.Open(f.dir, f.offer, func() time.Time { return f.now })
	must(f.t, err)
}
func graph(s ...slim.Stage) slim.Plan { return slim.Plan{Name: "mill", Start: s[0].Name, Stages: s} }
func start(t *testing.T, p slim.Plan) *fixture {
	f := newFixture(t, slim.Resources{})
	f.apply(p)
	f.submit("K")
	return f
}
func (f *fixture) apply(p slim.Plan) { f.t.Helper(); must(f.t, f.c.Apply(p)) }
func (f *fixture) submit(key string) *slim.Run {
	f.t.Helper()
	r, err := f.c.Submit("operator", key, "")
	must(f.t, err)
	return r
}
func (f *fixture) run() *slim.Run { f.t.Helper(); r, err := f.c.Inspect("K"); must(f.t, err); return r }
func (f *fixture) pull(want string) *slim.Job {
	f.t.Helper()
	j, err := f.c.Pull("local", f.offer)
	must(f.t, err)
	if want == "" {
		if j != nil {
			f.t.Fatalf("unexpected dispatch %s", j.Stage.Name)
		}
		return nil
	}
	if j == nil {
		f.t.Fatalf("expected %s, got no job, history %v", want, f.run().Events)
		return nil
	}
	equal(f.t, j.Stage.Name, want)
	return j
}
func (f *fixture) reply(j *slim.Job, r slim.Result) {
	f.t.Helper()
	must(f.t, f.c.Complete(j.Worker, j.Key, j.Token, r))
}
func (f *fixture) answer(stage, status string) {
	f.t.Helper()
	f.reply(f.pull(stage), slim.Result{Status: status, Reason: status})
}
func events(r *slim.Run, kind string) []string {
	var v []string
	for _, e := range r.Events {
		if e.Kind == kind {
			v = append(v, e.Detail)
		}
	}
	return v
}
func (f *fixture) terminal(phase string) {
	f.t.Helper()
	r := f.run()
	equal(f.t, r.Phase, phase)
	equal(f.t, len(events(r, "terminal")), 1)
	equal(f.t, r.Active(), false)
	equal(f.t, len(r.Jobs), 0)
	f.t.Logf("%s visits %v routes %v reason %s", phase, events(r, "visit"), events(r, "route"), r.Reason)
}
func hello() slim.Plan { return graph(slim.Stage{Name: "hello"}) }
func TestP01(t *testing.T) {
	p := hello()
	must(t, p.Validate(slim.Resources{}))
	equal(t, p.Start, "hello")
	equal(t, p.Stages[0].Next, "")
	f := start(t, p)
	equal(t, len(events(f.run(), "dispatch")), 0)
	f.answer("hello", "success")
	f.terminal("completed")
	equal(t, len(events(f.run(), "dispatch")), 1)
	equal(t, f.run().Visits["hello"], 1)
}
func countGraph() slim.Plan {
	return graph(slim.Stage{Name: "read", Next: "gate"}, slim.Stage{Name: "gate", Check: &slim.Check{Source: "read.count", AtLeast: 2}, Next: "report", Failure: "skip"}, slim.Stage{Name: "report"}, slim.Stage{Name: "skip"})
}
func countRoutes(t *testing.T, p slim.Plan, offer slim.Resources) []string {
	var routes []string
	for _, n := range []int{2, 1} {
		f := newFixture(t, offer)
		f.apply(p)
		f.submit("K")
		f.reply(f.pull("read"), slim.Result{Status: "success", Outputs: map[string]any{"count": n}})
		end := map[int]string{1: "skip", 2: "report"}[n]
		f.answer(end, "success")
		f.terminal("completed")
		r := f.run()
		equal(t, events(r, "visit"), []string{"read", "gate", end})
		equal(t, r.Outputs["read"]["count"], float64(n))
		equal(t, len(r.Effects), 0)
		routes = append(routes, events(r, "route")...)
	}
	return routes
}
func TestP02(t *testing.T) { countRoutes(t, countGraph(), slim.Resources{}) }
func TestP03(t *testing.T) {
	for _, tc := range []struct {
		plan   slim.Plan
		reason string
	}{
		{graph(slim.Stage{Name: "a"}, slim.Stage{Name: "a"}), "unique"},
		{graph(slim.Stage{Name: "gate", Check: &slim.Check{Status: "success"}}), "fail edge"},
		{graph(slim.Stage{Name: "a", Next: "b"}), "target b"},
		{graph(slim.Stage{Name: "a", Role: "absent"}), "role absent"},
		{graph(slim.Stage{Name: "loop", Next: "loop"}), "settlement"},
	} {
		f := newFixture(t, slim.Resources{})
		refused(t, f.c.Apply(tc.plan), tc.reason)
		_, err := f.c.Submit("operator", "K", "")
		refused(t, err, "apply")
	}
}
func TestP04(t *testing.T) {
	const hash = "ba7816bf8f01cfea414140de5dae2223b00361a396177a9cb410ff61f20015ad"
	for _, fault := range []string{"", "bytes", "key"} {
		f := start(t, graph(slim.Stage{Name: "first", Next: "mid"}, slim.Stage{Name: "mid", Next: "consumer", Produces: []string{"id"}}, slim.Stage{Name: "consumer", Inputs: map[string]string{"first": "first.id", "last": "id", "data": "first.file"}}))
		out := map[string]any{"id": "007", "flag": true}
		if fault == "key" {
			delete(out, "id")
		}
		f.reply(f.pull("first"), slim.Result{Status: "success", Outputs: out, Artifacts: map[string][]byte{"file": []byte("abc")}})
		equal(t, f.run().Outputs["first"]["flag"], true)
		if fault == "bytes" {
			must(t, os.WriteFile(filepath.Join(f.dir, hash), []byte("abd"), 0600))
		}
		f.reply(f.pull("mid"), slim.Result{Status: "success", Outputs: map[string]any{"id": "8"}})
		if fault != "" {
			f.pull("")
			f.terminal("failed")
			continue
		}
		j := f.pull("consumer")
		equal(t, j.Inputs, map[string]any{"first": "007", "last": "8"})
		equal(t, string(j.Blobs["data"]), "abc")
		equal(t, f.run().Outputs["first"]["file"], map[string]any{"digest": hash})
		f.reply(j, slim.Result{Status: "success"})
		f.terminal("completed")
	}
}
func TestP05(t *testing.T) {
	p := countGraph()
	p.Stages[2].Next = "send"
	p.Stages[2].Produces = []string{"ticket"}
	p.Stages[3].Next = "send"
	p.Stages = append(p.Stages, slim.Stage{Name: "send", Inputs: map[string]string{"id": "ticket"}})
	refused(t, p.Validate(slim.Resources{}), "read -> gate -> skip -> send")
	f := start(t, graph(p.Stages[2], p.Stages[4]))
	f.reply(f.pull("report"), slim.Result{Status: "success", Outputs: map[string]any{"available": "not-for-diagnostics"}})
	f.pull("")
	f.terminal("failed")
	equal(t, f.run().Reason, "missing ticket, available [available]")
}
func TestP06(t *testing.T) {
	for _, tc := range []struct {
		result, phase string
		handle        bool
	}{{"no-work", "completed", false}, {"failure", "failed", false}, {"blocked", "escalated", false}, {"failure", "aborted", true}} {
		p := graph(slim.Stage{Name: "entry", Next: "publish"}, slim.Stage{Name: "publish"})
		if tc.handle {
			p.Stages[0].Failure = "stop"
			p.Stages = append(p.Stages, slim.Stage{Name: "stop", Check: &slim.Check{Status: "failure"}, Next: "@abort", Failure: "@escalate"})
		}
		f := start(t, p)
		f.answer("entry", tc.result)
		f.pull("")
		f.terminal(tc.phase)
		equal(t, len(events(f.run(), "dispatch")), 1)
	}
}
func TestP07(t *testing.T) {
	for _, tc := range []struct {
		results []string
		phase   string
	}{{[]string{"transient", "transient", "success"}, "completed"}, {[]string{"failure"}, "failed"}, {[]string{"transient", "transient", "transient"}, "failed"}} {
		f := start(t, graph(slim.Stage{Name: "check", Attempts: 3, Delay: 2 * time.Second}))
		for i, res := range tc.results {
			if i > 0 {
				f.now = f.now.Add(time.Second)
				f.pull("")
				f.now = f.now.Add(time.Second)
			}
			j := f.pull("check")
			equal(t, j.Attempt, i+1)
			equal(t, j.Visit, 1)
			f.reply(j, slim.Result{Status: res})
		}
		f.terminal(tc.phase)
		equal(t, len(events(f.run(), "dispatch")), len(tc.results))
	}
}
func TestP08(t *testing.T) {
	_, h1, h2 := revisions(t)
	for _, ok := range []bool{false, true} {
		p := graph(slim.Stage{Name: "maker", Next: "review"}, slim.Stage{Name: "review", Next: "check", Failure: "maker", Inputs: map[string]string{"head": "maker.head"}}, slim.Stage{Name: "check", Failure: "maker", Inputs: map[string]string{"head": "maker.head"}})
		p.Visits = 2
		f := start(t, p)
		for i, head := range []string{h1, h2} {
			f.reply(f.pull("maker"), slim.Result{Status: "success", Outputs: map[string]any{"head": head}})
			j := f.pull("review")
			equal(t, j.Inputs["head"], head)
			f.reply(j, slim.Result{Status: []string{"failure", "success"}[i]})
		}
		j := f.pull("check")
		equal(t, j.Inputs["head"], h2)
		f.reply(j, slim.Result{Status: map[bool]string{false: "failure", true: "success"}[ok]})
		f.pull("")
		f.terminal(map[bool]string{true: "completed", false: "escalated"}[ok])
		equal(t, events(f.run(), "visit"), []string{"maker", "review", "maker", "review", "check"})
	}
}
func TestP09(t *testing.T) {
	f := newFixture(t, slim.Resources{})
	f.apply(hello())
	var wg sync.WaitGroup
	var ids [2]string
	for i := range 2 {
		wg.Go(func() {
			r, err := f.c.Submit("operator", "K", "")
			if err != nil {
				t.Error(err)
				return
			}
			ids[i] = r.ID
		})
	}
	wg.Wait()
	f.restart()
	equal(t, ids[0], ids[1])
	equal(t, f.submit("K").ID, ids[0])
	for _, p := range [][2]string{{"other", ""}, {"operator", "other"}} {
		_, err := f.c.Submit(p[0], "K", p[1])
		refused(t, err, "conflict")
	}
	f.answer("hello", "success")
	f.terminal("completed")
	f.pull("")
	equal(t, f.submit("fresh").ID == ids[0], false)
}
func TestP10(t *testing.T) {
	for _, needs := range []slim.Resources{{Tools: []string{"count-reader"}}, {Grants: []string{"admin"}}, {Integrity: 2}, {DenyNetwork: true}} {
		p := graph(slim.Stage{Name: "hello", Role: "reader", Needs: needs})
		p.Roles = map[string]slim.Role{"reader": {}}
		refused(t, p.Validate(slim.Resources{}), "hello")
	}
	offer := slim.Resources{Grants: []string{"read", "extra"}}
	p := graph(slim.Stage{Name: "hello", Role: "reader", Needs: slim.Resources{Grants: []string{"read"}}})
	p.Roles = map[string]slim.Role{"reader": {Grants: offer.Grants}}
	f := newFixture(t, offer)
	f.apply(p)
	f.submit("K")
	j := f.pull("hello")
	equal(t, j.Role.Grants, []string{"read"})
	const canary = "synthetic-test-canary"
	var received string
	use := func(credential string) slim.Result { received = credential; return slim.Result{Status: "success"} }
	f.reply(j, slim.WithCredential(*j, "read", canary, use))
	equal(t, received, canary)
	b, err := json.Marshal(f.run())
	must(t, err)
	equal(t, strings.Contains(string(b), canary), false)
	f.terminal("completed")
}
func TestP11(t *testing.T) {
	f := start(t, graph(slim.Stage{Name: "before", Next: "write"}, slim.Stage{Name: "write"}))
	j := f.pull("before")
	for range 2 {
		must(t, f.c.Cancel("K", "stop", "operator request"))
	}
	refused(t, f.c.Complete(j.Worker, j.Key, j.Token, slim.Result{Status: "success"}), "stale")
	f.pull("")
	f.terminal("cancelled")
	equal(t, f.run().Reason, "operator request")
	equal(t, len(f.run().Effects), 0)
}
func TestP12(t *testing.T) {
	p := countGraph()
	p.Stages[0].Needs.Tools = []string{"count-reader"}
	a := countRoutes(t, p, slim.Resources{OS: "linux", Tools: []string{"count-reader"}})
	b := countRoutes(t, p, slim.Resources{OS: "darwin", Tools: []string{"count-reader"}})
	equal(t, a, b)
	refused(t, p.Validate(slim.Resources{}), "read: missing tool count-reader")
}
func TestReplaySafeLoss(t *testing.T) {
	p := hello()
	p.Stages[0].Attempts = 2
	p.Stages[0].ReplaySafe = true
	f := start(t, p)
	old := f.pull("hello")
	f.now = old.Deadline
	f.restart()
	f.pull("")
	j := f.pull("hello")
	equal(t, j.Attempt, 2)
	refused(t, f.c.Complete(old.Worker, old.Key, old.Token, slim.Result{Status: "success"}), "stale")
	f.reply(j, slim.Result{Status: "success"})
	f.terminal("completed")
}

func revisions(t *testing.T) (string, string, string) { _, b, h1, h2 := repo(t); return b, h1, h2 }
func repo(t *testing.T) (string, string, string, string) {
	dir, commit := project(t)
	return dir, commit("B"), commit("H1"), commit("H2")
}
func project(t *testing.T) (string, func(string) string) {
	dir := t.TempDir()
	git := func(args ...string) string {
		cmd := testgit.Command(args...)
		cmd.Dir = dir
		cmd.Env = testgit.IsolateEnvironment([]string{"PATH=" + os.Getenv("PATH"), "HOME=" + dir})
		b, err := cmd.CombinedOutput()
		if err != nil {
			t.Fatalf("fixture git: %v %s", err, b)
		}
		return strings.TrimSpace(string(b))
	}
	git("init", "-q")
	commit := func(name string) string {
		must(t, os.WriteFile(filepath.Join(dir, "file"), []byte(name), 0600))
		git("add", "file")
		git("-c", "user.name=fixture", "-c", "user.email=fixture@example.invalid", "commit", "-qm", name)
		return git("rev-parse", "HEAD")
	}
	return dir, commit
}

func TestP06Recovery(t *testing.T) {
	for _, mode := range []string{"pass", "restart", "reject", "preparation"} {
		p := graph(slim.Stage{Name: "maker", Next: "review"}, slim.Stage{Name: "review", Inputs: map[string]string{"head": "maker.head"}, Next: "check"}, slim.Stage{Name: "check", Inputs: map[string]string{"head": "maker.head"}})
		if mode == "preparation" {
			p.Start = "prepare"
			p.Stages = append(p.Stages, slim.Stage{Name: "prepare", Next: "maker"})
		}
		_, commit := project(t)
		base := commit("B")
		var h1 string
		p.Stages[0].Role = "maker"
		p.Stages[1].Role = "reader"
		p.Roles = map[string]slim.Role{"maker": {}, "reader": {}}
		f := start(t, p)
		if mode == "preparation" {
			j := f.pull("prepare")
			h1 = commit("H1")
			must(t, f.c.Checkpoint(*j, base, h1))
			f.reply(j, slim.Result{Status: "success"})
		}
		j := f.pull("maker")
		if mode != "preparation" {
			h1 = commit("H1")
			must(t, f.c.Checkpoint(*j, base, h1))
		}
		must(t, f.c.SessionLost(*j))
		equal(t, len(events(f.run(), "lost")), 1)
		if mode == "restart" {
			f.restart()
		}
		j = f.pull("maker")
		equal(t, j.Attempt, 2)
		f.reply(j, slim.Result{Status: "no-work"})
		if mode == "preparation" {
			f.terminal("completed")
			equal(t, f.run().Reason, "no-work")
			continue
		}
		equal(t, f.run().Outputs["maker"]["preservedCommittedWork"], true)
		j = f.pull("review")
		equal(t, j.Inputs["head"], h1)
		if mode == "reject" {
			f.reply(j, slim.Result{Status: "failure"})
			f.terminal("failed")
			continue
		}
		f.reply(j, slim.Result{Status: "success"})
		j = f.pull("check")
		equal(t, j.Inputs["head"], h1)
		f.reply(j, slim.Result{Status: "success"})
		f.terminal("completed")
	}
}
func TestP07Infrastructure(t *testing.T) {
	for _, tc := range []struct {
		limit, delay int
		reset, rate  bool
	}{{2, 2, false, false}, {3, 2, false, false}, {3, 10, true, true}, {3, 2, false, true}} {
		f := start(t, graph(slim.Stage{Name: "check", Attempts: 3, InfraAttempts: tc.limit, Delay: 2 * time.Second}))
		res := slim.Result{Status: "infra", Reason: "503"}
		if tc.reset {
			res.Reset = f.now.Add(8 * time.Second)
		}
		if tc.rate {
			res.Reason = "github_rate_limited"
		}
		f.reply(f.pull("check"), res)
		f.now = f.now.Add(time.Duration(tc.delay)*time.Second - time.Nanosecond)
		f.pull("")
		f.now = f.now.Add(time.Nanosecond)
		if !tc.rate {
			f.reply(f.pull("check"), res)
			if tc.limit == 2 {
				f.pull("")
				f.terminal("failed")
				continue
			}
			f.now = f.now.Add(2 * time.Second)
		}
		f.answer("check", "success")
		f.terminal("completed")
	}
}
