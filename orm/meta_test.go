// +----------------------------------------------------------------------
// | darkerjoe [ TheNightGaveMeBlackEyes,ButIUseThemToSearchForLight ]
// +----------------------------------------------------------------------
// | Copyright (c) 2026 darkerjoe
// +----------------------------------------------------------------------
// | Licensed ( MIT )
// +----------------------------------------------------------------------
// | Author: darkerjoe <xujoehall@gmail.com> | <gzxuchao@163.com>
// +----------------------------------------------------------------------
// | Description: 单元测试：meta_test.go
// +----------------------------------------------------------------------

package orm

import "testing"

type validModel struct {
	Model
	Name   string `db:"name"`
	Amount int64  `db:"amount"`
}

type noPKModel struct {
	Name string `db:"name"`
}

type duplicateModel struct {
	Id   int64  `db:"id" pk:"true"`
	Name string `db:"name"`
	Copy string `db:"name"`
}

type badAutoModel struct {
	Code string `db:"code" pk:"true" auto:"true"`
}

type missingTagModel struct {
	Id   int64 `db:"id" pk:"true"`
	Name string
}

func TestNewMetaValid(t *testing.T) {
	m, err := newMeta[validModel]("demo")
	if err != nil {
		t.Fatal(err)
	}
	if m.table != "demo" || m.pk == nil || m.pk.column != "id" || !m.pk.auto {
		t.Fatalf("meta = %+v", m)
	}
	if m.created == nil || m.updated == nil {
		t.Fatal("时间戳字段未识别")
	}
	if got := len(m.fields); got != 5 {
		t.Fatalf("fields = %d, want 5", got)
	}
}

func TestNewMetaErrors(t *testing.T) {
	cases := []struct {
		name string
		run  func() error
	}{
		{"no pk", func() error { _, err := newMeta[noPKModel]("demo"); return err }},
		{"duplicate", func() error { _, err := newMeta[duplicateModel]("demo"); return err }},
		{"auto string", func() error { _, err := newMeta[badAutoModel]("demo"); return err }},
		{"missing tag", func() error { _, err := newMeta[missingTagModel]("demo"); return err }},
		{"bad table", func() error { _, err := newMeta[validModel]("demo;drop"); return err }},
	}
	for _, item := range cases {
		if err := item.run(); err == nil {
			t.Errorf("%s: expected error", item.name)
		}
	}
}
