// +----------------------------------------------------------------------
// | darkerjoe [ TheNightGaveMeBlackEyes,ButIUseThemToSearchForLight ]
// +----------------------------------------------------------------------
// | Copyright (c) 2026 darkerjoe
// +----------------------------------------------------------------------
// | Licensed ( MIT )
// +----------------------------------------------------------------------
// | Author: darkerjoe <xujoehall@gmail.com> | <gzxuchao@163.com>
// +----------------------------------------------------------------------
// | Description: Package cli provides the built-in one-shot CLI entry.
// +----------------------------------------------------------------------

// Package cli provides the built-in one-shot CLI entry.
package cli

import (
	"context"
	"errors"
	"fmt"
	"os"
	"strings"

	"github.com/darkerjoe/liongo/v8/core"
)

func init() {
	core.RegisterEntry("cli", New)
}

// Options configures the CLI entry.
type Options struct {
	Commands *Registry
	Legacy   func(context.Context) error
	UseRoute bool
}

// RouteDispatcher is kept as an alias for compatibility inside this entry.
type RouteDispatcher = core.RouteDispatcher

// Entry is the built-in one-shot CLI entry.
type Entry struct {
	opts Options
}

// New creates the CLI entry from an assembly config.
func New(config map[string]any) (core.Entry, error) {
	opts := Options{}
	opts.Commands, _ = config["commands"].(*Registry)
	opts.Legacy, _ = config["legacy"].(func(context.Context) error)
	opts.UseRoute, _ = config["use_route"].(bool)
	if opts.Commands == nil && opts.Legacy == nil && !opts.UseRoute {
		return nil, errors.New("entry cli: commands, legacy runner or use_route is required")
	}
	return &Entry{opts: opts}, nil
}

func (e *Entry) Name() string { return "cli" }

func (e *Entry) Run(ctx context.Context, app core.Dispatcher) error {
	if e.opts.UseRoute {
		routeApp, ok := app.(RouteDispatcher)
		if !ok {
			return errors.New("entry cli: route dispatcher is not available")
		}
		request, err := (Requester{}).Project(ctx, os.Args[1:])
		if err != nil {
			return err
		}
		reply, err := routeApp.DispatchRoute(ctx, request)
		if err != nil {
			return err
		}
		return writeReply(reply)
	}
	command, args := commandFromArgs(os.Args[1:])
	if command != "" && e.opts.Commands != nil {
		if _, ok := e.opts.Commands.Lookup(command); ok {
			reply, err := app.Dispatch(ctx, core.Invocation{
				Entry:   "cli",
				Action:  "cli:" + command,
				Payload: parseArgs(args),
				Attributes: map[string]any{
					"cli.command": command,
					"cli.args":    args,
				},
			})
			if err != nil {
				return err
			}
			if reply.Error != nil {
				return reply.Error
			}
			return writeReply(reply)
		}
	}
	if e.opts.Legacy != nil {
		return e.opts.Legacy(ctx)
	}
	return errors.New("entry cli: command not found")
}

func writeReply(reply core.Reply) error {
	if reply.Error != nil {
		return reply.Error
	}
	if reply.Data != nil {
		fmt.Fprintln(os.Stdout, reply.Data)
	}
	if code := reply.IntAttr("cli.exit_code"); code != 0 {
		return &core.ExitError{Code: code}
	}
	return nil
}

func commandFromArgs(args []string) (string, []string) {
	for i, arg := range args {
		if strings.HasPrefix(arg, "-") {
			continue
		}
		return arg, args[i+1:]
	}
	return "", args
}

func parseArgs(args []string) map[string]string {
	payload := make(map[string]string)
	for _, arg := range args {
		arg = strings.TrimLeft(arg, "-")
		key, value, ok := strings.Cut(arg, "=")
		if !ok || key == "" {
			continue
		}
		payload[key] = value
	}
	return payload
}
