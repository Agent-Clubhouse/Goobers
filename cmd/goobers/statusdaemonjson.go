package main

import (
	"encoding/json"
	"io"
	"time"

	"github.com/goobers/goobers/internal/instance"
)

func reportDaemonStatusJSON(layout instance.Layout, now time.Time, stdout, stderr io.Writer) int {
	root := inspectStatusRoot(layout, now)
	output := struct {
		Root statusRootIdentity `json:"root"`
	}{Root: root}
	if err := json.NewEncoder(stdout).Encode(output); err != nil {
		pf(stderr, "error: encode daemon status: %v\n", err)
		return 2
	}
	if root.IdentityProblem != "" || root.LifecycleProblem != "" || root.DecommissionedAt != nil {
		pf(stderr, "error: instance root identity or lifecycle could not be verified\n")
		return 1
	}
	switch root.DaemonState {
	case "healthy", "unhealthy", "not-running":
		return 0
	default:
		pf(stderr, "error: daemon ownership or heartbeat could not be verified\n")
		return 1
	}
}
