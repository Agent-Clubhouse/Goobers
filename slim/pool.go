package slim

import (
	"bytes"
	"context"
	"crypto/subtle"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"github.com/goobers/goobers/internal/jcs"
)

// Peer is configured on the server. Workers cannot submit jobs or read runs.
type Peer struct {
	Name, Token    string
	Offer          Resources
	Operator, View bool
}

type message struct {
	Key, Payload, Token string
	Result              Result
	After               int
	Decision            Decision
}

// Handler serves a single factory. Put remote listeners behind TLS.
func (c *Controller) Handler(peers []Peer) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var who Peer
		for _, p := range peers {
			if p.Token != "" && subtle.ConstantTimeCompare([]byte("Bearer "+p.Token), []byte(r.Header.Get("Authorization"))) == 1 {
				who = p
			}
		}
		if who.Name != "" && (who.Operator || who.View) && (strings.HasPrefix(r.URL.Path, "/api/v1/") || r.URL.Path == "/.well-known/goobers") {
			c.compat(w, r, who)
			return
		}
		if who.Name == "" || who.View || r.Method != "POST" {
			http.Error(w, "unauthorized", http.StatusUnauthorized)
			return
		}
		var m message
		b, err := io.ReadAll(http.MaxBytesReader(w, r.Body, 2<<20))
		if err != nil || json.Unmarshal(b, &m) != nil {
			http.Error(w, "invalid message", http.StatusBadRequest)
			return
		}
		c.route(w, r, who, m)
	})
}
func (c *Controller) route(w http.ResponseWriter, r *http.Request, who Peer, m message) {
	var err error
	var answer any
	switch {
	case !who.Operator && r.URL.Path == "/pull":
		answer, err = c.Pull(who.Name, who.Offer)
	case !who.Operator && r.URL.Path == "/confirm":
		err = c.Confirm(who.Name, m.Key, m.Token)
	case !who.Operator && r.URL.Path == "/complete":
		err = c.Complete(who.Name, m.Key, m.Token, m.Result)
	case who.Operator && r.URL.Path == "/submit":
		var run *Run
		run, err = c.Submit(who.Name, m.Key, m.Payload)
		if err == nil {
			answer = run.ID
		}
	case who.Operator && r.URL.Path == "/events":
		var run *Run
		run, err = c.Inspect(m.Key)
		if err == nil {
			if m.After < 0 || m.After > len(run.Events) {
				http.Error(w, "invalid cursor", http.StatusBadRequest)
				return
			}
			answer = run.Events[m.After:min(m.After+100, len(run.Events))]
		}
	case who.Operator && r.URL.Path == "/decide":
		m.Decision.Actor = who.Name
		err = c.Decide(m.Key, m.Decision)
	case who.Operator && r.URL.Path == "/cancel":
		err = c.Cancel(m.Key, m.Token, m.Payload)
	default:
		http.Error(w, "forbidden", http.StatusForbidden)
		return
	}
	if err != nil {
		http.Error(w, err.Error(), http.StatusConflict)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(answer)
}

// Client is an authenticated pull client. Plain HTTP is loopback only.
type Client struct{ URL, Token string }

func (c Client) send(ctx context.Context, path string, m message, out any) error {
	u, err := url.Parse(c.URL)
	if err != nil || u.User != nil || u.Host == "" || u.RawQuery != "" || u.Fragment != "" || c.Token == "" || (u.Scheme != "https" && (u.Scheme != "http" || !net.ParseIP(u.Hostname()).IsLoopback())) {
		return errors.New("require HTTPS or loopback URL and token")
	}
	data, err := json.Marshal(m)
	if err != nil {
		return err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.URL+path, bytes.NewReader(data))
	if err != nil {
		return err
	}
	req.Header.Set("Authorization", "Bearer "+c.Token)
	client := http.Client{Timeout: 15 * time.Second, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
	res, err := client.Do(req)
	if err != nil {
		return err
	}
	defer func() { _ = res.Body.Close() }()
	if res.StatusCode != 200 {
		return fmt.Errorf("%s: %s", path, res.Status)
	}
	return json.NewDecoder(res.Body).Decode(out)
}

// Once fetches and executes at most one job in the worker process.
func (c Client) Once(ctx context.Context, execute func(context.Context, Job) Result) (bool, error) {
	var j *Job
	if err := c.send(ctx, "/pull", message{}, &j); err != nil || j == nil {
		return false, err
	}
	m := message{Key: j.Key, Token: j.Token}
	var ack any
	if err := c.send(ctx, "/confirm", m, &ack); err != nil {
		return false, err
	}
	task, cancel := context.WithDeadline(ctx, j.Deadline)
	defer cancel()
	m.Result = execute(task, *j)
	return true, c.send(ctx, "/complete", m, &ack)
}

// Scratch executes one exact operator-approved argv with an empty environment.
// Use only for trusted commands. No isolation or credential grants are implied.
func Scratch(ctx context.Context, j Job, allowed []string) Result {
	bad := func(reason string) Result { return Result{Status: "failure", Reason: reason} }
	s := j.Stage
	if len(allowed) == 0 || !slices.Equal(s.Command, allowed) || s.Role != "" || len(s.Needs.Grants) > 0 || s.Needs.DenyNetwork {
		return bad("command not approved")
	}
	dir, err := os.MkdirTemp("", "slim-")
	if err != nil {
		return bad("scratch unavailable")
	}
	defer func() { _ = os.RemoveAll(dir) }()
	cmd := exec.CommandContext(ctx, allowed[0], allowed[1:]...)
	var stdout bytes.Buffer
	if slices.Equal(allowed, []string{"git", "--version"}) {
		cmd.Stdout = &stdout
	}
	cmd.Dir = dir
	cmd.Env = []string{}
	path := filepath.Join(dir, "result.json")
	if s.ResultFile != "" {
		cmd.Env = []string{"GOOBERS_INPUT_RESULTFILE=" + path}
	}
	result := Result{Status: "success"}
	if err := cmd.Run(); err != nil {
		result = bad("nonzero_exit")
	}
	if stdout.Len() > 0 {
		result.Artifacts = map[string][]byte{"stdout": stdout.Bytes()}
	}
	if s.ResultFile != "" {
		f, err := os.Open(path)
		if err != nil {
			return bad("missing_result_file")
		}
		defer func() { _ = f.Close() }()
		raw, err := io.ReadAll(io.LimitReader(f, 65537))
		if err != nil || len(raw) > 65536 {
			return bad("invalid result file")
		}
		b, err := jcs.Canonicalize(raw)
		if err != nil || json.Unmarshal(b, &result.Outputs) != nil || result.Outputs == nil {
			return bad("invalid result file")
		}
		code, _ := result.Outputs["errorCode"].(string)
		msg, _ := result.Outputs["errorMessage"].(string)
		retry, retrySet := result.Outputs["errorRetryable"].(bool)
		for _, k := range []string{"errorCode", "errorMessage", "errorRetryable"} {
			delete(result.Outputs, k)
		}
		if result.Status == "failure" && code != "" {
			result.Reason = code + " " + msg
			result.Escalate = retrySet && !retry
		}
		if result.Status == "success" && result.Outputs["noWork"] == true {
			result.Status = "no-work"
		}
	}
	return result
}

// WithCredential binds one worker-local secret to an approved operation.
// The controller only receives output. Refuse direct echoes from a faulty peer.
func WithCredential(j Job, name, secret string, call func(string) Result) Result {
	if secret == "" || (!slices.Contains(j.Role.Secrets, name) && !slices.Contains(j.Role.Grants, name)) {
		return Result{Status: "blocked", Reason: "credential unavailable"}
	}
	result := call(secret)
	b, err := json.Marshal(result)
	unsafe := err != nil || bytes.Contains(b, []byte(secret))
	for _, v := range result.Artifacts {
		if bytes.Contains(v, []byte(secret)) {
			unsafe = true
		}
	}
	if unsafe {
		return Result{Status: "blocked", Reason: "credential in evidence"}
	}
	return result
}
