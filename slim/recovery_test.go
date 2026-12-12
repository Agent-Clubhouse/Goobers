package slim_test

import (
	"bytes"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/goobers/goobers/slim"
)

func TestS01(t *testing.T) {
	for _, revoked := range []bool{false, true} {
		offer := slim.Resources{Grants: []string{"read"}}
		f := newFixture(t, offer)
		p := graph(slim.Stage{Name: "work", Prompt: "A", Needs: offer})
		f.apply(p)
		before := f.submit("K")
		refused(t, f.c.Apply(slim.Plan{}), "entry")
		equal(t, f.submit("before").Pin, before.Pin)
		p.Stages[0].Prompt = "C"
		f.apply(p)
		if revoked {
			f.offer = slim.Resources{}
		}
		f.restart()
		if revoked {
			f.pull("")
			f.terminal("blocked")
			continue
		}
		for _, label := range []string{"A", "A", "C"} {
			if label == "C" {
				f.submit("after")
			}
			j := f.pull("work")
			equal(t, j.Stage.Prompt, label)
			f.reply(j, slim.Result{Status: "success"})
		}
		f.terminal("completed")
		equal(t, len(events(f.run(), "dispatch")), 1)
	}
}

const item = "github/demo/offline/issue/7"

func TestS02(t *testing.T) {
	p := hello()
	p.Item = item
	f := start(t, p)
	f.submit("next")
	target := slim.Item{Canonical: item, Eligible: true}
	must(t, f.c.Acquire("K", target, 30*time.Second))
	old := f.pull("hello")
	fence := f.run().Fence
	refused(t, f.c.Acquire("next", target, 30*time.Second), "owned")
	f.now = f.now.Add(31 * time.Second)
	must(t, f.c.Acquire("next", target, 30*time.Second))
	refused(t, f.c.Complete(old.Worker, old.Key, old.Token, slim.Result{Status: "success"}), "stale")
	refused(t, f.c.Lease("K", fence, 0), "stale")
	j := f.pull("hello")
	equal(t, j.Key, "next")
	f.reply(j, slim.Result{Status: "success"})
	f = start(t, p)
	target.Shared = true
	must(t, f.c.Acquire("K", target, 30*time.Second))
	f.pull("")
	equal(t, f.run().Reason, "remote ownership unconfirmed")
}

func TestS03(t *testing.T) {
	for _, all := range []bool{false, true} {
		f := newFixture(t, slim.Resources{})
		f.apply(hello())
		q := slim.Schedule{Boundary: f.now, Every: 10 * time.Minute, RetainAll: all}
		tick := func(enabled bool) []string { keys, err := f.c.Tick(q, enabled); must(t, err); return keys }
		equal(t, len(tick(true)), 0)
		f.now = f.now.Add(31 * time.Minute)
		f.restart()
		keys := tick(true)
		equal(t, len(keys), map[bool]int{true: 3, false: 1}[all])
		r, err := f.c.Inspect(keys[0])
		must(t, err)
		f.restart()
		equal(t, len(tick(true)), 0)
		equal(t, len(tick(false)), 0)
		f.now = f.now.Add(10 * time.Minute)
		equal(t, len(tick(false)), 0)
		equal(t, len(tick(true)), 0)
		restored, err := f.c.Inspect(keys[0])
		must(t, err)
		equal(t, r.ID, restored.ID)
	}
}

func TestS04(t *testing.T) {
	p := hello()
	p.Capacity = 2
	f := start(t, p)
	j := f.pull("hello")
	f.submit("pending")
	poll := func(want int) {
		keys, err := f.c.Refill(2, 2, []string{"1", "2", "3", "4", "5"})
		must(t, err)
		equal(t, len(keys), want)
	}
	poll(0)
	poll(0)
	_, err := f.c.Submit("operator", "force", "")
	refused(t, err, "capacity")
	f.reply(j, slim.Result{Status: "success"})
	poll(1)
	must(t, f.c.Intake(false))
	poll(0)
	f.pull("")
}

func TestS05(t *testing.T) {
	f := newFixture(t, slim.Resources{})
	f.apply(hello())
	send := func(id, project, body string, valid bool) error {
		secret := []byte("synthetic")
		h := hmac.New(sha256.New, secret)
		_, _ = fmt.Fprintf(h, "%q %q %q", id, project, body)
		signature := h.Sum(nil)
		if !valid {
			signature[0]++
		}
		return f.c.Deliver(secret, signature, id, project, body, "demo/offline")
	}
	must(t, send("1", "demo/offline", "event", true))
	f.restart()
	must(t, send("1", "demo/offline", "event", true))
	refused(t, send("1", "demo/offline", "changed", true), "conflict")
	refused(t, send("2", "demo/offline", "event", false), "signature")
	must(t, send("3", "elsewhere", "event", true))
	f.answer("hello", "success")
	f.pull("")
}

func approval() slim.Stage {
	return slim.Stage{Name: "approve", Question: &slim.Question{Actor: "reader", Prompt: "Accept?", Answers: map[string]string{"accept": "finish", "reject": "@abort"}}}
}
func accept() slim.Decision {
	return slim.Decision{Stage: "approve", Actor: "reader", Visit: 1, Answer: "accept"}
}

func TestS06(t *testing.T) {
	f := start(t, graph(approval(), slim.Stage{Name: "finish"}))
	f.pull("")
	for range 2 {
		f.restart()
		equal(t, f.run().Phase, "waiting")
	}
	must(t, f.c.Decide("K", accept()))
	f.answer("finish", "success")
	f.terminal("completed")
	f = start(t, hello())
	j := f.pull("hello")
	equal(t, len(events(f.run(), "confirmed")), 0)
	receipt := f.run().ID
	state := func() map[string]string {
		req := httptest.NewRequest("GET", "/api/v1/triggers/"+receipt, nil)
		req.Header.Set("Authorization", "Bearer operator")
		res := httptest.NewRecorder()
		f.c.Handler([]slim.Peer{{Name: "operator", Token: "operator", Operator: true}}).ServeHTTP(res, req)
		var got map[string]string
		must(t, json.Unmarshal(res.Body.Bytes(), &got))
		return got
	}
	equal(t, state()["state"], "dispatching")
	equal(t, state()["runId"], "")
	f.restart()
	equal(t, f.submit("K").ID, receipt)
	f.pull("")
	equal(t, len(events(f.run(), "dispatch")), 1)
	must(t, f.c.Confirm(j.Worker, j.Key, j.Token))
	equal(t, state()["runId"], receipt)
	f.reply(j, slim.Result{Status: "success"})
	f.terminal("completed")
	r := f.run()
	equal(t, r.Events[len(r.Events)-1].Seq, len(r.Events))
}

func TestL01(t *testing.T) {
	f := newFixture(t, slim.Resources{})
	f.apply(hello())
	_, err := slim.Open(f.dir, f.offer, nil)
	refused(t, err, "held")
	receipt := f.submit("K")
	f.restart()
	equal(t, receipt.ID, f.submit("K").ID)
	f.answer("hello", "success")
	must(t, f.c.Intake(false))
	f.terminal("completed")
}

func TestL02(t *testing.T) {
	f := start(t, hello())
	f.reply(f.pull("hello"), slim.Result{Status: "success", Artifacts: map[string][]byte{"file": []byte("abc")}})
	f.submit("blocked")
	f.answer("hello", "blocked")
	f.submit("pending")
	before := f.run()
	for _, fault := range []string{"", "future", "migration", "bytes", "missing"} {
		dir := t.TempDir()
		must(t, os.CopyFS(dir, os.DirFS(f.dir)))
		switch fault {
		case "missing":
			must(t, os.Rename(filepath.Join(dir, "state"), filepath.Join(dir, "moved")))
		case "future":
			path := filepath.Join(dir, "state")
			b, err := os.ReadFile(path)
			must(t, err)
			body := bytes.Replace(b[65:], []byte(`"Version":1`), []byte(`"Version":2`), 1)
			must(t, os.WriteFile(path, fmt.Appendf(nil, "%x\n%s", sha256.Sum256(body), body), 0600))
		case "migration":
			must(t, os.WriteFile(filepath.Join(dir, "migrating"), nil, 0600))
		case "bytes":
			must(t, os.WriteFile(filepath.Join(dir, fmt.Sprintf("%x", sha256.Sum256([]byte("abc")))), []byte("abd"), 0600))
		}
		c, err := slim.Open(dir, f.offer, nil)
		if fault != "" {
			refused(t, err, "")
			continue
		}
		must(t, err)
		for _, key := range []string{"K", "pending", "blocked"} {
			original, err := f.c.Inspect(key)
			must(t, err)
			copyRun, err := c.Inspect(key)
			must(t, err)
			equal(t, copyRun, original)
		}
		must(t, c.Close())
	}
	equal(t, f.run(), before)
}

func TestC01(t *testing.T) {
	for _, held := range []bool{false, true} {
		f := start(t, hello())
		owner := f.c
		receipt := f.run().ID
		var j *slim.Job
		if held {
			j = f.pull("hello")
			must(t, owner.Confirm(j.Worker, j.Key, j.Token))
		}
		f.restart()
		equal(t, f.submit("K").ID, receipt)
		_, err := owner.Submit("operator", "late", "")
		refused(t, err, "closed")
		if held {
			f.pull("")
			refused(t, owner.Complete(j.Worker, j.Key, j.Token, slim.Result{Status: "success"}), "closed")
		} else {
			j = f.pull("hello")
		}
		f.reply(j, slim.Result{Status: "success"})
		f.terminal("completed")
		equal(t, len(events(f.run(), "dispatch")), 1)
	}
}

func TestC02(t *testing.T) {
	need := slim.Resources{OS: "linux", CPU: 2, GiB: 4, DenyNetwork: true, Tools: []string{"X"}}
	f := newFixture(t, need)
	f.apply(graph(slim.Stage{Name: "work", Needs: need, Timeout: 10 * time.Second}))
	f.submit("K")
	for i := range 2 {
		bad := need
		if i == 0 {
			bad.Tools = nil
		} else {
			bad.DenyNetwork = false
		}
		j, err := f.c.Pull("bad", bad)
		must(t, err)
		equal(t, j == nil, true)
	}
	j := f.pull("work")
	must(t, f.c.Confirm(j.Worker, j.Key, j.Token))
	equal(t, j.Deadline.Sub(f.now), 10*time.Second)
	f.now = f.now.Add(8 * time.Second)
	f.restart()
	refused(t, f.c.Confirm("wrong", "K", j.Token), "stale")
	must(t, f.c.Confirm(j.Worker, j.Key, j.Token))
	equal(t, f.run().Jobs[0].Deadline, j.Deadline.UTC())
	f.now = f.now.Add(2 * time.Second)
	f.pull("")
	f.pull("")
	equal(t, f.run().Phase, "uncertain")
	refused(t, f.c.Complete(j.Worker, j.Key, j.Token, slim.Result{Status: "success"}), "stale")
}

func TestC03(t *testing.T) {
	f := start(t, graph(slim.Stage{Name: "producer", Next: "consumer"}, slim.Stage{Name: "consumer", Inputs: map[string]string{"data": "producer.file"}}))
	server := httptest.NewServer(f.c.Handler([]slim.Peer{{Name: "local", Token: "worker"}, {Name: "operator", Token: "operator", Operator: true}}))
	defer server.Close()
	send := func(path, actor string, b []byte, code int) []byte {
		req, err := http.NewRequest("POST", server.URL+path, bytes.NewReader(b))
		must(t, err)
		req.Header.Set("Authorization", "Bearer "+actor)
		resp, err := server.Client().Do(req)
		must(t, err)
		defer func() { _ = resp.Body.Close() }()
		equal(t, resp.StatusCode, code)
		data, err := io.ReadAll(resp.Body)
		must(t, err)
		return data
	}
	j := f.pull("producer")
	data, err := json.Marshal(map[string]any{"Key": "K", "Token": j.Token, "Result": slim.Result{Status: "success", Artifacts: map[string][]byte{"file": []byte("abc")}}})
	must(t, err)
	send("/complete", "worker", data[:len(data)-5], 400)
	f.pull("")
	cursor := len(f.run().Events)
	send("/complete", "worker", data, 200)
	send("/complete", "worker", data, 409)
	path := server.URL + "/api/v1/runs/" + f.run().ID + "/artifacts/" + fmt.Sprintf("%x", sha256.Sum256([]byte("abc")))
	for _, actor := range []string{"other", "operator"} {
		req, err := http.NewRequest("GET", path, nil)
		must(t, err)
		req.Header.Set("Authorization", "Bearer "+actor)
		res, err := server.Client().Do(req)
		must(t, err)
		b, err := io.ReadAll(res.Body)
		must(t, err)
		must(t, res.Body.Close())
		if actor == "other" {
			equal(t, res.StatusCode, 401)
		} else {
			equal(t, res.StatusCode, 200)
			equal(t, string(b), "abc")
		}
	}
	j = f.pull("consumer")
	equal(t, string(j.Blobs["data"]), "abc")
	f.reply(j, slim.Result{Status: "success"})
	var got []slim.Event
	must(t, json.Unmarshal(send("/events", "operator", fmt.Appendf(nil, `{"Key":"K","After":%d}`, cursor), 200), &got))
	equal(t, got, f.run().Events[cursor:])
	f.terminal("completed")
}

func TestC04(t *testing.T) {
	f := start(t, hello())
	refused(t, f.c.Retire(), "K")
	f.answer("hello", "success")
	old := f.run()
	must(t, f.c.Retire())
	refused(t, f.c.Retire(), "retired")
	f.restart()
	refused(t, f.c.Intake(true), "retired")
	equal(t, f.run(), old)
	g := start(t, hello())
	g.answer("hello", "success")
	g.terminal("completed")
	f.pull("")
}
