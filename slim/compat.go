package slim

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"strconv"
	"strings"
)

func (c *Controller) compat(w http.ResponseWriter, req *http.Request, who Peer) {
	w.Header().Set("Content-Type", "application/json")
	if req.Method == "POST" {
		if !who.Operator || req.URL.Path != "/api/v1/triggers" {
			http.Error(w, "forbidden", http.StatusForbidden)
			return
		}
		var msg struct{ Gaggle, Workflow, RequestID string }
		dec := json.NewDecoder(http.MaxBytesReader(w, req.Body, 65536))
		dec.DisallowUnknownFields()
		key := req.Header.Get("Idempotency-Key")
		if dec.Decode(&msg) != nil || !errors.Is(dec.Decode(new(any)), io.EOF) || key == "" || key != msg.RequestID {
			http.Error(w, "request key mismatch", http.StatusBadRequest)
			return
		}
		var receipt string
		err := c.update(func(s *state) error {
			if s.Active.Name != msg.Gaggle+"/"+msg.Workflow {
				return errors.New("workflow unavailable")
			}
			r, err := s.submit(c.now(), who.Name, key, s.Active.Name)
			if err == nil {
				receipt = r.ID
			}
			return err
		})
		if err != nil {
			http.Error(w, err.Error(), http.StatusConflict)
			return
		}
		w.WriteHeader(http.StatusAccepted)
		_ = json.NewEncoder(w).Encode(map[string]string{"acceptanceId": receipt, "state": "accepted"})
		return
	}
	if req.Method != "GET" {
		http.Error(w, "forbidden", http.StatusForbidden)
		return
	}
	if strings.Contains(req.URL.Path, "/artifacts/") {
		c.artifact(w, req)
		return
	}
	var out any
	err := c.update(func(s *state) error {
		if req.URL.Path == "/.well-known/goobers" {
			out = map[string]string{"profile": "slim", "generation": s.Active.ID(), "triggers": "/api/v1/triggers"}
			return nil
		}
		for _, r := range s.Runs {
			switch req.URL.Path {
			case "/api/v1/triggers/" + r.ID:
				out = r.receipt()
			case "/api/v1/runs/" + r.ID:
				out = map[string]string{"runId": r.ID, "phase": r.Phase}
			case "/api/v1/runs/" + r.ID + "/events":
				cursor := req.Header.Get("Last-Event-ID")
				n, err := strconv.Atoi(cursor)
				if (cursor != "" && err != nil) || n < 0 || n > len(r.Events) {
					return errors.New("bad cursor")
				}
				out = r.Events[n:min(n+100, len(r.Events))]
			default:
				continue
			}
			return nil
		}
		return errors.New("missing resource")
	})
	if err != nil {
		http.Error(w, err.Error(), http.StatusNotFound)
		return
	}
	b, _ := json.Marshal(out)
	tag := strconv.Quote(digest(b))
	w.Header().Set("ETag", tag)
	if req.Header.Get("If-None-Match") == tag {
		w.WriteHeader(http.StatusNotModified)
		return
	}
	_, _ = w.Write(b)
}

func (r *Run) receipt() map[string]string {
	out := map[string]string{"acceptanceId": r.ID, "state": "accepted"}
	for _, e := range r.Events {
		switch e.Kind {
		case "dispatch":
			out["state"] = "dispatching"
		case "confirmed", "result":
			out["state"] = "dispatched"
			out["runId"] = r.ID
			return out
		}
	}
	return out
}

// A digest alone never authorizes access. Resolve it through this run's events.
func (c *Controller) artifact(w http.ResponseWriter, req *http.Request) {
	var data []byte
	err := c.update(func(s *state) error {
		for _, r := range s.Runs {
			hash, ok := strings.CutPrefix(req.URL.Path, "/api/v1/runs/"+r.ID+"/artifacts/")
			if !ok {
				continue
			}
			for _, e := range r.Events {
				for _, h := range e.Artifacts {
					if hash == h {
						var err error
						data, err = c.blob(hash)
						return err
					}
				}
			}
		}
		return errors.New("unknown artifact")
	})
	if err != nil {
		http.Error(w, err.Error(), http.StatusNotFound)
		return
	}
	w.Header().Set("Content-Type", "application/octet-stream")
	_, _ = w.Write(data)
}
