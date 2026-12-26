// +----------------------------------------------------------------------
// | darkerjoe [ TheNightGaveMeBlackEyes,ButIUseThemToSearchForLight ]
// +----------------------------------------------------------------------
// | Copyright (c) 2026 darkerjoe
// +----------------------------------------------------------------------
// | Licensed ( MIT )
// +----------------------------------------------------------------------
// | Author: darkerjoe <xujoehall@gmail.com> | <gzxuchao@163.com>
// +----------------------------------------------------------------------
// | Description: Standard v1 HTTP handler for ops/admin
// +----------------------------------------------------------------------
package admin

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"
)

// HandlerOptions configures the admin HTTP handler.
type HandlerOptions struct {
	BasePath      string
	Authorizer    Authorizer
	Auditor       Auditor
	Metrics       http.Handler
	Operations    OperationStore
	ActionTimeout time.Duration
}

type handler struct {
	registry      *Registry
	authorizer    Authorizer
	auditor       Auditor
	operations    OperationStore
	actionTimeout time.Duration
	basePath      string
}

// Handler returns a mountable HTTP handler. By default routes are under
// /admin/v1; BasePath can change /admin.
func (r *Registry) Handler(opts HandlerOptions) http.Handler {
	if r == nil {
		return http.HandlerFunc(func(rw http.ResponseWriter, _ *http.Request) {
			http.Error(rw, "admin registry is nil", http.StatusServiceUnavailable)
		})
	}
	if opts.BasePath == "" {
		opts.BasePath = "/admin"
	}
	opts.BasePath = strings.TrimRight(opts.BasePath, "/")
	if opts.BasePath == "" {
		opts.BasePath = "/admin"
	}
	if opts.Operations == nil {
		opts.Operations = NewMemoryOperations()
	}
	if opts.ActionTimeout <= 0 {
		opts.ActionTimeout = 30 * time.Minute
	}
	h := &handler{
		registry: r, authorizer: opts.Authorizer, auditor: opts.Auditor,
		operations: opts.Operations, actionTimeout: opts.ActionTimeout, basePath: opts.BasePath,
	}
	mux := http.NewServeMux()
	base := h.basePath
	mux.HandleFunc("GET "+base+"/v1/capabilities", h.capabilities)
	mux.HandleFunc("GET "+base+"/v1/health", h.health)
	mux.HandleFunc("GET "+base+"/v1/status", h.status)
	mux.HandleFunc("GET "+base+"/v1/operations/{id}", h.operation)
	mux.HandleFunc("POST "+base+"/v1/components/{kind}/{name}/actions/{action}", h.action)
	if opts.Metrics != nil {
		mux.Handle("/metrics", opts.Metrics)
		mux.Handle(base+"/metrics", opts.Metrics)
	}
	return mux
}

func (h *handler) authorize(r *http.Request) (Identity, error) {
	if h.authorizer == nil {
		return Identity{}, nil
	}
	identity, err := h.authorizer.AuthorizeAdmin(r.Context(), r)
	if err != nil {
		return Identity{}, err
	}
	return identity, nil
}

func (h *handler) recordAudit(ctx context.Context, event AuditEvent) error {
	if h.auditor == nil {
		return nil
	}
	if event.APIVersion == "" {
		event.APIVersion = "v1"
	}
	return h.auditor.Record(ctx, event)
}

func (h *handler) capabilities(rw http.ResponseWriter, r *http.Request) {
	if _, err := h.authorize(r); err != nil {
		h.writeError(rw, err)
		return
	}
	type actionCapability struct {
		Name         string          `json:"name"`
		Description  string          `json:"description,omitempty"`
		ParamsSchema json.RawMessage `json:"params_schema,omitempty"`
	}
	type componentCapability struct {
		Kind        string             `json:"component"`
		Name        string             `json:"name"`
		Description string             `json:"description,omitempty"`
		HasHealth   bool               `json:"has_health"`
		HasStatus   bool               `json:"has_status"`
		Actions     []actionCapability `json:"actions,omitempty"`
	}
	components := h.registry.snapshotComponents()
	result := make([]componentCapability, 0, len(components))
	for _, component := range components {
		item := componentCapability{
			Kind: component.Kind, Name: component.Name, Description: component.Description,
			HasHealth: component.Health != nil, HasStatus: component.Status != nil,
		}
		for _, action := range h.registry.actionsFor(component.Kind, component.Name) {
			item.Actions = append(item.Actions, actionCapability{
				Name: action.Name, Description: action.Description, ParamsSchema: action.ParamsSchema,
			})
		}
		result = append(result, item)
	}
	writeJSON(rw, http.StatusOK, map[string]any{"api_version": "v1", "components": result})
}

func (h *handler) health(rw http.ResponseWriter, r *http.Request) {
	if _, err := h.authorize(r); err != nil {
		h.writeError(rw, err)
		return
	}
	components := h.registry.snapshotComponents()
	overall := HealthHealthy
	items := make([]map[string]any, 0, len(components))
	for _, component := range components {
		status := HealthUnknown
		var checks []HealthCheck
		if component.Health != nil {
			health := component.Health(r.Context())
			if health.Status != "" {
				status = health.Status
			}
			checks = health.Checks
		} else {
			checks = []HealthCheck{{Name: "component", Status: HealthUnknown, Message: "no health provider"}}
		}
		if status == HealthUnhealthy {
			overall = HealthUnhealthy
		} else if status == HealthDegraded && overall == HealthHealthy {
			overall = HealthDegraded
		}
		items = append(items, map[string]any{
			"component": component.Kind, "name": component.Name,
			"health": Health{Status: status, Checks: checks},
		})
	}
	writeJSON(rw, http.StatusOK, map[string]any{
		"api_version": "v1", "status": overall, "components": items,
	})
}

func (h *handler) status(rw http.ResponseWriter, r *http.Request) {
	if _, err := h.authorize(r); err != nil {
		h.writeError(rw, err)
		return
	}
	components := h.registry.snapshotComponents()
	items := make([]ComponentStatus, 0, len(components))
	for _, component := range components {
		status, err := h.registry.status(r.Context(), component)
		if err != nil {
			h.writeError(rw, fmt.Errorf("admin: status %s: %w", component.Kind+"/"+component.Name, err))
			return
		}
		items = append(items, status)
	}
	writeJSON(rw, http.StatusOK, map[string]any{
		"api_version": "v1", "observed_at": nowUTC(), "components": items,
	})
}

func (h *handler) operation(rw http.ResponseWriter, r *http.Request) {
	if _, err := h.authorize(r); err != nil {
		h.writeError(rw, err)
		return
	}
	operation, err := h.operations.Get(r.Context(), r.PathValue("id"))
	if err != nil {
		h.writeError(rw, err)
		return
	}
	writeJSON(rw, http.StatusOK, operation)
}

func (h *handler) action(rw http.ResponseWriter, r *http.Request) {
	identity, err := h.authorize(r)
	if err != nil {
		h.writeError(rw, err)
		return
	}
	kind, name, actionName := r.PathValue("kind"), r.PathValue("name"), r.PathValue("action")
	action, ok := h.registry.action(kind, name, actionName)
	if !ok {
		h.writeError(rw, fmt.Errorf("%w: %s/%s/%s", ErrUnknownAction, kind, name, actionName))
		return
	}
	params := map[string]any{}
	if r.Body != nil {
		defer r.Body.Close()
		r.Body = http.MaxBytesReader(rw, r.Body, 1<<20)
		decoder := json.NewDecoder(r.Body)
		if err := decoder.Decode(&params); err != nil && !errors.Is(err, io.EOF) {
			http.Error(rw, "invalid request body", http.StatusBadRequest)
			return
		}
	}
	operation, err := h.executeAction(r, action, identity, params)
	if err != nil {
		h.writeError(rw, err)
		return
	}
	rw.Header().Set("Location", h.basePath+"/v1/operations/"+operation.ID)
	writeJSON(rw, http.StatusAccepted, operation)
}

func (h *handler) writeError(rw http.ResponseWriter, err error) {
	status := http.StatusInternalServerError
	switch {
	case errors.Is(err, ErrUnauthorized):
		status = http.StatusUnauthorized
	case errors.Is(err, ErrForbidden):
		status = http.StatusForbidden
	case errors.Is(err, ErrUnknownComponent), errors.Is(err, ErrUnknownAction), errors.Is(err, ErrOperationNotFound):
		status = http.StatusNotFound
	}
	writeJSON(rw, status, map[string]any{"error": err.Error()})
}

func writeJSON(rw http.ResponseWriter, status int, value any) {
	rw.Header().Set("Content-Type", "application/json")
	rw.WriteHeader(status)
	_ = json.NewEncoder(rw).Encode(value)
}
