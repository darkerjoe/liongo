// +----------------------------------------------------------------------
// | darkerjoe [ TheNightGaveMeBlackEyes,ButIUseThemToSearchForLight ]
// +----------------------------------------------------------------------
// | Copyright (c) 2026 darkerjoe
// +----------------------------------------------------------------------
// | Licensed ( MIT )
// +----------------------------------------------------------------------
// | Author: darkerjoe <xujoehall@gmail.com> | <gzxuchao@163.com>
// +----------------------------------------------------------------------
// | Description: Component and action registry for ops/admin
// +----------------------------------------------------------------------
package admin

import (
	"context"
	"fmt"
	"regexp"
	"sort"
	"strings"
	"sync"
)

var namePattern = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9_.:-]*$`)

func componentKey(kind, name string) string {
	return kind + "/" + name
}

func actionKey(kind, name, action string) string {
	return kind + "/" + name + "/" + action
}

// Registry stores components and explicitly registered management actions.
type Registry struct {
	mu         sync.RWMutex
	components map[string]Component
	actions    map[string]Action
}

// NewRegistry creates an empty management registry.
func NewRegistry() *Registry {
	return &Registry{components: make(map[string]Component), actions: make(map[string]Action)}
}

// RegisterComponent registers a component. Kind and Name must be stable.
func (r *Registry) RegisterComponent(component Component) error {
	if r == nil {
		return fmt.Errorf("admin: registry is nil")
	}
	if err := validateName("component kind", component.Kind); err != nil {
		return err
	}
	if err := validateName("component name", component.Name); err != nil {
		return err
	}
	key := componentKey(component.Kind, component.Name)
	r.mu.Lock()
	defer r.mu.Unlock()
	if _, exists := r.components[key]; exists {
		return fmt.Errorf("admin: duplicate component %s", key)
	}
	r.components[key] = component
	return nil
}

// RegisterAction registers an explicit write action for a component.
func (r *Registry) RegisterAction(action Action) error {
	if r == nil {
		return fmt.Errorf("admin: registry is nil")
	}
	key := componentKey(action.ComponentKind, action.ComponentName)
	r.mu.Lock()
	defer r.mu.Unlock()
	if _, exists := r.components[key]; !exists {
		return fmt.Errorf("admin: %w: %s", ErrUnknownComponent, key)
	}
	if err := validateName("action name", action.Name); err != nil {
		return err
	}
	if action.Run == nil {
		return fmt.Errorf("admin: action %s has nil handler", actionKey(action.ComponentKind, action.ComponentName, action.Name))
	}
	key = actionKey(action.ComponentKind, action.ComponentName, action.Name)
	if _, exists := r.actions[key]; exists {
		return fmt.Errorf("admin: duplicate action %s", key)
	}
	r.actions[key] = action
	return nil
}

func validateName(label, value string) error {
	if !namePattern.MatchString(strings.TrimSpace(value)) {
		return fmt.Errorf("admin: invalid %s %q", label, value)
	}
	return nil
}

func (r *Registry) component(kind, name string) (Component, bool) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	component, ok := r.components[componentKey(kind, name)]
	return component, ok
}

func (r *Registry) action(kind, name, action string) (Action, bool) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	item, ok := r.actions[actionKey(kind, name, action)]
	return item, ok
}

func (r *Registry) snapshotComponents() []Component {
	r.mu.RLock()
	defer r.mu.RUnlock()
	components := make([]Component, 0, len(r.components))
	for _, component := range r.components {
		components = append(components, component)
	}
	sort.Slice(components, func(i, j int) bool {
		return componentKey(components[i].Kind, components[i].Name) < componentKey(components[j].Kind, components[j].Name)
	})
	return components
}

func (r *Registry) actionsFor(kind, name string) []Action {
	r.mu.RLock()
	defer r.mu.RUnlock()
	prefix := componentKey(kind, name) + "/"
	actions := make([]Action, 0)
	for key, action := range r.actions {
		if strings.HasPrefix(key, prefix) {
			actions = append(actions, action)
		}
	}
	sort.Slice(actions, func(i, j int) bool { return actions[i].Name < actions[j].Name })
	return actions
}

func (r *Registry) status(ctx context.Context, component Component) (ComponentStatus, error) {
	status := ComponentStatus{
		APIVersion: "v1", Component: component.Kind, Name: component.Name,
		ObservedAt: nowUTC(),
	}
	if component.Status == nil {
		return status, nil
	}
	data, err := component.Status(ctx)
	if err != nil {
		return status, err
	}
	status.Data = data
	return status, nil
}
