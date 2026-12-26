// +----------------------------------------------------------------------
// | darkerjoe [ TheNightGaveMeBlackEyes,ButIUseThemToSearchForLight ]
// +----------------------------------------------------------------------
// | Copyright (c) 2026 darkerjoe
// +----------------------------------------------------------------------
// | Licensed ( MIT )
// +----------------------------------------------------------------------
// | Author: darkerjoe <xujoehall@gmail.com> | <gzxuchao@163.com>
// +----------------------------------------------------------------------
// | Description: Async operation execution and operation stores
// +----------------------------------------------------------------------
package admin

import (
	"context"
	"fmt"
	"net/http"
	"sync"
	"time"

	"github.com/google/uuid"
)

// MemoryOperations is an in-memory OperationStore suitable for tests and
// single-process deployments. Durable stores can implement OperationStore.
type MemoryOperations struct {
	mu         sync.RWMutex
	operations map[string]Operation
}

// NewMemoryOperations creates an empty operation store.
func NewMemoryOperations() *MemoryOperations {
	return &MemoryOperations{operations: make(map[string]Operation)}
}

func (s *MemoryOperations) Put(ctx context.Context, operation Operation) error {
	if ctx != nil && ctx.Err() != nil {
		return ctx.Err()
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	s.operations[operation.ID] = operation
	return nil
}

func (s *MemoryOperations) Get(ctx context.Context, id string) (Operation, error) {
	if ctx != nil && ctx.Err() != nil {
		return Operation{}, ctx.Err()
	}
	s.mu.RLock()
	defer s.mu.RUnlock()
	operation, ok := s.operations[id]
	if !ok {
		return Operation{}, fmt.Errorf("%w: %s", ErrOperationNotFound, id)
	}
	return operation, nil
}

func nowUTC() time.Time { return time.Now().UTC() }

// executeAction starts a detached goroutine and records operation state and
// audit events. The request context is not used after the HTTP response, but
// request values are retained.
func (h *handler) executeAction(request *http.Request, action Action, identity Identity, params map[string]any) (Operation, error) {
	operationID := uuid.NewString()
	now := nowUTC()
	operation := Operation{
		ID: operationID, Component: action.ComponentKind, Name: action.ComponentName,
		Action: action.Name, RequestID: request.Header.Get("X-Request-ID"),
		State: OperationQueued, StartedAt: now, Identity: identity,
	}
	if err := h.operations.Put(request.Context(), operation); err != nil {
		return Operation{}, err
	}
	audit := AuditEvent{
		APIVersion: "v1", Component: action.ComponentKind, Name: action.ComponentName,
		Action: action.Name, Target: action.ComponentName, Identity: identity,
		Result: "accepted", Success: true, RequestID: operation.RequestID,
		OperationID: operationID, RemoteAddr: request.RemoteAddr, OccurredAt: now,
	}
	if err := h.recordAudit(request.Context(), audit); err != nil {
		operation.State = OperationAuditFailed
		operation.Error = "audit accepted: " + err.Error()
		finished := nowUTC()
		operation.FinishedAt = &finished
		_ = h.operations.Put(request.Context(), operation)
		return Operation{}, err
	}
	baseCtx := context.WithoutCancel(request.Context())
	if h.actionTimeout > 0 {
		timeoutCtx, cancel := context.WithTimeout(baseCtx, h.actionTimeout)
		baseCtx = timeoutCtx
		go h.runAction(baseCtx, cancel, operation, action, identity, params)
	} else {
		go h.runAction(baseCtx, nil, operation, action, identity, params)
	}
	return operation, nil
}

func (h *handler) runAction(ctx context.Context, cancel context.CancelFunc, operation Operation, action Action, identity Identity, params map[string]any) {
	if cancel != nil {
		defer cancel()
	}
	operation.State = OperationRunning
	_ = h.operations.Put(ctx, operation)
	request := ActionRequest{
		ComponentKind: action.ComponentKind, ComponentName: action.ComponentName,
		Action: action.Name, Identity: identity, RequestID: operation.RequestID,
		OperationID: operation.ID, Params: params,
	}
	var (
		result any
		err    error
	)
	func() {
		defer func() {
			if recovered := recover(); recovered != nil {
				err = fmt.Errorf("admin: action panic: %v", recovered)
			}
		}()
		result, err = action.Run(ctx, request)
	}()
	finished := nowUTC()
	operation.FinishedAt = &finished
	operation.Result = result
	if err != nil {
		operation.State = OperationFailed
		operation.Error = err.Error()
	} else {
		operation.State = OperationSucceeded
		operation.Error = ""
	}
	audit := AuditEvent{
		APIVersion: "v1", Component: operation.Component, Name: operation.Name,
		Action: operation.Action, Target: operation.Name, Identity: identity,
		Result: "success", Success: true, RequestID: operation.RequestID,
		OperationID: operation.ID, RemoteAddr: "", OccurredAt: finished,
	}
	if err != nil {
		audit.Result = "failure"
		audit.Success = false
		audit.Error = err.Error()
	}
	if auditErr := h.recordAudit(context.WithoutCancel(ctx), audit); auditErr != nil {
		operation.Error = joinErrors(operation.Error, "audit: "+auditErr.Error())
		if operation.State == OperationSucceeded {
			operation.State = OperationAuditFailed
		}
	}
	_ = h.operations.Put(context.WithoutCancel(ctx), operation)
}

func joinErrors(existing, added string) string {
	if existing == "" {
		return added
	}
	return existing + "; " + added
}
