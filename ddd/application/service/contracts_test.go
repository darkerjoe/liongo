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

package service_test

import (
	"context"
	"sync"
	"testing"

	"github.com/darkerjoe/liongo/ddd/application/service"
)

type testService struct {
	result any
	err    error
}

func (s testService) Execute(context.Context, service.Input) (any, error) {
	return s.result, s.err
}

func TestRegistry(t *testing.T) {
	registry := service.NewRegistry()
	if err := registry.Register("Task", "Create", func() service.Service {
		return testService{result: "ok"}
	}); err != nil {
		t.Fatal(err)
	}
	if err := registry.Register("task", "create", func() service.Service { return testService{} }); err == nil {
		t.Fatal("重复注册应报错")
	}

	svc, ok := registry.Resolve("TASK", "CREATE")
	if !ok {
		t.Fatal("大小写不敏感解析失败")
	}
	result, err := svc.Execute(context.Background(), service.Input{})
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
	registry := service.NewRegistry()
	cases := []struct {
		name    string
		context string
		usecase string
		factory service.ServiceFactory
	}{
		{"empty context", "", "create", func() service.Service { return testService{} }},
		{"bad context", "task/x", "create", func() service.Service { return testService{} }},
		{"empty usecase", "task", "", func() service.Service { return testService{} }},
		{"nil factory", "task", "create", nil},
	}
	for _, item := range cases {
		if err := registry.Register(item.context, item.usecase, item.factory); err == nil {
			t.Fatalf("%s: 应报错", item.name)
		}
	}
}

func TestRegistryConcurrent(t *testing.T) {
	registry := service.NewRegistry()
	var wg sync.WaitGroup
	for i := 0; i < 50; i++ {
		wg.Add(1)
		go func(index int) {
			defer wg.Done()
			_ = registry.Register("task", "use"+string(rune('a'+index%26)), func() service.Service {
				return testService{}
			})
		}(i)
	}
	wg.Wait()
	if registry.Len() == 0 {
		t.Fatal("并发注册失败")
	}
}
