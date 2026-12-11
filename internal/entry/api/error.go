package api

import (
	"errors"
	"net/http"
	"strings"

	"github.com/darkerjoe/liongo/core"
)

// WriteError maps a Route/Action error to a safe HTTP response.
func WriteError(w http.ResponseWriter, err error) {
	status := http.StatusInternalServerError
	message := "internal server error"
	switch {
	case errors.Is(err, core.ErrRouteNotFound):
		status, message = http.StatusNotFound, "not found"
	case errors.Is(err, core.ErrMethodNotAllowed):
		status, message = http.StatusMethodNotAllowed, "method not allowed"
		var methodErr *core.MethodNotAllowedError
		if errors.As(err, &methodErr) && len(methodErr.Allowed) > 0 {
			w.Header().Set("Allow", strings.Join(methodErr.Allowed, ", "))
		}
	default:
		var appErr *core.AppError
		if errors.As(err, &appErr) {
			status = appErr.HTTPStatus
			if appErr.Message != "" {
				message = appErr.Message
			}
		}
	}
	http.Error(w, message, status)
}
