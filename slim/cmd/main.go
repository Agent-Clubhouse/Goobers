// Command slim is a standalone, Git-probe-only reference host for the slim API.
package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net"
	"net/http"
	"os"
	"runtime"
	"time"

	"github.com/goobers/goobers/slim"
)

var host = slim.Resources{OS: runtime.GOOS, Tools: []string{"git"}}

func printJSON(v any) error { return json.NewEncoder(os.Stdout).Encode(v) }

func git(ctx context.Context, j slim.Job) slim.Result {
	fmt.Fprintf(os.Stderr, "%s visit %d attempt %d\n", j.Stage.Name, j.Visit, j.Attempt)
	return slim.Scratch(ctx, j, []string{"git", "--version"})
}

func run(args []string) error {
	usage := errors.New("usage: slim plan FILE | run FILE STORE KEY | serve FILE STORE KEY | status STORE KEY | worker URL")
	if len(args) < 2 {
		return usage
	}
	if args[0] == "worker" {
		cli := slim.Client{URL: args[1], Token: os.Getenv("SLIM_TOKEN")}
		ran, err := cli.Once(context.Background(), git)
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
	if args[0] == "status" && len(args) == 3 {
		c, err := slim.Open(args[1], host, nil)
		if err != nil {
			return err
		}
		defer func() { _ = c.Close() }()
		r, err := c.Inspect(args[2])
		if err != nil {
			return err
		}
		return printJSON(r)
	}
	if len(args) != 4 || (args[0] != "run" && args[0] != "serve") {
		return usage
	}
	p, err := slim.Read(args[1], false)
	if err != nil {
		return err
	}
	if len(p.Roles) > 0 {
		return errors.New("use the slim API with a model worker and human decision channel")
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
	for r.Active() {
		j, err := c.Pull("local", host)
		if err != nil {
			return err
		}
		if j == nil {
			break
		}
		ctx, cancel := context.WithDeadline(context.Background(), j.Deadline)
		result := git(ctx, *j)
		cancel()
		if err := c.Complete("local", j.Key, j.Token, result); err != nil {
			return err
		}
		r, err = c.Inspect(args[3])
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
