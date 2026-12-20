// +----------------------------------------------------------------------
// | darkerjoe [ TheNightGaveMeBlackEyes,ButIUseThemToSearchForLight ]
// +----------------------------------------------------------------------
// | Copyright (c) 2026 darkerjoe
// +----------------------------------------------------------------------
// | Licensed ( MIT )
// +----------------------------------------------------------------------
// | Author: darkerjoe <xujoehall@gmail.com> | <gzxuchao@163.com>
// +----------------------------------------------------------------------
// | Description: 源代码：binding.go
// +----------------------------------------------------------------------

package liongo

import (
	"errors"
	"fmt"

	"github.com/darkerjoe/liongo/v8/core"
)

// RegisterBinding registers one entry binding as a Route.
func (a *App) RegisterBinding(binding core.Binding) error {
	if a == nil || a.routes == nil {
		return errors.New("liongo: route registry is nil")
	}
	route, err := binding.RouteSpec()
	if err != nil {
		return err
	}
	if err := a.routes.Register(route); err != nil {
		return fmt.Errorf("liongo: register binding %s: %w", binding, err)
	}
	return nil
}

// RegisterBindings registers multiple entry bindings.
func (a *App) RegisterBindings(bindings []core.Binding) error {
	for _, binding := range bindings {
		if err := a.RegisterBinding(binding); err != nil {
			return err
		}
	}
	return nil
}
