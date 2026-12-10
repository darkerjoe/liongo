package liongo

import (
	"context"
	"errors"
	"fmt"
	"github.com/darkerjoe/liongo/apientry"
	"net/http"

	"github.com/darkerjoe/liongo/core"
)

// LegacyHandlerAction adapts an old HTTP handler to a DispatchHandler.
// The route request must carry api.request/api.response attributes.
func LegacyHandlerAction(handler apientry.Handler) core.DispatchHandler {
	return func(ctx context.Context, invocation core.Invocation) (core.Reply, error) {
		if handler == nil {
			return core.Reply{}, errors.New("liongo: legacy handler is nil")
		}
		rawRequest, ok := invocation.Attr("api.request")
		if !ok {
			return core.Reply{}, errors.New("liongo: legacy handler requires api.request")
		}
		rawWriter, ok := invocation.Attr("api.response")
		if !ok {
			return core.Reply{}, errors.New("liongo: legacy handler requires api.response")
		}
		request, ok := rawRequest.(*http.Request)
		if !ok {
			return core.Reply{}, errors.New("liongo: invalid api.request")
		}
		writer, ok := rawWriter.(http.ResponseWriter)
		if !ok {
			return core.Reply{}, errors.New("liongo: invalid api.response")
		}
		name := invocation.StringAttr("api.request_name")
		if name == "" {
			name = "api"
		}
		req, err := NewRequest(name, request, writer)
		if err != nil {
			return core.Reply{}, err
		}
		req.InitRawQuery()
		res, err := NewResponse("text", req, nil)
		if err != nil {
			return core.Reply{}, err
		}
		handler(req, res)
		return core.Reply{Attributes: map[string]any{"api.handled": true}}, nil
	}
}

// LegacyRoute converts a legacy HTTP RouteArgs into a transport-neutral RouteSpec.
// Pattern supports simple {param} and * segments; legacy regex options are not converted.
func LegacyRoute(rule apientry.RouteArgs, action string) (*core.RouteSpec, error) {
	if rule.Handler == nil {
		return nil, errors.New("liongo: legacy route handler is nil")
	}
	if action == "" {
		return nil, errors.New("liongo: legacy route action is required")
	}
	options := rule.Options
	spec := &core.RouteSpec{
		RouteName:  action,
		ActionName: action,
		Protocols:  []string{"http"},
		Operations: []string{rule.Method},
		Target:     rule.Pattern,
	}
	if options == nil {
		return spec, nil
	}
	spec.Authority = append([]string(nil), options.Domain...)
	spec.Formats = append([]string(nil), options.Ext...)
	spec.DenyFormats = append([]string(nil), options.DenyExt...)
	if options.HTTPS {
		spec.Protocols = []string{"https"}
	}
	if len(options.Header) > 0 {
		spec.Metadata = make(map[string]string, len(options.Header))
		for key, value := range options.Header {
			spec.Metadata[key] = value
		}
	}
	if len(options.Regex) > 0 {
		spec.Regex = make(map[string]string, len(options.Regex))
		for key, value := range options.Regex {
			spec.Regex[key] = value
		}
	}
	if len(options.Default) > 0 {
		spec.Defaults = make(map[string]string, len(options.Default))
		for key, value := range options.Default {
			spec.Defaults[key] = value
		}
	}
	if len(options.Append) > 0 {
		spec.Append = make(map[string]string, len(options.Append))
		for key, value := range options.Append {
			spec.Append[key] = value
		}
	}
	if options.Ajax || options.Pjax || options.JSON {
		spec.Attributes = make(map[string]string)
		if options.Ajax {
			spec.Attributes["api.ajax"] = "true"
		}
		if options.Pjax {
			spec.Attributes["api.pjax"] = "true"
		}
		if options.JSON {
			spec.Attributes["api.json"] = "true"
		}
	}
	return spec, nil
}

// RegisterLegacyRoute registers an old HTTP handler as Action + Route.
func (a *App) RegisterLegacyRoute(rule apientry.RouteArgs, action string) error {
	route, err := LegacyRoute(rule, action)
	if err != nil {
		return err
	}
	if err := a.RegisterAction(action, LegacyHandlerAction(rule.Handler)); err != nil {
		return fmt.Errorf("liongo: register legacy action: %w", err)
	}
	return a.RegisterRoute(route)
}
