package slim

import (
	"errors"
	"slices"
	"strings"

	api "github.com/goobers/goobers/api/v1alpha1"
	"github.com/goobers/goobers/internal/fanout"
	"github.com/goobers/goobers/internal/journal"
)

type slot struct {
	ref  journal.FanOutSourceRef
	data []byte
}

func (c *Controller) freeze(r *Run, g *Group) ([]*Job, error) {
	if g.Source == "" {
		return g.freeze(nil)
	}
	stage, key, _ := strings.Cut(g.Source, ".")
	for i := len(r.Events) - 1; i >= 0; i-- {
		e := r.Events[i]
		if e.Stage != stage || e.Kind != "result" {
			continue
		}
		hash := e.Artifacts[key]
		data, err := c.blob(hash)
		if err != nil {
			return nil, err
		}
		ref := journal.FanOutSourceRef{Task: stage, Slot: key, Visit: uint64(e.Visit), Attempt: e.Attempt, Size: int64(len(data)), Digest: "sha256:" + hash, MediaType: fanout.SourceMediaType}
		return g.freeze(&slot{ref, data})
	}
	return nil, errors.New("missing group source")
}

func (g *Group) selectArms(src *slot) ([]string, error) {
	def := api.Parallel{Name: "group", Selection: &api.ParallelSelection{Source: api.FanOutSource{Task: src.ref.Task, Slot: src.ref.Slot}}}
	for _, name := range g.Arms {
		def.Branches = append(def.Branches, api.Branch{Name: name, Optional: slices.Contains(g.Optional, name)})
	}
	selected, err := fanout.FreezeSelection(def, src.ref, src.data, fanout.MaxSourceBytes)
	return selected.Selected, err
}

func summary(jobs []*Job, mapped bool) map[string]any {
	details, results := []any{}, []any{}
	for i, j := range jobs {
		status := j.Status
		if status == "success" {
			status = "succeeded"
		}
		row := map[string]any{"branch": i + 1, "name": j.Arm, "status": status, "artifacts": 0}
		if mapped {
			row["mapItemIdentity"] = j.Arm
			row["mapItemDigest"] = j.ItemDigest
			results = append(results, map[string]any{"identity": j.Arm, "digest": j.ItemDigest, "branch": i + 1, "status": status, "outputs": j.Outputs, "integrity": "derived"})
		}
		details = append(details, row)
	}
	if mapped {
		return map[string]any{"mapCompleteness": details, "mapResults": results}
	}
	return map[string]any{"branchCompleteness": details}
}
