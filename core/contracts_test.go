// +----------------------------------------------------------------------
// | darkerjoe [ TheNightGaveMeBlackEyes,ButIUseThemToSearchForLight ]
// +----------------------------------------------------------------------
// | Copyright (c) 2026 darkerjoe
// +----------------------------------------------------------------------
// | Licensed ( MIT )
// +----------------------------------------------------------------------
// | Author: darkerjoe <xujoehall@gmail.com> | <gzxuchao@163.com>
// +----------------------------------------------------------------------
// | Description: Core contracts, registries and route matching tests
// +----------------------------------------------------------------------
package core

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"testing"
	"time"
)

func coreTestName(prefix string) string {
	return fmt.Sprintf("%s-%d", prefix, time.Now().UnixNano())
}

func mustPanicCore(t *testing.T, fn func()) {
	t.Helper()
	defer func() {
		if recover() == nil {
			t.Fatal("expected panic")
		}
	}()
	fn()
}

func TestAuthzContextHelpers(t *testing.T) {
	ctx := context.Background()
	if _, ok := PrincipalFrom(ctx); ok {
		t.Fatal("background context should not contain a principal")
	}
	if _, ok := TenantFrom(ctx); ok {
		t.Fatal("background context should not contain a tenant")
	}
	if _, ok := DecisionFrom(ctx); ok {
		t.Fatal("background context should not contain a decision")
	}
	principal := Principal{SubjectID: "user-1"}
	ctx = WithPrincipal(ctx, principal)
	if got, ok := PrincipalFrom(ctx); !ok || got.SubjectID != principal.SubjectID {
		t.Fatalf("principal=%+v ok=%v", got, ok)
	}
	ctx = WithTenant(ctx, "tenant-1")
	if got, ok := TenantFrom(ctx); !ok || got != "tenant-1" {
		t.Fatalf("tenant=%q ok=%v", got, ok)
	}
	decision := Decision{Allow: true}
	ctx = WithDecision(ctx, decision)
	if got, ok := DecisionFrom(ctx); !ok || !got.Allow {
		t.Fatalf("decision=%+v ok=%v", got, ok)
	}
}

func TestBindingRouteSpecAndString(t *testing.T) {
	for _, binding := range []Binding{{Target: "/a", Action: "a"}, {Protocol: "http", Action: "a"}, {Protocol: "http", Target: "/a"}} {
		if _, err := binding.RouteSpec(); err == nil {
			t.Fatalf("incomplete binding %+v should fail", binding)
		}
	}
	binding := Binding{Protocol: " http ", Operation: " GET ", Target: " /items ", Action: " items.read "}
	spec, err := binding.RouteSpec()
	if err != nil {
		t.Fatal(err)
	}
	if spec.RouteName != "binding:http:/items" || spec.ActionName != "items.read" || len(spec.Protocols) != 1 || spec.Protocols[0] != "http" || len(spec.Operations) != 1 || spec.Operations[0] != "GET" || spec.Target != "/items" {
		t.Fatalf("spec=%+v", spec)
	}
	emptyOperation, err := Binding{Protocol: "http", Target: "/a", Action: "a"}.RouteSpec()
	if err != nil || emptyOperation.Operations != nil {
		t.Fatalf("empty operation spec=%+v err=%v", emptyOperation, err)
	}
	if got := binding.String(); !strings.Contains(got, "http") || !strings.Contains(got, "/items") {
		t.Fatalf("binding string=%q", got)
	}
	if operationList("  ") != nil {
		t.Fatal("blank operation should produce nil")
	}
}

func TestRouteSpecValueHelpers(t *testing.T) {
	var nilSpec *RouteSpec
	if nilSpec.ProtocolNames() != nil || nilSpec.OperationNames() != nil || nilSpec.BindingKey() != "" {
		t.Fatal("nil spec helpers should return zero values")
	}
	spec := &RouteSpec{
		RouteName: "items.read", ActionName: "items.read", Protocols: []string{"http"},
		Operations: []string{"GET"}, RouteGuards: []Guard{}, RoutePriority: 3, Target: "/items/{id}",
		Metadata: map[string]string{"X-Test": "yes"}, Attributes: map[string]string{"flag": "true"},
		Defaults: map[string]string{"id": "0"}, Append: map[string]string{"extra": "1"},
	}
	if spec.Name() != "items.read" || spec.Action() != "items.read" || spec.Priority() != 3 || len(spec.Protocols) != 1 || len(spec.Operations) != 1 {
		t.Fatalf("spec methods mismatch")
	}
	if spec.Guards() == nil {
		t.Fatal("guards should be preserved")
	}
	if key := spec.BindingKey(); !strings.Contains(key, "X-Test=yes") || !strings.Contains(key, "flag=true") {
		t.Fatalf("binding key=%q", key)
	}
	if metadataKey(nil) != "" {
		t.Fatal("empty metadata should produce empty key")
	}

	request := RouteRequest{
		Protocol: "http", Operation: "GET", Target: "/items/42",
		Metadata: map[string][]string{"X-Test": {"yes"}}, Attributes: map[string]any{"flag": true},
	}
	match, ok, err := spec.Match(context.Background(), request)
	if err != nil || !ok {
		t.Fatalf("match ok=%v err=%v", ok, err)
	}
	if match.Params["id"] != "42" || match.Params["extra"] != "1" {
		t.Fatalf("params=%v", match.Params)
	}
	request.Operation = "POST"
	if ok, err := spec.MatchIgnoringOperation(context.Background(), request); err != nil || !ok {
		t.Fatalf("ignore operation ok=%v err=%v", ok, err)
	}
	request.Metadata = nil
	if _, ok, _ := spec.Match(context.Background(), request); ok {
		t.Fatal("missing metadata should not match")
	}
	request.Metadata = map[string][]string{"X-Test": {"yes"}}
	request.Attributes = map[string]any{"flag": false}
	if _, ok, _ := spec.Match(context.Background(), request); ok {
		t.Fatal("mismatched attributes should not match")
	}
	request.Attributes = map[string]any{"flag": true}
	request.Format = "json"
	deny := *spec
	deny.DenyFormats = []string{"json"}
	if _, ok, _ := deny.Match(context.Background(), request); ok {
		t.Fatal("denied format should not match")
	}
	request.Format = ""
	request.Target = "/other"
	if _, ok, _ := spec.Match(context.Background(), request); ok {
		t.Fatal("mismatched target should not match")
	}
	request.Target = "/items/42"
	request.Operation = "GET"
	invalid := *spec
	invalid.Regex = map[string]string{"id": "["}
	if _, _, err := invalid.Match(context.Background(), request); err == nil {
		t.Fatal("invalid regex should fail")
	}

	if !matchValue(nil, "x") || !matchValue([]string{"*"}, "x") || matchValue([]string{"a"}, "x") {
		t.Fatal("matchValue behavior mismatch")
	}
	if !containsValue([]string{"a", "b"}, "a") || containsValue([]string{"b"}, "a") {
		t.Fatal("containsValue behavior mismatch")
	}
	emptyRoute := &RouteSpec{}
	if _, _, err := emptyRoute.Match(context.Background(), RouteRequest{}); err == nil {
		t.Fatal("route without name/action should fail")
	}
}

func TestCoreRegistries(t *testing.T) {
	suffix := fmt.Sprintf("%d", time.Now().UnixNano())
	authorizerName := "e06-authorizer-" + suffix
	RegisterAuthorizer(authorizerName, func(map[string]any) (Authorizer, error) { return nil, nil })
	if authorizer, err := NewAuthorizer(authorizerName, nil); err != nil || authorizer != nil {
		t.Fatalf("authorizer=%v err=%v", authorizer, err)
	}
	if _, err := NewAuthorizer("e06-missing-authorizer", nil); err == nil {
		t.Fatal("missing authorizer should fail")
	}
	mustPanicCore(t, func() {
		RegisterAuthorizer(authorizerName, func(map[string]any) (Authorizer, error) { return nil, nil })
	})

	cacheName := "e06-cache-" + suffix
	RegisterCache(cacheName, func(map[string]any) (Cache, error) { return nil, nil })
	if cache, err := NewCache(cacheName, nil); err != nil || cache != nil {
		t.Fatalf("cache=%v err=%v", cache, err)
	}
	if _, err := NewCache("e06-missing-cache", nil); err == nil {
		t.Fatal("missing cache should fail")
	}

	cookieName := "e06-cookie-" + suffix
	RegisterCookie(cookieName, func(map[string]any) (Cookie, error) { return nil, nil })
	if cookie, err := NewCookie(cookieName, nil); err != nil || cookie != nil {
		t.Fatalf("cookie=%v err=%v", cookie, err)
	}
	if _, err := NewCookie("e06-missing-cookie", nil); err == nil {
		t.Fatal("missing cookie should fail")
	}

	dbName := "e06-db-" + suffix
	RegisterDb(dbName, func(map[string]any) (Db, error) { return nil, nil })
	if db, err := NewDb(dbName, nil); err != nil || db != nil {
		t.Fatalf("db=%v err=%v", db, err)
	}
	if _, err := NewDb("e06-missing-db", nil); err == nil {
		t.Fatal("missing db should fail")
	}

	langName := "e06-lang-" + suffix
	RegisterLang(langName, func(map[string]any) (Lang, error) { return nil, nil })
	if lang, err := NewLang(langName, nil); err != nil || lang != nil {
		t.Fatalf("lang=%v err=%v", lang, err)
	}
	if _, err := NewLang("e06-missing-lang", nil); err == nil {
		t.Fatal("missing lang should fail")
	}

	loggerName := "e06-logger-" + suffix
	RegisterLogger(loggerName, func(context.Context, map[string]any) (Logger, error) { return nil, nil })
	if logger, err := NewLogger(loggerName, context.Background(), nil); err != nil || logger != nil {
		t.Fatalf("logger=%v err=%v", logger, err)
	}
	if _, err := NewLogger("e06-missing-logger", context.Background(), nil); err == nil {
		t.Fatal("missing logger should fail")
	}

	notifierName := "e06-notifier-" + suffix
	RegisterNotifier(notifierName, func(map[string]any) (Notifier, error) { return nil, nil })
	if notifier, err := NewNotifier(notifierName, nil); err != nil || notifier != nil {
		t.Fatalf("notifier=%v err=%v", notifier, err)
	}
	if _, err := NewNotifier("e06-missing-notifier", nil); err == nil {
		t.Fatal("missing notifier should fail")
	}

	validateName := "e06-validate-" + suffix
	RegisterValidate(validateName, func(map[string]any) (Validate, error) { return nil, nil })
	if validator, err := NewValidate(validateName, nil); err != nil || validator != nil {
		t.Fatalf("validate=%v err=%v", validator, err)
	}
	if _, err := NewValidate("e06-missing-validate", nil); err == nil {
		t.Fatal("missing validate should fail")
	}
}

func TestCoreErrorAndValueHelpers(t *testing.T) {
	plain := NewAppError(1, 400, "bad")
	if plain.Error() != "[1] bad" {
		t.Fatalf("app error=%q", plain.Error())
	}
	wrapped := WrapAppError(errors.New("cause"), 2, 500, "failed")
	if !strings.Contains(wrapped.Error(), "cause") || !errors.Is(wrapped, wrapped.Cause) {
		t.Fatalf("wrapped error=%q", wrapped.Error())
	}
	keyed := &AppError{Code: 3, Key: "error.key"}
	if keyed.Error() != "[3] error.key" {
		t.Fatalf("keyed error=%q", keyed.Error())
	}
	spec := NewAppErrorSpec(ErrSpecBadRequest)
	if spec.Code != ErrSpecBadRequest.Code || spec.HTTPStatus != ErrSpecBadRequest.HTTPStatus {
		t.Fatalf("spec error=%+v", spec)
	}
	specCause := errors.New("cause")
	if wrappedSpec := WrapAppErrorSpec(specCause, ErrSpecInternal); !errors.Is(wrappedSpec, specCause) {
		t.Fatalf("wrapped spec=%v", wrappedSpec)
	}
	page := NewPageData([]string{"a"}, 5, 2, 2)
	if page.Meta == nil || page.Meta.Pages != 3 || page.Meta.Total != 5 {
		t.Fatalf("page=%+v", page)
	}

	invocation := Invocation{Attributes: map[string]any{"text": "42", "int": 7, "int64": int64(8)}}
	if value, ok := invocation.Attr("text"); !ok || value != "42" {
		t.Fatalf("attr=%v ok=%v", value, ok)
	}
	if invocation.IntAttr("text") != 42 || invocation.IntAttr("int") != 7 || invocation.IntAttr("int64") != 8 || invocation.IntAttr("missing") != 0 {
		t.Fatalf("invocation IntAttr mismatch")
	}
	reply := Reply{Attributes: map[string]any{"int64": int64(9)}}
	if reply.IntAttr("int64") != 9 || reply.IntAttr("missing") != 0 {
		t.Fatalf("reply IntAttr mismatch")
	}
	if value, ok := reply.Attr("int64"); !ok || value != int64(9) {
		t.Fatalf("reply attr=%v ok=%v", value, ok)
	}

	config := &Config{}
	config.Set(map[string]any{"feature": map[string]any{"enabled": true}})
	if !config.Has("feature.enabled") || config.Has("missing") {
		t.Fatal("config Has mismatch")
	}

	metrics := NoopMetrics{}
	metrics.Counter("c", 1, nil)
	metrics.Histogram("h", 1, nil)
	metrics.Gauge("g", 1, nil)
	tracer := NoopTracer{}
	ctx, end := tracer.Start(context.Background(), "span")
	if ctx == nil || end == nil {
		t.Fatal("noop tracer returned nil")
	}
	end(nil)

	methodErr := &MethodNotAllowedError{Allowed: []string{"GET"}}
	if methodErr.Error() != ErrMethodNotAllowed.Error() || !errors.Is(methodErr, ErrMethodNotAllowed) {
		t.Fatalf("method error=%v", methodErr)
	}
}
