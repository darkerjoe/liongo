// +----------------------------------------------------------------------
// | darkerjoe [ TheNightGaveMeBlackEyes,ButIUseThemToSearchForLight ]
// +----------------------------------------------------------------------
// | Copyright (c) 2026 darkerjoe
// +----------------------------------------------------------------------
// | Licensed ( MIT )
// +----------------------------------------------------------------------
// | Author: darkerjoe <xujoehall@gmail.com> | <gzxuchao@163.com>
// +----------------------------------------------------------------------
// | Description: 单元测试：contracts_test.go
// +----------------------------------------------------------------------

package ddd_test

import (
	"context"
	"sync"
	"testing"

	"github.com/darkerjoe/liongo/v8/ddd"
)

type testService struct {
	result any
	err    error
}

func (s testService) Execute(context.Context, ddd.Input) (any, error) {
	return s.result, s.err
}

func TestRegistry(t *testing.T) {
	registry := ddd.NewRegistry()
	if err := registry.Register("Task", "Create", func() ddd.Service {
		return testService{result: "ok"}
	}); err != nil {
		t.Fatal(err)
	}
	if err := registry.Register("task", "create", func() ddd.Service { return testService{} }); err == nil {
		t.Fatal("重复注册应报错")
	}

	service, ok := registry.Resolve("TASK", "CREATE")
	if !ok {
		t.Fatal("大小写不敏感解析失败")
	}
	result, err := service.Execute(context.Background(), ddd.Input{})
	if err != nil || result != "ok" {
		t.Fatalf("result=%v err=%v", result, err)
	}

	if _, ok := registry.Resolve("task", "missing"); ok {
		t.Fatal("未注册用例不应解析成功")
	}
	if registry.Len() != 1 {
		t.Fatalf("Len = %d", registry.Len())
	}
}

func TestRegistryValidation(t *testing.T) {
	registry := ddd.NewRegistry()
	cases := []struct {
		name    string
		context string
		usecase string
		factory ddd.ServiceFactory
	}{
		{"empty context", "", "create", func() ddd.Service { return testService{} }},
		{"bad context", "task/x", "create", func() ddd.Service { return testService{} }},
		{"empty usecase", "task", "", func() ddd.Service { return testService{} }},
		{"nil factory", "task", "create", nil},
	}
	for _, item := range cases {
		if err := registry.Register(item.context, item.usecase, item.factory); err == nil {
			t.Fatalf("%s: 应报错", item.name)
		}
	}
}

func TestRegistryConcurrent(t *testing.T) {
	registry := ddd.NewRegistry()
	var wg sync.WaitGroup
	for i := 0; i < 50; i++ {
		wg.Add(1)
		go func(index int) {
			defer wg.Done()
			_ = registry.Register("task", "use"+string(rune('a'+index%26)), func() ddd.Service {
				return testService{}
			})
		}(i)
	}
	wg.Wait()
	if registry.Len() == 0 {
		t.Fatal("并发注册失败")
	}
}
