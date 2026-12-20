// +----------------------------------------------------------------------
// | darkerjoe [ TheNightGaveMeBlackEyes,ButIUseThemToSearchForLight ]
// +----------------------------------------------------------------------
// | Copyright (c) 2026 darkerjoe
// +----------------------------------------------------------------------
// | Licensed ( MIT )
// +----------------------------------------------------------------------
// | Author: darkerjoe <xujoehall@gmail.com> | <gzxuchao@163.com>
// +----------------------------------------------------------------------
// | Description: 源代码：internal/entry/mq/requester.go
// +----------------------------------------------------------------------

package mq

import (
	"context"
	"errors"

	"github.com/darkerjoe/liongo/v8/core"
)

// Requester maps a queue message to RouteRequest.
type Requester struct{}

// Project implements core.Projector.
func (Requester) Project(_ context.Context, raw any) (core.RouteRequest, error) {
	message, ok := raw.(Message)
	if !ok {
		return core.RouteRequest{}, errors.New("mq: Message is required")
	}
	attributes := make(map[string]any, len(message.Attributes)+2)
	for key, value := range message.Attributes {
		attributes[key] = value
	}
	attributes["mq.message_id"] = message.ID
	attributes["mq.topic"] = message.Topic
	return core.RouteRequest{
		Entry:      "mq",
		Authority:  message.Topic,
		Protocol:   "mq",
		Operation:  message.Action,
		Target:     message.Topic,
		Payload:    message.Payload,
		Metadata:   message.Metadata,
		Attributes: attributes,
	}, nil
}
