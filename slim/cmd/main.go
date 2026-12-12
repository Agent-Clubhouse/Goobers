// Command slim is a local host for the slim API.
package main

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"slices"
	"strconv"
	"time"

	"github.com/goobers/goobers/slim"
)

var host = slim.Resources{OS: runtime.GOOS, Tools: []string{"git"}}

func printJSON(v any) error { return json.NewEncoder(os.Stdout).Encode(v) }

func execute(ctx context.Context, j slim.Job) slim.Result {
	fmt.Fprintf(os.Stderr, "%s visit %d attempt %d\n", j.Stage.Name, j.Visit, j.Attempt)
	if j.Stage.Role != "" {
		return model(ctx, j)
	}
	for _, argv := range commands {
		if slices.Equal(argv, j.Stage.Command) {
			return slim.Scratch(ctx, j, argv)
		}
	}
	return slim.Result{Status: "blocked", Reason: "command not approved"}
}

var commands = [][]string{{"git", "--version"}}

func run(args []string) error {
	if len(args) == 1 && args[0] == "demo" {
		return demo()
	}
	if err := configure(); err != nil {
		return err
	}
	usage := errors.New("usage: slim demo | plan FILE | run FILE STORE KEY | serve FILE STORE KEY | status STORE KEY | worker URL | decide STORE KEY STAGE VISIT ANSWER")
	if len(args) < 2 {
		return usage
	}
	if args[0] == "worker" {
		cli := slim.Client{URL: args[1], Token: os.Getenv("SLIM_TOKEN")}
		ran, err := cli.Once(context.Background(), execute)
		if err == nil && !ran {
			fmt.Fprintln(os.Stderr, "no job available")
		}
		return err
	}
	if args[0] == "plan" {
		p, err := slim.Read(args[1], false)
		if err != nil {
			return err
		}
		if err := p.Validate(host); err != nil {
			return err
		}
		return printJSON(p)
	}
	if (args[0] == "status" && len(args) == 3) || (args[0] == "decide" && len(args) == 6) {
		c, err := slim.Open(args[1], host, nil)
		if err != nil {
			return err
		}
		defer func() { _ = c.Close() }()
		if args[0] == "decide" {
			visit, err := strconv.Atoi(args[4])
			if err != nil {
				return err
			}
			return c.Decide(args[2], slim.Decision{Actor: "reader", Stage: args[3], Visit: visit, Answer: args[5]})
		}
		r, err := c.Inspect(args[2])
		if err != nil {
			return err
		}
		return printJSON(r)
	}
	if len(args) != 4 || (args[0] != "run" && args[0] != "serve") {
		return usage
	}
	return start(args)
}
func start(args []string) error {
	p, err := slim.Read(args[1], false)
	if err != nil {
		return err
	}
	if len(p.Roles) > 0 && args[0] == "run" && os.Getenv("SLIM_MODEL") == "" {
		return errors.New("bind a local model peer with SLIM_MODEL")
	}
	if args[0] == "run" {
		for _, s := range p.Stages {
			if len(s.Command) > 0 && !slices.ContainsFunc(commands, func(a []string) bool { return slices.Equal(a, s.Command) }) {
				return fmt.Errorf("%s: approve the exact command in SLIM_COMMANDS", s.Name)
			}
		}
	}
	var peers []slim.Peer
	if args[0] == "serve" {
		if err := json.Unmarshal([]byte(os.Getenv("SLIM_PEERS")), &peers); err != nil || len(peers) == 0 {
			return errors.New("configure SLIM_PEERS")
		}
		for i := range peers {
			peers[i].Offer = host
		}
	}
	c, err := slim.Open(args[2], host, nil)
	if err != nil {
		return err
	}
	defer func() { _ = c.Close() }()
	if err := c.Apply(p); err != nil {
		return err
	}
	r, err := c.Submit("operator", args[3], p.Name)
	if err != nil {
		return err
	}
	if args[0] == "serve" {
		listen, err := net.Listen("tcp", "127.0.0.1:0")
		if err != nil {
			return err
		}
		fmt.Printf("http://%s\n", listen.Addr())
		server := http.Server{Handler: c.Handler(peers), ReadHeaderTimeout: 5 * time.Second, ReadTimeout: 20 * time.Second, WriteTimeout: 20 * time.Second}
		return server.Serve(listen)
	}
	return drive(c, r, args[3])
}
func drive(c *slim.Controller, r *slim.Run, key string) error {
	for r.Active() {
		j, err := c.Pull("local", host)
		if err != nil {
			return err
		}
		if j == nil {
			r, err = c.Inspect(key)
			if err != nil {
				return err
			}
			break
		}
		ctx, cancel := context.WithDeadline(context.Background(), j.Deadline)
		result := execute(ctx, *j)
		cancel()
		if err := c.Complete("local", j.Key, j.Token, result); err != nil {
			return err
		}
		r, err = c.Inspect(key)
		if err != nil {
			return err
		}
	}
	if err := printJSON(r); err != nil {
		return err
	}
	if r.Phase != "completed" {
		return errors.New(r.Phase + " " + r.Reason)
	}
	return nil
}

func main() {
	if err := run(os.Args[1:]); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

// The trusted peer receives no inherited environment and no controller token.
// Only the configured executable can handle model jobs.
func model(ctx context.Context, j slim.Job) slim.Result {
	denied := slim.Result{Status: "blocked", Reason: "model peer unavailable"}
	path := os.Getenv("SLIM_MODEL")
	if !filepath.IsAbs(path) || len(j.Role.Secrets) > 1 {
		return denied
	}
	j.Token = ""
	invoke := func(value string) slim.Result {
		b, err := json.Marshal(j)
		if err != nil {
			return denied
		}
		cmd := exec.CommandContext(ctx, path)
		cmd.Stdin = bytes.NewReader(b)
		cmd.Env = []string{}
		if value != "" {
			cmd.Env = append(cmd.Env, "SLIM_SECRET="+value)
		}
		dir, err := os.MkdirTemp("", "slim-model-")
		if err != nil {
			return denied
		}
		defer func() { _ = os.RemoveAll(dir) }()
		cmd.Dir = dir
		output, err := cmd.Output()
		var result slim.Result
		if err != nil || len(output) > 1<<20 || json.Unmarshal(output, &result) != nil {
			return denied
		}
		return result
	}
	if len(j.Role.Secrets) == 0 {
		return invoke("")
	}
	var bound map[string]string
	if json.Unmarshal([]byte(os.Getenv("SLIM_BINDINGS")), &bound) != nil {
		return denied
	}
	name := j.Role.Secrets[0]
	return slim.WithCredential(j, name, bound[name], invoke)
}

func configure() error {
	if raw := os.Getenv("SLIM_COMMANDS"); raw != "" {
		if err := json.Unmarshal([]byte(raw), &commands); err != nil {
			return errors.New("SLIM_COMMANDS must be a JSON array of argv arrays")
		}
		host.Tools = nil
		for _, argv := range commands {
			if len(argv) == 0 {
				return errors.New("empty command")
			}
			host.Tools = append(host.Tools, argv[0])
		}
	}

	return nil
}
