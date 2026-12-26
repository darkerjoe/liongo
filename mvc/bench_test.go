// +----------------------------------------------------------------------
// | darkerjoe [ TheNightGaveMeBlackEyes,ButIUseThemToSearchForLight ]
// +----------------------------------------------------------------------
// | Copyright (c) 2026 darkerjoe
// +----------------------------------------------------------------------
// | Licensed ( MIT )
// +----------------------------------------------------------------------
// | Author: darkerjoe <xujoehall@gmail.com> | <gzxuchao@163.com>
// +----------------------------------------------------------------------
// | Description: MVC dispatch benchmarks
// +----------------------------------------------------------------------
package mvc_test

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"testing/fstest"

	"github.com/darkerjoe/liongo/mvc"
	"github.com/darkerjoe/liongo/mvc/view"
)

func benchmarkDispatcher(tb testing.TB, viewImpl view.View) *mvc.Dispatcher {
	tb.Helper()
	d := mvc.New(mvc.Options{View: viewImpl})
	d.Controller("prod", &productionController{})
	return d
}

func BenchmarkMVCDispatchJSON(b *testing.B) {
	d := benchmarkDispatcher(b, nil)
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		recorder := httptest.NewRecorder()
		d.ServeHTTP(recorder, httptest.NewRequest(http.MethodGet, "/en/prod/show/1", nil))
	}
}

func BenchmarkMVCDispatchJSONParallel(b *testing.B) {
	d := benchmarkDispatcher(b, nil)
	b.ReportAllocs()
	b.ResetTimer()
	b.RunParallel(func(pb *testing.PB) {
		for pb.Next() {
			recorder := httptest.NewRecorder()
			d.ServeHTTP(recorder, httptest.NewRequest(http.MethodGet, "/en/prod/show/1", nil))
		}
	})
}

func BenchmarkMVCDispatchHTML(b *testing.B) {
	html, err := view.NewHTML(view.HTMLOptions{
		FS: fstest.MapFS{
			"views/pages/home/index.html": &fstest.MapFile{Data: []byte(`<h1>{{.Name}}</h1>`)},
		},
		Root: "views", DefaultDir: "pages",
	})
	if err != nil {
		b.Fatal(err)
	}
	d := mvc.New(mvc.Options{View: html})
	d.Controller("home", &templateController{})
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		recorder := httptest.NewRecorder()
		d.ServeHTTP(recorder, httptest.NewRequest(http.MethodGet, "/en/home/index", nil))
	}
}
