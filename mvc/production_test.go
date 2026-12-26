// +----------------------------------------------------------------------
// | darkerjoe [ TheNightGaveMeBlackEyes,ButIUseThemToSearchForLight ]
// +----------------------------------------------------------------------
// | Copyright (c) 2026 darkerjoe
// +----------------------------------------------------------------------
// | Licensed ( MIT )
// +----------------------------------------------------------------------
// | Author: darkerjoe <xujoehall@gmail.com> | <gzxuchao@163.com>
// +----------------------------------------------------------------------
// | Description: MVC production capability tests
// +----------------------------------------------------------------------
package mvc_test

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"testing/fstest"
	"time"

	"github.com/darkerjoe/liongo/core"
	"github.com/darkerjoe/liongo/internal/request"
	"github.com/darkerjoe/liongo/internal/response"
	"github.com/darkerjoe/liongo/mvc"
	"github.com/darkerjoe/liongo/mvc/view"
)

type productionController struct{}

func (productionController) Show(ctx *mvc.Context) (any, error) {
	id, _ := ctx.Request.Param("id")
	return map[string]any{"id": id, "arg": ctx.Arg(0)}, nil
}

func (productionController) Submit(ctx *mvc.Context) (any, error) {
	return map[string]any{"ok": true}, nil
}

func TestDeclarativeRouteAndParams(t *testing.T) {
	d := mvc.New(mvc.Options{})
	d.Controller("prod", &productionController{})
	d.Route(mvc.Route{Name: "prod.show", Methods: []string{"GET"}, Path: "/orders/{id}", Controller: "prod", Action: "show"})
	recorder := httptest.NewRecorder()
	d.ServeHTTP(recorder, httptest.NewRequest(http.MethodGet, "/orders/42", nil))
	if recorder.Code != http.StatusOK {
		t.Fatalf("status=%d body=%s", recorder.Code, recorder.Body.String())
	}
	if !strings.Contains(recorder.Body.String(), `"id":"42"`) || !strings.Contains(recorder.Body.String(), `"arg":"42"`) {
		t.Fatalf("body=%s", recorder.Body.String())
	}
}

func TestRouteMethodAndContentType(t *testing.T) {
	d := mvc.New(mvc.Options{})
	d.Controller("prod", &productionController{})
	d.Route(mvc.Route{Name: "prod.submit", Methods: []string{"POST"}, Path: "/orders/{id}", Controller: "prod", Action: "submit", ContentTypes: []string{"application/json"}})

	recorder := httptest.NewRecorder()
	d.ServeHTTP(recorder, httptest.NewRequest(http.MethodGet, "/orders/1", nil))
	if recorder.Code != http.StatusMethodNotAllowed || recorder.Header().Get("Allow") == "" {
		t.Fatalf("method status=%d allow=%q", recorder.Code, recorder.Header().Get("Allow"))
	}
	recorder = httptest.NewRecorder()
	request := httptest.NewRequest(http.MethodPost, "/orders/1", nil)
	request.Header.Set("Content-Type", "text/plain")
	d.ServeHTTP(recorder, request)
	if recorder.Code != http.StatusUnsupportedMediaType {
		t.Fatalf("content type status=%d body=%s", recorder.Code, recorder.Body.String())
	}
}

func TestActionSpecMethodAndContentType(t *testing.T) {
	d := mvc.New(mvc.Options{})
	d.Controller("prod", &productionController{})
	d.Action("prod", "submit", mvc.ActionSpec{Methods: []string{"POST"}, ContentTypes: []string{"application/json"}})
	recorder := httptest.NewRecorder()
	req := request.NewApi(recorder, httptest.NewRequest(http.MethodGet, "/en/prod/submit", nil))
	req.InitRawQuery()
	res := response.NewText(req, nil)
	d.DispatchFor("prod", "submit", req, res)
	if recorder.Code != http.StatusMethodNotAllowed {
		t.Fatalf("method status=%d body=%s", recorder.Code, recorder.Body.String())
	}
	recorder = httptest.NewRecorder()
	req = request.NewApi(recorder, httptest.NewRequest(http.MethodPost, "/en/prod/submit", nil))
	req.InitRawQuery()
	res = response.NewText(req, nil)
	d.DispatchFor("prod", "submit", req, res)
	if recorder.Code != http.StatusUnsupportedMediaType {
		t.Fatalf("content type status=%d body=%s", recorder.Code, recorder.Body.String())
	}
}

type middlewareController struct {
	order *[]string
}

func (c *middlewareController) Before(ctx *mvc.Context) error {
	*c.order = append(*c.order, "before")
	return nil
}

func (c *middlewareController) Run(ctx *mvc.Context) (any, error) {
	*c.order = append(*c.order, "run")
	return map[string]any{"ok": true}, nil
}

func (c *middlewareController) After(ctx *mvc.Context) error {
	*c.order = append(*c.order, "after")
	return nil
}

func TestActionMiddlewareAndGuards(t *testing.T) {
	order := []string{}
	d := mvc.New(mvc.Options{Middleware: []mvc.ActionMiddleware{func(next mvc.ActionFunc) mvc.ActionFunc {
		return func(ctx *mvc.Context) (any, error) {
			order = append(order, "global-in")
			result, err := next(ctx)
			order = append(order, "global-out")
			return result, err
		}
	}}})
	d.Controller("mw", &middlewareController{order: &order})
	d.Action("mw", "run", mvc.ActionSpec{Middleware: []mvc.ActionMiddleware{func(next mvc.ActionFunc) mvc.ActionFunc {
		return func(ctx *mvc.Context) (any, error) {
			order = append(order, "action-in")
			result, err := next(ctx)
			order = append(order, "action-out")
			return result, err
		}
	}}})
	recorder := httptest.NewRecorder()
	d.ServeHTTP(recorder, httptest.NewRequest(http.MethodGet, "/en/mw/run", nil))
	if recorder.Code != http.StatusOK {
		t.Fatalf("status=%d body=%s", recorder.Code, recorder.Body.String())
	}
	got := strings.Join(order, ",")
	want := "global-in,action-in,before,run,after,action-out,global-out"
	if got != want {
		t.Fatalf("order=%s want=%s", got, want)
	}

	denied := mvc.New(mvc.Options{})
	denied.Controller("mw", &middlewareController{order: &order})
	denied.Action("mw", "run", mvc.ActionSpec{Guards: []mvc.Guard{func(*mvc.Context) error {
		return core.NewAppErrorSpec(core.ErrSpecForbidden)
	}}})
	recorder = httptest.NewRecorder()
	denied.ServeHTTP(recorder, httptest.NewRequest(http.MethodGet, "/en/mw/run", nil))
	if recorder.Code != http.StatusForbidden {
		t.Fatalf("guard status=%d body=%s", recorder.Code, recorder.Body.String())
	}
}

func TestSecurityExtensionPoints(t *testing.T) {
	var calls []string
	d := mvc.New(mvc.Options{Security: &mvc.Security{
		Authenticate: func(ctx *mvc.Context) error { calls = append(calls, "auth"); ctx.Set("principal", "u1"); return nil },
		CSRF:         func(ctx *mvc.Context) error { calls = append(calls, "csrf"); return nil },
		Authorize: func(ctx *mvc.Context) error {
			calls = append(calls, "authz")
			if value, _ := ctx.Get("principal"); value != "u1" {
				return core.NewAppErrorSpec(core.ErrSpecUnauthorized)
			}
			return nil
		},
	}})
	d.Controller("prod", &productionController{})
	d.Route(mvc.Route{Name: "prod.submit", Methods: []string{"POST"}, Path: "/orders/{id}", Controller: "prod", Action: "submit"})
	recorder := httptest.NewRecorder()
	d.ServeHTTP(recorder, httptest.NewRequest(http.MethodPost, "/orders/1", nil))
	if recorder.Code != http.StatusOK {
		t.Fatalf("status=%d body=%s", recorder.Code, recorder.Body.String())
	}
	if got := strings.Join(calls, ","); got != "auth,csrf,authz" {
		t.Fatalf("calls=%s", got)
	}
}

type bindPayload struct {
	Name    string    `json:"name"`
	Age     int       `json:"age"`
	Tags    []string  `json:"tags"`
	Created time.Time `json:"created"`
	Nested  struct {
		ID int `json:"id"`
	} `json:"nested"`
}

func bindContext(t *testing.T, req *http.Request) *mvc.Context {
	t.Helper()
	recorder := httptest.NewRecorder()
	apiReq := request.NewApi(recorder, req)
	apiReq.InitRawQuery()
	return &mvc.Context{Request: apiReq, Response: response.NewText(apiReq, nil)}
}

func TestBindJSONNestedSliceTime(t *testing.T) {
	body := `{"name":"joe","age":18,"tags":["a","b"],"created":"2026-12-27T04:00:00Z","nested":{"id":7}}`
	req := httptest.NewRequest(http.MethodPost, "/en/bind/submit", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	ctx := bindContext(t, req)
	var payload bindPayload
	if err := ctx.Bind(&payload); err != nil {
		t.Fatal(err)
	}
	if payload.Name != "joe" || payload.Age != 18 || len(payload.Tags) != 2 || payload.Nested.ID != 7 || payload.Created.IsZero() {
		t.Fatalf("payload=%+v", payload)
	}
}

func TestBindFormAndValidation(t *testing.T) {
	req := httptest.NewRequest(http.MethodGet, "/en/bind/submit?name=joe&age=18&tags=a&created=2026-12-27T04:00:00Z", nil)
	ctx := bindContext(t, req)
	var payload bindPayload
	if err := ctx.Bind(&payload); err != nil {
		t.Fatal(err)
	}
	if payload.Name != "joe" || payload.Age != 18 || len(payload.Tags) != 1 || payload.Created.IsZero() {
		t.Fatalf("payload=%+v", payload)
	}

	d := mvc.New(mvc.Options{Validate: fakeValidate{}})
	d.Controller("bind", &bindController{})
	recorder := httptest.NewRecorder()
	d.ServeHTTP(recorder, httptest.NewRequest(http.MethodGet, "/en/bind/submit?name=joe", nil))
	if recorder.Code != http.StatusUnprocessableEntity || !strings.Contains(recorder.Body.String(), `"name"`) {
		t.Fatalf("status=%d body=%s", recorder.Code, recorder.Body.String())
	}
}

type bindController struct{}

func (bindController) Submit(ctx *mvc.Context) (any, error) {
	var payload bindPayload
	if err := ctx.BindAndValidate(&payload); err != nil {
		return nil, err
	}
	return payload, nil
}

type fakeValidate struct{}

func (fakeValidate) Struct(any) core.FieldErrors                        { return core.FieldErrors{"name": {"required"}} }
func (fakeValidate) Var(any, string) core.FieldErrors                   { return nil }
func (v fakeValidate) RegisterRule(string, core.RuleFunc) core.Validate { return v }
func (fakeValidate) SetMessages(map[string]string) core.Validate        { return fakeValidate{} }

type templateController struct{}

func (templateController) Index(ctx *mvc.Context) (any, error) {
	return map[string]any{"Name": "joe"}, nil
}

func TestHTMLDefaultTemplateDirectoryAndValidation(t *testing.T) {
	fsys := fstest.MapFS{
		"views/pages/home/index.html": &fstest.MapFile{Data: []byte(`<h1>{{.Name}}</h1>`)},
	}
	html, err := view.NewHTML(view.HTMLOptions{FS: fsys, Root: "views", DefaultDir: "pages"})
	if err != nil {
		t.Fatal(err)
	}
	d := mvc.New(mvc.Options{View: html})
	d.Controller("home", &templateController{})
	if err := d.Validate(); err != nil {
		t.Fatal(err)
	}
	recorder := httptest.NewRecorder()
	d.ServeHTTP(recorder, httptest.NewRequest(http.MethodGet, "/en/home/index", nil))
	if recorder.Code != http.StatusOK || !strings.Contains(recorder.Body.String(), "<h1>joe</h1>") {
		t.Fatalf("status=%d body=%s", recorder.Code, recorder.Body.String())
	}

	// Empty template name uses DefaultTemplate and then DefaultDir.
	defaultHTML, err := view.NewHTML(view.HTMLOptions{
		FS: fsys, Root: "views", DefaultDir: "pages", DefaultTemplate: "home/index",
	})
	if err != nil {
		t.Fatal(err)
	}
	recorder = httptest.NewRecorder()
	apiReq := request.NewApi(recorder, httptest.NewRequest(http.MethodGet, "/", nil))
	apiReq.InitRawQuery()
	apiRes := response.NewText(apiReq, nil)
	if err := defaultHTML.Render(apiReq, apiRes, "", map[string]any{"Name": "default"}); err != nil {
		t.Fatal(err)
	}
	if recorder.Code != http.StatusOK || !strings.Contains(recorder.Body.String(), "<h1>default</h1>") {
		t.Fatalf("default template status=%d body=%s", recorder.Code, recorder.Body.String())
	}

	invalid, err := view.NewHTML(view.HTMLOptions{FS: fstest.MapFS{
		"views/bad.html": &fstest.MapFile{Data: []byte(`{{if}}`)},
	}, Root: "views"})
	if err != nil {
		t.Fatal(err)
	}
	if err := invalid.Validate(); err == nil {
		t.Fatal("invalid template must fail validation")
	}
}

type recordingMetrics struct {
	mu       sync.Mutex
	counters map[string]int64
	gauges   map[string]float64
}

func (m *recordingMetrics) Counter(name string, delta int64, _ map[string]string) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.counters == nil {
		m.counters = make(map[string]int64)
	}
	m.counters[name] += delta
}
func (m *recordingMetrics) Histogram(string, float64, map[string]string) {}
func (m *recordingMetrics) Gauge(name string, value float64, _ map[string]string) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.gauges == nil {
		m.gauges = make(map[string]float64)
	}
	m.gauges[name] = value
}

type recordingTracer struct {
	mu    sync.Mutex
	names []string
}

func (t *recordingTracer) Start(ctx context.Context, name string) (context.Context, func(error)) {
	t.mu.Lock()
	t.names = append(t.names, name)
	t.mu.Unlock()
	return ctx, func(error) {}
}

func TestActionObservability(t *testing.T) {
	metrics := &recordingMetrics{}
	tracer := &recordingTracer{}
	d := mvc.New(mvc.Options{Metrics: metrics, Tracer: tracer})
	d.Controller("prod", &productionController{})
	recorder := httptest.NewRecorder()
	d.ServeHTTP(recorder, httptest.NewRequest(http.MethodGet, "/en/prod/show/7", nil))
	if recorder.Code != http.StatusOK {
		t.Fatalf("status=%d body=%s", recorder.Code, recorder.Body.String())
	}
	metrics.mu.Lock()
	defer metrics.mu.Unlock()
	if metrics.counters["liongo_mvc_actions_total"] != 1 {
		t.Fatalf("metrics=%+v", metrics.counters)
	}
	tracer.mu.Lock()
	defer tracer.mu.Unlock()
	if len(tracer.names) != 1 || tracer.names[0] != "mvc:prod/show" {
		t.Fatalf("traces=%v", tracer.names)
	}
}

func TestConcurrentDispatch(t *testing.T) {
	d := mvc.New(mvc.Options{})
	d.Controller("prod", &productionController{})
	var wg sync.WaitGroup
	errCh := make(chan error, 32)
	for i := 0; i < 32; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			recorder := httptest.NewRecorder()
			d.ServeHTTP(recorder, httptest.NewRequest(http.MethodGet, "/en/prod/show/1", nil))
			if recorder.Code != http.StatusOK {
				errCh <- &statusError{code: recorder.Code}
			}
		}()
	}
	wg.Wait()
	close(errCh)
	for err := range errCh {
		t.Fatal(err)
	}
}

type statusError struct{ code int }

func (e *statusError) Error() string { return "unexpected status" }

func TestDispatchLoad(t *testing.T) {
	d := mvc.New(mvc.Options{})
	d.Controller("prod", &productionController{})
	var wg sync.WaitGroup
	errCh := make(chan error, 8)
	for worker := 0; worker < 8; worker++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for i := 0; i < 100; i++ {
				recorder := httptest.NewRecorder()
				d.ServeHTTP(recorder, httptest.NewRequest(http.MethodGet, "/en/prod/show/1", nil))
				if recorder.Code != http.StatusOK {
					errCh <- &statusError{code: recorder.Code}
					return
				}
			}
		}()
	}
	wg.Wait()
	close(errCh)
	for err := range errCh {
		t.Fatal(err)
	}
}
