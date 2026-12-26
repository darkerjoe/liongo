// +----------------------------------------------------------------------
// | darkerjoe [ TheNightGaveMeBlackEyes,ButIUseThemToSearchForLight ]
// +----------------------------------------------------------------------
// | Copyright (c) 2026 darkerjoe
// +----------------------------------------------------------------------
// | Licensed ( MIT )
// +----------------------------------------------------------------------
// | Author: darkerjoe <xujoehall@gmail.com> | <gzxuchao@163.com>
// +----------------------------------------------------------------------
// | Description: Mountable read-only projection status and metrics HTTP API
// +----------------------------------------------------------------------
package projection

import (
	"encoding/json"
	"net/http"
)

// NewStatusHandler returns a read-only HTTP handler for mounting on an existing
// admin backend. It exposes /status, /healthz and, when supplied, /metrics.
// Maintenance operations such as rebuild/replay remain on Worker endpoints and
// should be protected by the admin backend's own authorization.
func NewStatusHandler(runner *Runner, metrics http.Handler) http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("/status", func(rw http.ResponseWriter, r *http.Request) {
		if runner == nil {
			http.Error(rw, "projection runner is nil", http.StatusServiceUnavailable)
			return
		}
		statuses, err := runner.Status(r.Context())
		if err != nil {
			http.Error(rw, err.Error(), http.StatusInternalServerError)
			return
		}
		rw.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(rw).Encode(statuses)
	})
	mux.HandleFunc("/healthz", func(rw http.ResponseWriter, r *http.Request) {
		if runner == nil {
			http.Error(rw, "projection runner is nil", http.StatusServiceUnavailable)
			return
		}
		statuses, err := runner.Status(r.Context())
		if err != nil {
			http.Error(rw, err.Error(), http.StatusInternalServerError)
			return
		}
		healthy := true
		for _, status := range statuses {
			if status.LastError != "" || status.Failures > 0 {
				healthy = false
				break
			}
		}
		code := http.StatusOK
		state := "ok"
		if !healthy {
			code = http.StatusServiceUnavailable
			state = "degraded"
		}
		rw.Header().Set("Content-Type", "application/json")
		rw.WriteHeader(code)
		_ = json.NewEncoder(rw).Encode(map[string]any{"status": state, "projectors": statuses})
	})
	if metrics != nil {
		mux.Handle("/metrics", metrics)
	}
	return mux
}
