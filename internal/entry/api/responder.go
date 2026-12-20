// +----------------------------------------------------------------------
// | darkerjoe [ TheNightGaveMeBlackEyes,ButIUseThemToSearchForLight ]
// +----------------------------------------------------------------------
// | Copyright (c) 2026 darkerjoe
// +----------------------------------------------------------------------
// | Licensed ( MIT )
// +----------------------------------------------------------------------
// | Author: darkerjoe <xujoehall@gmail.com> | <gzxuchao@163.com>
// +----------------------------------------------------------------------
// | Description: 源代码：internal/entry/api/responder.go
// +----------------------------------------------------------------------

package api

import (
	"context"
	"encoding/json"
	"net/http"
	"strconv"

	"github.com/darkerjoe/liongo/v8/core"
)

// Responder maps a transport-neutral Reply to an HTTP response.
type Responder struct{}

// Respond writes reply to w.
func (Responder) Respond(_ context.Context, w http.ResponseWriter, reply core.Reply) error {
	if w == nil {
		return http.ErrAbortHandler
	}
	status := replyStatus(reply)
	for key, values := range reply.Metadata {
		for _, value := range values {
			w.Header().Add(key, value)
		}
	}
	if w.Header().Get("Content-Type") == "" {
		w.Header().Set("Content-Type", "application/json; charset=utf-8")
	}
	if reply.Error != nil && reply.Data == nil {
		w.WriteHeader(status)
		_, err := w.Write([]byte(reply.Error.Error()))
		return err
	}
	if reply.Data == nil {
		w.WriteHeader(status)
		return nil
	}
	w.WriteHeader(status)
	return json.NewEncoder(w).Encode(reply.Data)
}

func replyStatus(reply core.Reply) int {
	if value, ok := reply.Attr("api.status"); ok {
		switch typed := value.(type) {
		case int:
			if typed > 0 {
				return typed
			}
		case int64:
			if typed > 0 {
				return int(typed)
			}
		case string:
			if parsed, err := strconv.Atoi(typed); err == nil && parsed > 0 {
				return parsed
			}
		}
	}
	if reply.Error != nil {
		return http.StatusInternalServerError
	}
	if reply.Code != "" {
		if parsed, err := strconv.Atoi(reply.Code); err == nil && parsed > 0 {
			return parsed
		}
	}
	return http.StatusOK
}
