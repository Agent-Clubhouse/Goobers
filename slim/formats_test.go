package slim_test

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"

	"github.com/goobers/goobers/api/validate"
	"github.com/goobers/goobers/slim"
)

func load(t *testing.T, path string) string {
	t.Helper()
	b, err := os.ReadFile(path)
	must(t, err)
	return string(b)
}

func TestF01(t *testing.T) {
	p, err := slim.Read("examples/paper/factory.yaml", false)
	must(t, err)
	equal(t, p.Roles["reader"].Secrets, []string{"fixture"})
	f := start(t, p)
	for i, answer := range []string{"no", "yes"} {
		job := f.pull("outline")
		equal(t, job.Stage.Delegated, false)
		f.reply(job, slim.WithCredential(*job, "fixture", "synthetic-canary", func(string) slim.Result {
			return slim.Result{Status: "success", Outputs: map[string]any{"title": []string{"A", "B"}[i]}}
		}))
		job = f.pull("inspect")
		equal(t, job.Stage.Delegated, true)
		equal(t, job.Inputs["context"], map[string]any{"title": []string{"A", "B"}[i]})
		equal(t, job.Role.Model, "fixture")
		equal(t, job.Role.Secrets, []string{"fixture"})
		f.reply(job, slim.Result{Status: "success"})
		f.pull("")
		equal(t, f.run().Phase, "waiting")
		must(t, f.c.Decide("K", slim.Decision{Actor: "reader", Stage: "inspect/confirm", Visit: i + 1, Answer: answer}))
		job = f.pull("inspect/route")
		equal(t, job.Inputs["confirm"], answer)
		f.reply(job, slim.Result{Status: "success", Choice: "confirm is " + answer})
	}
	f.terminal("completed")
	equal(t, len(events(f.run(), "wait")), 2)
	equal(t, f.run().Visits["inspect"], 2)
	equal(t, len(f.run().Effects), 0)
}

func TestF02(t *testing.T) {
	copyPaper := func() string { dir := t.TempDir(); must(t, os.CopyFS(dir, os.DirFS("examples/paper"))); return dir }
	edit := func(path, a, b string) {
		must(t, os.WriteFile(path, []byte(strings.ReplaceAll(load(t, path), a, b)), 0600))
	}
	const reader = "workers/reader/worker.md"
	for _, change := range [][3]string{
		{reader, "review", "foreman"}, {reader, "review", "review\nspawnableBy: []"}, {"factory.yaml", "worker: reader", "worker: missing"}, {"factory.yaml", "to: outline", "to: end"}, {"factory.yaml", "stage: end", "stage: outline"},
	} {
		dir := copyPaper()
		edit(filepath.Join(dir, change[0]), change[1], change[2])
		_, err := slim.Read(filepath.Join(dir, "factory.yaml"), false)
		refused(t, err, "")
	}
	dir := copyPaper()
	path := filepath.Join(dir, "factory.yaml")
	read := func() slim.Plan { p, err := slim.Read(path, false); must(t, err); return p }
	edit(filepath.Join(dir, reader), "review", "review\nsecrets: []")
	p := read()
	equal(t, len(p.Roles["reader"].Secrets), 0)
	equal(t, p.Roles["lead"].Secrets, []string{"fixture"})
	edit(filepath.Join(dir, reader), "\nsecrets: []", "")
	equal(t, read().Roles["reader"].Secrets, []string{"fixture"})
	standalone := func() {
		body, _, _ := strings.Cut(load(t, path), "blueprint:")
		must(t, os.WriteFile(path, []byte(body), 0600))
	}
	standalone()
	must(t, os.MkdirAll(filepath.Join(dir, "workers/peer"), 0700))
	must(t, os.WriteFile(filepath.Join(dir, "workers/peer/worker.md"), []byte(load(t, filepath.Join(dir, reader))), 0600))
	p = read()
	equal(t, p.CanSpawn("lead", "reader"), true)
	equal(t, p.CanSpawn("peer", "reader"), false)
	edit(filepath.Join(dir, reader), "review", "review\nspawnableBy: []")
	p = read()
	equal(t, p.CanSpawn("lead", "reader"), false)
	equal(t, p.CanSpawn("peer", "reader"), false)
	dir = copyPaper()
	path = filepath.Join(dir, "factory.yaml")
	standalone()
	auto := filepath.Join(dir, "automations/triage")
	must(t, os.MkdirAll(auto, 0700))
	must(t, os.WriteFile(filepath.Join(auto, "automation.md"), []byte("---\ntriggers:\n  - provider: fixture\n    event: received\n    filter: {project: demo, kind: issue}\n---\nRead the incoming item.\n"), 0600))
	f := newFixture(t, slim.Resources{})
	f.apply(read())
	for i, tr := range [][3]string{{"demo", "issue", "opened"}, {"demo", "issue", "closed"}, {"elsewhere", "issue", "opened"}, {"demo", "review", "opened"}} {
		must(t, f.c.Receive("fixture", "received", fmt.Sprint(i), map[string]string{"project": tr[0], "kind": tr[1], "action": tr[2]}))
		if i < 2 {
			f.answer("lead", "success")
		}
		f.pull("")
	}
}

func probe(t *testing.T, text string, preview bool) (slim.Plan, error) {
	path := filepath.Join(t.TempDir(), "probe.yaml")
	must(t, os.WriteFile(path, []byte(text), 0600))
	return slim.Read(path, preview)
}
func runProbe(t *testing.T, p slim.Plan, phase string) *fixture {
	f := newFixture(t, slim.Resources{Tools: []string{"git", "sh"}})
	f.apply(p)
	f.submit("K")
	for range 3 {
		j, err := f.c.Pull("local", f.offer)
		must(t, err)
		if j == nil {
			break
		}
		f.reply(j, slim.Scratch(t.Context(), *j, j.Stage.Command))
	}
	f.terminal(phase)
	return f
}
func TestG02(t *testing.T) {
	p, err := slim.Read("examples/probe.yaml", false)
	must(t, err)
	f := runProbe(t, p, "completed")
	equal(t, events(f.run(), "visit"), []string{"inspect", "check", "record"})
	equal(t, f.submit("K").ID, f.run().ID)
	f.pull("")
	_, err = f.c.Submit("operator", "K", "demo/demo")
	refused(t, err, "conflict")
}
func TestG03(t *testing.T) {
	for _, change := range [][3]string{{"equals: success", "equals: failure", "aborted"}, {`pass: record, fail: "@abort"`, `pass: "@escalate", fail: record`, "escalated"}} {
		p, err := probe(t, strings.ReplaceAll(load(t, "examples/probe.yaml"), change[0], change[1]), false)
		must(t, err)
		f := runProbe(t, p, change[2])
		equal(t, len(events(f.run(), "dispatch")), 1)
	}
}
func TestG04(t *testing.T) {
	for _, change := range [][2]string{{`dslVersion: "2.0"`, ""}, {"2.0", "3.1"}, {"pass: record", "pass: unknown"}, {`, fail: "@abort"`, ""}} {
		_, err := probe(t, strings.ReplaceAll(load(t, "examples/probe.yaml"), change[0], change[1]), false)
		refused(t, err, "")
		t.Log(err)
	}
}
func TestG05(t *testing.T) {
	p, err := slim.Read("examples/probe.yaml", false)
	must(t, err)
	refused(t, p.Validate(slim.Resources{}), "missing tool git")
}
func TestG06(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("fixture uses POSIX shell")
	}
	const typed = `{"n":2,"errorCode":"ISSUE_OVER_SCOPE","errorMessage":"split item","errorRetryable":false}`
	for _, tc := range []struct {
		body, version, phase, reason string
		exit                         int
	}{
		{`{"n":2}`, "", "completed", "", 0}, {`{"noWork":true}`, "", "completed", "no-work", 0}, {"", "", "aborted", "missing_result_file", 0},
		{"{}", "2.0", "completed", "", 0}, {"{}", "3.1", "aborted", "missing_expected_outputs", 0},
		{typed, "", "completed", "", 0}, {typed, "", "escalated", "ISSUE_OVER_SCOPE split item", 7}, {strings.ReplaceAll(typed, "false", "true"), "", "aborted", "ISSUE_OVER_SCOPE split item", 7}, {`{"n":2}`, "", "aborted", "nonzero_exit", 7},
	} {
		script := fmt.Sprintf("exit %d", tc.exit)
		if tc.body != "" {
			script = fmt.Sprintf("printf '%%s' '%s' > \"$GOOBERS_INPUT_RESULTFILE\"\n%s", tc.body, script)
		}
		argv, _ := json.Marshal([]string{"sh", "-c", script})
		text := strings.Replace(load(t, "examples/probe.yaml"), "[git, --version]", string(argv), 1)
		extra := "      inputs: {resultFile: answer.json}\n"
		if tc.version != "" {
			extra += "      expectedOutputs: [\"n\"]\n"
			text = strings.ReplaceAll(text, "2.0", tc.version)
		}
		p, err := probe(t, strings.Replace(text, "      next:", extra+"      next:", 1), true)
		must(t, err)
		f := runProbe(t, p, tc.phase)
		r := f.run()
		if strings.Contains(tc.body, `"n"`) {
			equal(t, r.Outputs["inspect"], map[string]any{"n": float64(2)})
		}
		if tc.reason != "" {
			equal(t, len(events(r, "dispatch")), 1)
			equal(t, strings.Contains(fmt.Sprint(r.Events), tc.reason), true)
		}
	}
}

func TestG07(t *testing.T) {
	p, err := slim.Read("examples/probe.yaml", false)
	must(t, err)
	offer := slim.Resources{Tools: []string{"git"}}
	f := newFixture(t, offer)
	f.now = time.Now().UTC()
	f.apply(p)
	server := httptest.NewServer(f.c.Handler([]slim.Peer{{Name: "operator", Token: "op", Operator: true}, {Name: "viewer", Token: "view", View: true}, {Name: "worker", Token: "task", Offer: offer}}))
	defer server.Close()
	call := func(path, token, body, tag string, code int) (string, string) {
		method := "GET"
		if body != "" {
			method = "POST"
		}
		req, err := http.NewRequest(method, server.URL+path, strings.NewReader(body))
		must(t, err)
		req.Header.Set("Authorization", "Bearer "+token)
		req.Header.Set("Idempotency-Key", "k7")
		req.Header.Set("If-None-Match", tag)
		req.Header.Set("Last-Event-ID", "1")
		res, err := server.Client().Do(req)
		must(t, err)
		defer func() { _ = res.Body.Close() }()
		equal(t, res.StatusCode, code)
		data, err := io.ReadAll(res.Body)
		must(t, err)
		return string(data), res.Header.Get("ETag")
	}
	const trigger = "/api/v1/triggers"
	const body = `{"gaggle":"demo","workflow":"probe","requestId":"k7"}`
	call(trigger, "op", strings.ReplaceAll(body, "k7", "other"), "", 400)
	b, _ := call(trigger, "op", body, "", 202)
	var receipt map[string]string
	must(t, json.Unmarshal([]byte(b), &receipt))
	id := receipt["acceptanceId"]
	client := slim.Client{URL: server.URL, Token: "task"}
	for range 2 {
		ran, err := client.Once(t.Context(), func(ctx context.Context, j slim.Job) slim.Result {
			return slim.Scratch(ctx, j, []string{"git", "--version"})
		})
		must(t, err)
		equal(t, ran, true)
	}
	info, _ := call(trigger+"/"+id, "op", "", "", 200)
	equal(t, strings.Contains(info, "dispatched"), true)
	run := "/api/v1/runs/" + id
	status, _ := call(run, "view", "", "", 200)
	equal(t, strings.Contains(status, "completed"), true)
	b, _ = call(run+"/events", "view", "", "", 200)
	var got []slim.Event
	must(t, json.Unmarshal([]byte(b), &got))
	equal(t, got[0].Seq, 2)
	other := runProbe(t, p, "completed").run()
	equal(t, events(&slim.Run{Events: got}, "visit"), events(other, "visit"))
	hashes := func(events []slim.Event) []string {
		var out []string
		for _, e := range events {
			if h := e.Artifacts["stdout"]; h != "" {
				out = append(out, h)
			}
		}
		return out
	}
	equal(t, len(hashes(got)), 2)
	equal(t, hashes(got), hashes(other.Events))
	for _, suffix := range []string{"/cancel", "/stages/check/approve"} {
		call(run+suffix, "view", "{}", "", 403)
	}
	_, etag := call("/.well-known/goobers", "op", "", "", 200)
	call("/.well-known/goobers", "op", "", etag, 304)
}

func TestG08(t *testing.T) {
	v, err := validate.New()
	must(t, err)
	for _, kind := range []string{"invocation", "result", "verdict"} {
		b := load(t, "testdata/"+kind+".json")
		must(t, v.ValidateEnvelope(kind, []byte(b)))
		var raw map[string]any
		must(t, json.Unmarshal([]byte(b), &raw))
		out, err := json.Marshal(raw)
		must(t, err)
		must(t, v.ValidateEnvelope(kind, out))
		var back map[string]any
		must(t, json.Unmarshal(out, &back))
		equal(t, back, raw)
		for _, pair := range [][2]string{{`"attempt":1`, `"attempt":0`}, {`"count":2`, `"count":{}`}, {`"success"`, `"failure"`}, {"artifacts/sample", "../escape"}, {"needs-changes", "unknown"}} {
			changed := strings.ReplaceAll(b, pair[0], pair[1])
			if changed != b {
				refused(t, v.ValidateEnvelope(kind, []byte(changed)), "")
			}
		}
	}
	b := load(t, "testdata/g08/config/gaggles/demo/workflows/probe.yaml")
	equal(t, b, load(t, "examples/probe.yaml"))
	p, err := probe(t, b, false)
	must(t, err)
	equal(t, len(p.Stages), 3)
	runProbe(t, p, "completed")
}
