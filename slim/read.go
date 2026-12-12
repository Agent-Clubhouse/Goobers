package slim

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"gopkg.in/yaml.v3"

	"github.com/goobers/goobers/internal/strictyaml"
	"github.com/goobers/goobers/internal/workflow"
	v30 "github.com/goobers/goobers/internal/workflow/v_3_0"
)

func single(b []byte, v any) error {
	d := yaml.NewDecoder(bytes.NewReader(b))
	d.KnownFields(true)
	if err := d.Decode(v); err != nil {
		return err
	}
	if !errors.Is(d.Decode(new(any)), io.EOF) {
		return errors.New("expected one YAML document")
	}
	return nil
}

// Read lowers a Goobers workflow or a factory.yaml to a pinned plan.
// Reject unsupported fields instead of dropping execution requirements.
func Read(path string, preview bool) (Plan, error) {
	if filepath.Base(path) == "factory.yaml" {
		return readFactory(filepath.Dir(path))
	}
	b, err := os.ReadFile(path)
	if err != nil {
		return Plan{}, err
	}
	return legacy(b, preview)
}

func legacy(b []byte, preview bool) (Plan, error) {
	var doc struct {
		APIVersion string `yaml:"apiVersion"`
		Kind       string
		DSL        string `yaml:"dslVersion"`
		Metadata   struct{ Name string }
		Spec       struct {
			Gaggle, Start string
			Triggers      []struct{ Type string }
			Tasks         []struct {
				Name, Type, Goal, Next string
				Run                    struct {
					Command   []string
					Workspace string
				}
				Inputs struct {
					ResultFile string `yaml:"resultFile"`
				}
				Expected []string `yaml:"expectedOutputs"`
				Timeout  int      `yaml:"timeoutSeconds"`
			}
			Gates []struct {
				Name, Evaluator string
				Automated       struct {
					Check  string
					Params struct{ Equals string }
				}
				Branches struct{ Pass, Fail string }
			}
		}
	}
	if err := single(b, &doc); err != nil {
		return Plan{}, err
	}
	if doc.Kind != "Workflow" || doc.APIVersion != "goobers.dev/v1alpha1" {
		return Plan{}, errors.New("expected Goobers Workflow v1alpha1")
	}
	if doc.DSL == "" {
		return Plan{}, errors.New("DVL001 set dslVersion")
	}
	if doc.DSL == "3.1" && !preview {
		return Plan{}, errors.New("DVL011 preview requires opt-in")
	}
	for _, tr := range doc.Spec.Triggers {
		if tr.Type != "manual" {
			return Plan{}, errors.New("use Goobers for automated triggers")
		}
	}
	def := workflow.Definition{Name: doc.Metadata.Name, Version: 1, DSLVersion: doc.DSL}
	if err := strictyaml.Unmarshal(b, &def); err != nil {
		return Plan{}, err
	}
	machine, err := workflow.Compile(def, workflow.WithPreviewFeatures(preview))
	if err != nil {
		return Plan{}, err
	}
	p := Plan{Name: doc.Spec.Gaggle + "/" + machine.Def.Name, Start: machine.Def.Spec.Start}
	for _, t := range machine.Def.Spec.Tasks {
		if t.Type != "deterministic" || t.Run == nil || t.Run.Workspace != "scratch" || len(t.Run.Command) == 0 {
			return Plan{}, fmt.Errorf("%s: require scratch command", t.Name)
		}
		s := Stage{Name: t.Name, Prompt: t.Goal, Next: t.Next, Command: t.Run.Command, ResultFile: t.Inputs["resultFile"], Timeout: time.Duration(t.TimeoutSeconds) * time.Second}
		s.Needs.Tools = []string{t.Run.Command[0]}
		if slices.Equal(s.Command, []string{"git", "--version"}) {
			s.ReplaySafe = true
			s.Attempts = 3
		}
		if v30.EnforcesExpectedOutputs(doc.DSL, t) {
			s.Expected = t.ExpectedOutputs
		}
		if _, ok := machine.Gate(t.Next); ok {
			s.Failure = t.Next
		}
		p.Stages = append(p.Stages, s)
	}
	for _, g := range machine.Def.Spec.Gates {
		if g.Evaluator != "automated" || g.Automated == nil || g.Automated.Check != "status-equals" {
			return Plan{}, fmt.Errorf("%s: unsupported check", g.Name)
		}
		pass, _ := workflow.BranchTarget(g, "pass")
		fail, _ := workflow.BranchTarget(g, "fail")
		p.Stages = append(p.Stages, Stage{Name: g.Name, Next: pass, Failure: fail, Check: &Check{Status: g.Automated.Params["equals"]}})
	}
	return p, nil
}

type defaults struct {
	Model   string
	Secrets []string
}
type worker struct {
	defaults    `yaml:",inline"`
	SpawnableBy []string `yaml:"spawnableBy"`
	WorkerRole  string   `yaml:"workerRole"`
}
type gate struct{ Prompt, Outputs string }
type stageSpec struct {
	Worker string
	Prompt any
	Gates  map[string]gate
	To     yaml.Node
}

type factory struct {
	Version      string `yaml:"schemaVersion"`
	Name         string
	Secrets      []string
	Repositories []struct{ Owner, Name string }
	Defaults     defaults `yaml:"workerDefaults"`
	Blueprint    struct {
		Worker string
		Start  struct{ To string }
		Stages map[string]stageSpec
	}
}

func file(root *os.Root, path string) ([]byte, error) {
	if !filepath.IsLocal(path) {
		return nil, fmt.Errorf("invalid relative path %s", path)
	}
	dir := "."
	for _, part := range strings.Split(filepath.Clean(path), string(os.PathSeparator)) {
		dir = filepath.Join(dir, part)
		info, err := root.Lstat(dir)
		if err != nil {
			return nil, err
		}
		if info.Mode()&os.ModeSymlink != 0 {
			return nil, fmt.Errorf("symlink %s", dir)
		}
	}
	return root.ReadFile(path)
}

func readFactory(dir string) (Plan, error) {
	root, err := os.OpenRoot(dir)
	if err != nil {
		return Plan{}, err
	}
	defer func() { _ = root.Close() }()
	b, err := file(root, "factory.yaml")
	if err != nil {
		return Plan{}, err
	}
	var f factory
	if err := single(b, &f); err != nil {
		return Plan{}, err
	}
	bp := f.Blueprint
	if f.Version != "0.1" || f.Defaults.Model == "" || len(f.Repositories) == 0 || bp.Start.To == "end" || (bp.Start.To == "" && bp.Stages != nil) {
		return Plan{}, errors.New("require Open Factory 0.1, model, repositories and stage start")
	}
	p := Plan{Name: f.Name, Start: bp.Start.To, Roles: map[string]Role{}, Visits: 2}
	for _, repo := range f.Repositories {
		if repo.Owner == "" || repo.Name == "" {
			return Plan{}, errors.New("missing repository identity")
		}
		p.Repositories = append(p.Repositories, repo.Owner+"/"+repo.Name)
	}
	foreman, err := f.readWorkers(root, p.Roles)
	if err != nil {
		return Plan{}, err
	}
	if foreman == "" || (bp.Stages != nil && bp.Worker != foreman) {
		return Plan{}, errors.New("root must name the sole foreman")
	}
	p.Foreman = foreman
	if bp.Stages == nil {
		return readAutomation(root, p)
	}
	for _, name := range slices.Sorted(maps.Keys(bp.Stages)) {
		spec := bp.Stages[name]
		if name == "" || strings.Contains(name, "/") || slices.Contains([]string{"start", "end", "foreman"}, name) {
			return Plan{}, fmt.Errorf("invalid stage %s", name)
		}
		stages, err := spec.lower(root, name, foreman)
		if err != nil {
			return Plan{}, fmt.Errorf("%s: %w", name, err)
		}
		p.Stages = append(p.Stages, stages...)
	}
	return p, p.Validate(Resources{})
}

func (s stageSpec) lower(root *os.Root, name, lead string) ([]Stage, error) {
	task := Stage{Name: name, Role: s.Worker, Delegated: s.Worker != lead}
	if task.Role == "" {
		return nil, errors.New("worker required")
	}
	prompt, err := s.prompt(root)
	if err != nil {
		return nil, err
	}
	task.Prompt = prompt
	var tail []Stage
	var decision Stage
	decision.Name = name + "/route"
	decision.Role = lead
	switch s.To.Kind {
	case yaml.ScalarNode:
		if s.To.Value == "" || strings.Contains(s.To.Value, "/") || strings.HasPrefix(s.To.Value, "@") {
			return nil, errors.New("invalid edge")
		}
		if s.To.Value != "end" {
			task.Next = s.To.Value
		}
	case yaml.SequenceNode:
		var edges []struct{ Stage, When string }
		if err := s.To.Decode(&edges); err != nil {
			return nil, err
		}
		for _, e := range edges {
			if e.Stage == "" || strings.Contains(e.Stage, "/") || e.When == "" || strings.HasPrefix(e.Stage, "@") {
				return nil, errors.New("invalid semantic edge")
			}
			if e.Stage == "end" {
				e.Stage = ""
			}
			decision.Choices = append(decision.Choices, Choice{When: e.When, Target: e.Stage})
		}
		if len(edges) == 0 {
			return nil, errors.New("empty transitions")
		}
		task.Next = decision.Name
	default:
		return nil, errors.New("missing to")
	}
	if len(s.Gates) > 1 {
		return nil, errors.New("only one unconditional yes/no question per stage supported")
	}
	for key, q := range s.Gates {
		if q.Outputs != "yes or no" || q.Prompt == "" || strings.ContainsAny(key, "/.") || key == "route" {
			return nil, errors.New("require a named yes or no question")
		}
		n := name + "/" + key
		tail = append(tail, Stage{Name: n, Question: &Question{Actor: "reader", Prompt: q.Prompt, Answers: map[string]string{"yes": task.Next, "no": task.Next}}})
		task.Next = n
		decision.Inputs = map[string]string{key: n + ".answer"}
	}
	if len(decision.Choices) > 0 {
		tail = append(tail, decision)
	}
	return append([]Stage{task}, tail...), nil
}

// Trigger is the supported single automation filter.
type Trigger struct {
	Provider, Event string
	Filter          map[string]string
}

func readAutomation(root *os.Root, p Plan) (Plan, error) {
	p.Start = p.Foreman
	task := Stage{Name: p.Foreman, Role: p.Foreman}
	for _, role := range p.Roles {
		for _, who := range role.SpawnableBy {
			if _, ok := p.Roles[who]; !ok {
				return Plan{}, fmt.Errorf("unknown parent %s", who)
			}
		}
	}
	dir, err := root.Open("automations")
	if err == nil {
		entries, err := dir.ReadDir(-1)
		_ = dir.Close()
		if err != nil || len(entries) != 1 {
			return Plan{}, errors.New("expected one automation")
		}
		b, err := file(root, filepath.Join("automations", entries[0].Name(), "automation.md"))
		if err != nil {
			return Plan{}, err
		}
		txt, ok := strings.CutPrefix(strings.ReplaceAll(string(b), "\r\n", "\n"), "---\n")
		front, body, end := strings.Cut(txt, "\n---\n")
		var doc struct{ Triggers []Trigger }
		if !ok || !end || single([]byte(front), &doc) != nil || len(doc.Triggers) != 1 {
			return Plan{}, errors.New("expected one automation trigger")
		}
		p.Trigger = &doc.Triggers[0]
		task.Prompt = body
	} else if !errors.Is(err, os.ErrNotExist) {
		return Plan{}, err
	}
	p.Stages = []Stage{task}
	return p, p.Validate(Resources{})
}

// CanSpawn checks resolved sibling authority outside a blueprint.
func (p Plan) CanSpawn(parent, child string) bool {
	role, ok := p.Roles[child]
	if !ok || child == parent || p.Start != p.Foreman {
		return false
	}
	if role.SpawnableBy == nil {
		return parent == p.Foreman
	}
	return slices.Contains(role.SpawnableBy, parent)
}

// Receive accepts a delivery from an authenticated event peer.
func (c *Controller) Receive(provider, event, key string, fields map[string]string) error {
	return c.update(func(s *state) error {
		t := s.Active.Trigger
		if t == nil || provider != t.Provider || event != t.Event {
			return nil
		}
		for k, v := range t.Filter {
			if fields[k] != v {
				return nil
			}
		}
		b, err := json.Marshal(fields)
		if err != nil {
			return err
		}
		_, err = s.submit(c.now(), provider, "automation/"+key, string(b))
		return err
	})
}

func (f factory) readWorkers(root *os.Root, roles map[string]Role) (string, error) {
	bp := f.Blueprint
	workers, err := root.Open("workers")
	if err != nil {
		return "", err
	}
	entries, err := workers.ReadDir(-1)
	_ = workers.Close()
	if err != nil {
		return "", err
	}
	foreman := ""
	for _, entry := range entries {
		name := entry.Name()
		raw, err := file(root, filepath.Join("workers", name, "worker.md"))
		if err != nil {
			return "", err
		}
		text := strings.ReplaceAll(string(raw), "\r\n", "\n")
		text, ok := strings.CutPrefix(text, "---\n")
		front, body, end := strings.Cut(text, "\n---\n")
		if !ok || !end {
			return "", fmt.Errorf("%s: malformed worker frontmatter", name)
		}
		var w worker
		if err := single([]byte(front), &w); err != nil {
			return "", fmt.Errorf("%s: %w", name, err)
		}
		if w.WorkerRole == "foreman" {
			if foreman != "" {
				return "", errors.New("multiple foremen")
			}
			foreman = name
		}
		if w.Model == "" {
			w.Model = f.Defaults.Model
		}
		if w.Secrets == nil {
			w.Secrets = f.Defaults.Secrets
		}
		for _, secret := range w.Secrets {
			if !slices.Contains(f.Secrets, secret) {
				return "", fmt.Errorf("%s: undeclared secret name", name)
			}
		}
		if bp.Stages != nil && w.SpawnableBy != nil {
			return "", errors.New("spawnableBy forbidden in blueprint")
		}
		roles[name] = Role{Model: w.Model, Instructions: body, Secrets: w.Secrets, SpawnableBy: w.SpawnableBy}
	}
	return foreman, nil
}

func (s stageSpec) prompt(root *os.Root) (string, error) {
	var text string
	switch prompt := s.Prompt.(type) {
	case string:
		text = prompt
	case map[string]any:
		path, ok := prompt["file"].(string)
		if !ok || len(prompt) != 1 {
			return "", errors.New("invalid prompt reference")
		}
		b, err := file(root, path)
		if err != nil {
			return "", err
		}
		text = string(b)
	}
	if text == "" {
		return "", errors.New("missing prompt")
	}
	return text, nil
}
