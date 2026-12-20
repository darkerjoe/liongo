// +----------------------------------------------------------------------
// | darkerjoe [ TheNightGaveMeBlackEyes,ButIUseThemToSearchForLight ]
// +----------------------------------------------------------------------
// | Copyright (c) 2026 darkerjoe
// +----------------------------------------------------------------------
// | Licensed ( MIT )
// +----------------------------------------------------------------------
// | Author: darkerjoe <xujoehall@gmail.com> | <gzxuchao@163.com>
// +----------------------------------------------------------------------
// | Description: 单元测试：route_bench_test.go
// +----------------------------------------------------------------------

package bench

import (
	"context"
	"fmt"
	"testing"

	"github.com/darkerjoe/liongo/v8/core"
	"github.com/darkerjoe/liongo/v8/internal/route"
)

func BenchmarkRouteMatch100(b *testing.B) {
	registry := route.New()
	for i := 0; i < 100; i++ {
		if err := registry.Register(&core.RouteSpec{
			RouteName:  fmt.Sprintf("route-%d", i),
			ActionName: fmt.Sprintf("action-%d", i),
			Protocols:  []string{"http"},
			Operations: []string{"GET"},
			Target:     fmt.Sprintf("/route/%d/{id}", i),
		}); err != nil {
			b.Fatal(err)
		}
	}
	request := core.RouteRequest{
		Entry: "api", Protocol: "http", Operation: "GET", Target: "/route/99/42",
	}
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		if _, ok, err := registry.Match(context.Background(), request); err != nil || !ok {
			b.Fatalf("ok=%v err=%v", ok, err)
		}
	}
}
