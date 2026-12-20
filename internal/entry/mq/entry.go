// +----------------------------------------------------------------------
// | darkerjoe [ TheNightGaveMeBlackEyes,ButIUseThemToSearchForLight ]
// +----------------------------------------------------------------------
// | Copyright (c) 2026 darkerjoe
// +----------------------------------------------------------------------
// | Licensed ( MIT )
// +----------------------------------------------------------------------
// | Author: darkerjoe <xujoehall@gmail.com> | <gzxuchao@163.com>
// +----------------------------------------------------------------------
// | Description: Package mq provides the built-in message queue entry shell.
// +----------------------------------------------------------------------

// Package mq provides the built-in message queue entry shell.
package mq

import (
	"context"
	"errors"
	"fmt"

	"github.com/darkerjoe/liongo/v8/core"
)

func init() {
	core.RegisterEntry("mq", New)
}

// Message is a transport-neutral queue message.
type Message struct {
	ID         string
	Topic      string
	Action     string
	Payload    any
	Metadata   map[string][]string
	Attributes map[string]any
}

// Handler returns ack/retry decisions.
type Handler func(ctx context.Context, message Message) (ack bool, retry bool, err error)

// Consumer is implemented by MQ adapters (Kafka, RabbitMQ, Redis, ...).
type Consumer interface {
	Consume(ctx context.Context, handler Handler) error
}

// Options configures the MQ entry.
type Options struct {
	Consumer Consumer
	UseRoute bool
}

// RouteDispatcher is kept as an alias for compatibility inside this entry.
type RouteDispatcher = core.RouteDispatcher

// Entry is the built-in MQ entry shell.
type Entry struct {
	opts Options
}

// New creates the MQ entry.
func New(config map[string]any) (core.Entry, error) {
	opts := Options{}
	opts.Consumer, _ = config["consumer"].(Consumer)
	opts.UseRoute, _ = config["use_route"].(bool)
	if opts.Consumer == nil {
		return nil, errors.New("entry mq: consumer is required")
	}
	return &Entry{opts: opts}, nil
}

func (e *Entry) Name() string { return "mq" }

func (e *Entry) Run(ctx context.Context, app core.Dispatcher) error {
	return e.opts.Consumer.Consume(ctx, func(ctx context.Context, message Message) (bool, bool, error) {
		var (
			reply core.Reply
			err   error
		)
		if e.opts.UseRoute {
			routeApp, ok := app.(RouteDispatcher)
			if !ok {
				return false, true, errors.New("entry mq: route dispatcher is not available")
			}
			request, projectErr := (Requester{}).Project(ctx, message)
			if projectErr != nil {
				return false, true, projectErr
			}
			reply, err = routeApp.DispatchRoute(ctx, request)
		} else {
			attributes := make(map[string]any, len(message.Attributes)+3)
			for key, value := range message.Attributes {
				attributes[key] = value
			}
			attributes["mq.message_id"] = message.ID
			attributes["mq.topic"] = message.Topic
			reply, err = app.Dispatch(ctx, core.Invocation{
				Entry:      "mq",
				Action:     message.Action,
				Payload:    message.Payload,
				Metadata:   message.Metadata,
				Attributes: attributes,
			})
		}
		if err != nil {
			return false, true, fmt.Errorf("entry mq: dispatch: %w", err)
		}
		if reply.Error != nil {
			return false, true, reply.Error
		}
		retry := reply.IntAttr("mq.retry") != 0
		ack := true
		if _, ok := reply.Attr("mq.ack"); ok {
			ack = reply.IntAttr("mq.ack") != 0
		}
		return ack, retry, nil
	})
}
