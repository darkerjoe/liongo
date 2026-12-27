// +----------------------------------------------------------------------
// | darkerjoe [ TheNightGaveMeBlackEyes,ButIUseThemToSearchForLight ]
// +----------------------------------------------------------------------
// | Copyright (c) 2026 darkerjoe
// +----------------------------------------------------------------------
// | Licensed ( MIT )
// +----------------------------------------------------------------------
// | Author: darkerjoe <xujoehall@gmail.com> | <gzxuchao@163.com>
// +----------------------------------------------------------------------
// | Description: Repository numeric helpers and aggregate port tests
// +----------------------------------------------------------------------
package repository

import (
	"context"
	"testing"

	"github.com/darkerjoe/liongo/ddd/domain/model"
)

type helperEntity struct {
	model.EntityBase
}

func TestRepositoryNumericHelpers(t *testing.T) {
	zeroCases := []any{
		nil, "", "x", int(0), int8(0), int16(0), int32(0), int64(0),
		uint(0), uint8(0), uint16(0), uint32(0), uint64(0),
		float32(0), float64(0), true, []int{1},
	}
	for _, value := range zeroCases {
		want := false
		switch typed := value.(type) {
		case nil:
			want = true
		case string:
			want = typed == ""
		case int:
			want = typed == 0
		case int8:
			want = typed == 0
		case int16:
			want = typed == 0
		case int32:
			want = typed == 0
		case int64:
			want = typed == 0
		case uint:
			want = typed == 0
		case uint8:
			want = typed == 0
		case uint16:
			want = typed == 0
		case uint32:
			want = typed == 0
		case uint64:
			want = typed == 0
		case float32:
			want = typed == 0
		case float64:
			want = typed == 0
		}
		if got := isZeroValue(value); got != want {
			t.Fatalf("isZeroValue(%#v)=%v, want %v", value, got, want)
		}
	}

	valueCases := []struct {
		value any
		want  int64
		ok    bool
	}{
		{nil, 0, false},
		{true, 0, false},
		{int(1), 1, true},
		{int8(2), 2, true},
		{int16(3), 3, true},
		{int32(4), 4, true},
		{int64(5), 5, true},
		{uint(6), 6, true},
		{uint8(7), 7, true},
		{uint16(8), 8, true},
		{uint32(9), 9, true},
		{uint64(10), 10, true},
		{float32(11), 11, true},
		{float64(12), 12, true},
		{"13", 13, true},
		{"not-a-number", 0, false},
	}
	for _, tc := range valueCases {
		got, ok := int64Value(tc.value)
		if got != tc.want || ok != tc.ok {
			t.Fatalf("int64Value(%#v)=(%d,%v), want (%d,%v)", tc.value, got, ok, tc.want, tc.ok)
		}
	}
}

func TestSaveAggregatePort(t *testing.T) {
	repo := NewRepositoryFactory(nil, "tasks")
	if err := repo.SaveAggregate(context.Background(), nil); err == nil {
		t.Fatal("SaveAggregate with nil entity should fail")
	}
	if got := repo.pid(); got != "id" {
		t.Fatalf("default pid=%q", got)
	}
	repo.Pid = "uid"
	if got := repo.pid(); got != "uid" {
		t.Fatalf("explicit pid=%q", got)
	}
}

func TestRestoreEntityVersion(t *testing.T) {
	restoreEntityVersion(nil)
	entity := &helperEntity{}
	restoreEntityVersion(entity)
	entity.EntityAttr = map[string]any{"version": "not-a-number"}
	restoreEntityVersion(entity)
	if entity.GetVersion() != 0 {
		t.Fatalf("invalid version changed entity: %d", entity.GetVersion())
	}
	entity.EntityAttr = map[string]any{"version": int64(5)}
	restoreEntityVersion(entity)
	if entity.GetVersion() != 5 {
		t.Fatalf("restored version=%d, want 5", entity.GetVersion())
	}
}
