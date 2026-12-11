// +----------------------------------------------------------------------
// | darkerjoe [ TheNightGaveMeBlackEyes,ButIUseThemToSearchForLight ]
// +----------------------------------------------------------------------
// | Copyright (c) 2026 darkerjoe
// +----------------------------------------------------------------------
// | Licensed ( MIT )
// +----------------------------------------------------------------------
// | Author: darkerjoe <xujoehall@gmail.com> | <gzxuchao@163.com>
// +----------------------------------------------------------------------
// | Description: 源代码：core/binding.go
// +----------------------------------------------------------------------

package core

import (
	"errors"
	"fmt"
	"strings"
)

// Binding maps one entry-specific address to a Route/Action.
type Binding struct {
	Protocol  string
	Operation string
	Target    string
	Action    string
}

// RouteSpec converts a Binding to a RouteSpec.
func (b Binding) RouteSpec() (*RouteSpec, error) {
	if strings.TrimSpace(b.Protocol) == "" {
		return nil, errors.New("binding: protocol is required")
	}
	if strings.TrimSpace(b.Target) == "" {
		return nil, errors.New("binding: target is required")
	}
	if strings.TrimSpace(b.Action) == "" {
		return nil, errors.New("binding: action is required")
	}
	name := "binding:" + strings.TrimSpace(b.Protocol) + ":" + strings.TrimSpace(b.Target)
	return &RouteSpec{
		RouteName:  name,
		ActionName: strings.TrimSpace(b.Action),
		Protocols:  []string{strings.TrimSpace(b.Protocol)},
		Operations: operationList(b.Operation),
		Target:     strings.TrimSpace(b.Target),
	}, nil
}

func operationList(operation string) []string {
	operation = strings.TrimSpace(operation)
	if operation == "" {
		return nil
	}
	return []string{operation}
}

// String implements fmt.Stringer for diagnostics.
func (b Binding) String() string {
	return fmt.Sprintf("%s %s -> %s", b.Protocol, b.Target, b.Action)
}
