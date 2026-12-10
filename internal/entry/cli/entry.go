// Package cli provides the built-in one-shot CLI entry.
package cli

import (
	"context"
	"errors"
	"fmt"
	"os"
	"strings"

	"github.com/darkerjoe/liongo/core"
)

func init() {
	core.RegisterEntry("cli", New)
}

// Options configures the CLI entry.
type Options struct {
	Commands *Registry
	Legacy   func(context.Context) error
}

// Entry is the built-in one-shot CLI entry.
type Entry struct {
	opts Options
}

// New creates the CLI entry from an assembly config.
func New(config map[string]any) (core.Entry, error) {
	opts := Options{}
	opts.Commands, _ = config["commands"].(*Registry)
	opts.Legacy, _ = config["legacy"].(func(context.Context) error)
	if opts.Commands == nil && opts.Legacy == nil {
		return nil, errors.New("entry cli: commands or legacy runner is required")
	}
	return &Entry{opts: opts}, nil
}

func (e *Entry) Name() string { return "cli" }

func (e *Entry) Run(ctx context.Context, app core.Dispatcher) error {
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
			if reply.Data != nil {
				fmt.Fprintln(os.Stdout, reply.Data)
			}
			if code := reply.IntAttr("cli.exit_code"); code != 0 {
				return &core.ExitError{Code: code}
			}
			return nil
		}
	}
	if e.opts.Legacy != nil {
		return e.opts.Legacy(ctx)
	}
	return errors.New("entry cli: command not found")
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
