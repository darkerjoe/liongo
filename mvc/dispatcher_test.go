// +----------------------------------------------------------------------
// | darkerjoe [ TheNightGaveMeBlackEyes,ButIUseThemToSearchForLight ]
// +----------------------------------------------------------------------
// | Copyright (c) 2026 darkerjoe
// +----------------------------------------------------------------------
// | Licensed ( MIT )
// +----------------------------------------------------------------------
// | Author: darkerjoe <xujoehall@gmail.com> | <gzxuchao@163.com>
// +----------------------------------------------------------------------
// | Description: MVC 派发器测试
// +----------------------------------------------------------------------

package mvc_test

import (
	"errors"
	"github.com/darkerjoe/liongo/v8/internal/entry/api"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/darkerjoe/liongo/v8/core"
	ilang "github.com/darkerjoe/liongo/v8/internal/lang"
	"github.com/darkerjoe/liongo/v8/internal/request"
	"github.com/darkerjoe/liongo/v8/internal/response"
	"github.com/darkerjoe/liongo/v8/mvc"
	"github.com/darkerjoe/liongo/v8/mvc/view"
)

type orderController struct {
	Calls *[]string
}

func (c *orderController) Before(ctx *mvc.Context) error {
	*c.Calls = append(*c.Calls, "before")
	return nil
}

func (c *orderController) After(ctx *mvc.Context) error {
	*c.Calls = append(*c.Calls, "after")
	return nil
}

func (c *orderController) List(ctx *mvc.Context) (any, error) {
	*c.Calls = append(*c.Calls, "list")
	return map[string]any{"args": ctx.Args, "query": ctx.Query("page")}, nil
}

func (c *orderController) Detail(ctx *mvc.Context) (any, error) {
	return nil, core.ErrNotFound("订单不存在", nil)
}

func (c *orderController) Fail(ctx *mvc.Context) (any, error) {
	return nil, errors.New("boom")
}

func (c *orderController) Panic(ctx *mvc.Context) (any, error) {
	panic("panic in action")
}

func (c *orderController) PingAction(ctx *mvc.Context) (any, error) {
	return map[string]any{"pong": true}, nil
}

func (c *orderController) Handled(ctx *mvc.Context) error {
	_ = ctx.JSON(http.StatusOK, map[string]any{"handled": true})
	return mvc.ErrHandled
}

// 非动作方法应被忽略
func (c *orderController) Helper(value int) int {
	return value
}

func newDispatcher(t *testing.T, calls *[]string) *mvc.Dispatcher {
	t.Helper()
	d := mvc.New(mvc.Options{View: view.NewJSON()})
	d.Controller("order", &orderController{Calls: calls})
	return d
}

func dispatch(d *mvc.Dispatcher, target string) (*httptest.ResponseRecorder, api.Response) {
	recorder := httptest.NewRecorder()
	req := request.NewApi(recorder, httptest.NewRequest("GET", target, nil))
	req.InitRawQuery()
	res := response.NewText(req, nil)
	d.Dispatch(req, res)
	return recorder, res
}

type scopedController struct {
	Arg string
}

func (c *scopedController) Show(ctx *mvc.Context) (any, error) {
	return map[string]any{"arg": c.Arg}, nil
}

func TestDispatcherLocalizedNotFound(t *testing.T) {
	texter, err := ilang.NewTexter(nil)
	if err != nil {
		t.Fatal(err)
	}
	calls := []string{}
	d := mvc.New(mvc.Options{View: view.NewJSON(), Lang: texter})
	d.Controller("order", &orderController{Calls: &calls})

	recorder, _ := dispatch(d, "/en/order/nope?ml=zh-CN")
	body := recorder.Body.String()
	if recorder.Code != http.StatusNotFound || !strings.Contains(body, `"code":40400`) || !strings.Contains(body, "资源不存在") {
		t.Fatalf("status=%d body=%s", recorder.Code, body)
	}
}

func TestDispatcherLocalizedInternal(t *testing.T) {
	texter, err := ilang.NewTexter(nil)
	if err != nil {
		t.Fatal(err)
	}
	calls := []string{}
	d := mvc.New(mvc.Options{View: view.NewJSON(), Lang: texter})
	d.Controller("order", &orderController{Calls: &calls})

	recorder, _ := dispatch(d, "/en/order/fail?ml=zh-CN")
	body := recorder.Body.String()
	if recorder.Code != http.StatusInternalServerError || !strings.Contains(body, `"code":50000`) || !strings.Contains(body, "服务器内部错误") {
		t.Fatalf("status=%d body=%s", recorder.Code, body)
	}
	if strings.Contains(body, "boom") {
		t.Fatalf("internal detail leaked: %s", body)
	}
}

func TestDispatcherDispatchFor(t *testing.T) {
	calls := []string{}
	d := mvc.New(mvc.Options{View: view.NewJSON()})
	d.Controller("order", &orderController{Calls: &calls})

	recorder := httptest.NewRecorder()
	req := request.NewApi(recorder, httptest.NewRequest("GET", "/en/anything", nil))
	req.InitRawQuery()
	res := response.NewText(req, nil)
	d.DispatchFor("order", "list", req, res)
	if recorder.Code != http.StatusOK || !strings.Contains(recorder.Body.String(), `"code":0`) {
		t.Fatalf("status=%d body=%s", recorder.Code, recorder.Body.String())
	}
}

func TestControllerFactoryRequestScoped(t *testing.T) {
	d := mvc.New(mvc.Options{View: view.NewJSON()})
	d.ControllerFactory("order", func(ctx *mvc.Context) any {
		return &scopedController{Arg: ctx.Arg(0)}
	})

	for _, pair := range [][2]string{
		{"/en/order/show/7", `"arg":"7"`},
		{"/en/order/show/8", `"arg":"8"`},
	} {
		recorder, _ := dispatch(d, pair[0])
		if recorder.Code != http.StatusOK || !strings.Contains(recorder.Body.String(), pair[1]) {
			t.Fatalf("%s status=%d body=%s", pair[0], recorder.Code, recorder.Body.String())
		}
	}
}

func TestControllerFactoryBadType(t *testing.T) {
	d := mvc.New(mvc.Options{View: view.NewJSON()})
	d.ControllerFactory("order", func(ctx *mvc.Context) any { return 42 })
	recorder, _ := dispatch(d, "/en/order/show/1")
	if recorder.Code != http.StatusInternalServerError {
		t.Fatalf("status = %d", recorder.Code)
	}
}

func TestDispatchReflectAction(t *testing.T) {
	calls := []string{}
	d := newDispatcher(t, &calls)

	recorder, _ := dispatch(d, "/en/order/list/2026?page=2")
	if recorder.Code != http.StatusOK {
		t.Fatalf("status = %d, body = %s", recorder.Code, recorder.Body.String())
	}
	body := recorder.Body.String()
	if !strings.Contains(body, `"code":0`) || !strings.Contains(body, `"2026"`) || !strings.Contains(body, `"2"`) {
		t.Fatalf("body = %s", body)
	}
	if got, want := strings.Join(calls, ","), "before,list,after"; got != want {
		t.Fatalf("calls = %s, want %s", got, want)
	}
}

func TestDispatchActionSuffix(t *testing.T) {
	calls := []string{}
	d := mvc.New(mvc.Options{View: view.NewJSON()})
	d.Controller("order", &orderController{Calls: &calls})
	// PingAction 同时支持 /ping 与 /pingAction; .json 后缀不影响动作解析
	for _, target := range []string{"/en/order/ping", "/en/order/pingAction", "/en/order/ping.json"} {
		recorder, _ := dispatch(d, target)
		if recorder.Code != http.StatusOK {
			t.Fatalf("%s status = %d", target, recorder.Code)
		}
	}
}

func TestDispatchNotFound(t *testing.T) {
	calls := []string{}
	d := newDispatcher(t, &calls)
	recorder, _ := dispatch(d, "/en/order/nope")
	if recorder.Code != http.StatusNotFound {
		t.Fatalf("status = %d", recorder.Code)
	}
}

func TestDispatchAppError(t *testing.T) {
	calls := []string{}
	d := newDispatcher(t, &calls)
	recorder, _ := dispatch(d, "/en/order/detail")
	if recorder.Code != http.StatusNotFound {
		t.Fatalf("status = %d", recorder.Code)
	}
	if !strings.Contains(recorder.Body.String(), "订单不存在") {
		t.Fatalf("body = %s", recorder.Body.String())
	}
}

func TestDispatchPanicRecovered(t *testing.T) {
	calls := []string{}
	d := newDispatcher(t, &calls)
	recorder, _ := dispatch(d, "/en/order/panic")
	if recorder.Code != http.StatusInternalServerError {
		t.Fatalf("status = %d", recorder.Code)
	}
}

func TestDispatchHandled(t *testing.T) {
	calls := []string{}
	d := newDispatcher(t, &calls)
	recorder, _ := dispatch(d, "/en/order/handled")
	if recorder.Code != http.StatusOK || !strings.Contains(recorder.Body.String(), `"handled":true`) {
		t.Fatalf("status = %d, body = %s", recorder.Code, recorder.Body.String())
	}
}

func TestControllerDuplicatePanic(t *testing.T) {
	d := mvc.New(mvc.Options{})
	d.Controller("order", &orderController{})
	defer func() {
		if recover() == nil {
			t.Fatal("重复注册应 panic")
		}
	}()
	d.Controller("order", &orderController{})
}

func TestContextBindError(t *testing.T) {
	recorder := httptest.NewRecorder()
	req := request.NewApi(recorder, httptest.NewRequest("GET", "/en/order/list", nil))
	ctx := &mvc.Context{Request: req, Response: response.NewText(req, nil)}

	err := ctx.Bind(nil)
	appErr, ok := core.AsAppError(err)
	if !ok || appErr.Code != 40000 || appErr.HTTPStatus != http.StatusBadRequest || appErr.Key != core.ErrKeyBindTarget {
		t.Fatalf("err = %+v", err)
	}

	texter, terr := ilang.NewTexter(nil)
	if terr != nil {
		t.Fatal(terr)
	}
	if got := core.ErrorMessage(texter, "zh-CN", err); got != "绑定目标无效" {
		t.Fatalf("message = %q", got)
	}

	fieldErr := core.WrapAppErrorSpec(errors.New("bad int"), core.ErrSpecBindField, "Age")
	if got := core.ErrorMessage(texter, "en", fieldErr); got != "Invalid value for Age" {
		t.Fatalf("field message = %q", got)
	}
}

func TestContextBind(t *testing.T) {
	recorder := httptest.NewRecorder()
	req := request.NewApi(recorder, httptest.NewRequest("GET", "/en/order/list?name=joe&age=18", nil))
	req.InitRawQuery()

	ctx := &mvc.Context{Request: req, Response: response.NewText(req, nil)}
	var form struct {
		Name string `json:"name"`
		Age  int    `json:"age"`
	}
	if err := ctx.Bind(&form); err != nil {
		t.Fatal(err)
	}
	if form.Name != "joe" || form.Age != 18 {
		t.Fatalf("form = %+v", form)
	}
}
