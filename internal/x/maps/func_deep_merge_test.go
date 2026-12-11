// +----------------------------------------------------------------------
// | darkerjoe [ TheNightGaveMeBlackEyes,ButIUseThemToSearchForLight ]
// +----------------------------------------------------------------------
// | Copyright (c) 2026 darkerjoe
// +----------------------------------------------------------------------
// | Licensed ( MIT )
// +----------------------------------------------------------------------
// | Author: darkerjoe <xujoehall@gmail.com> | <gzxuchao@163.com>
// +----------------------------------------------------------------------
// | Description: 单元测试：func_deep_merge_test.go
// +----------------------------------------------------------------------

package maps

import (
	"reflect"
	"testing"
)

func TestDeepMerge(t *testing.T) {
	tests := []struct {
		name     string
		base     map[string]any
		override map[string]any
		want     map[string]any
	}{
		{"both nil", nil, nil, nil},
		{"base only", map[string]any{"a": 1}, nil, map[string]any{"a": 1}},
		{"override only", nil, map[string]any{"a": 1}, map[string]any{"a": 1}},
		{"scalar override", map[string]any{"a": 1}, map[string]any{"a": 2}, map[string]any{"a": 2}},
		{
			"zero values override",
			map[string]any{"enabled": true, "n": 5, "s": "x"},
			map[string]any{"enabled": false, "n": 0, "s": ""},
			map[string]any{"enabled": false, "n": 0, "s": ""},
		},
		{
			"nested merge",
			map[string]any{"db": map[string]any{"host": "a", "port": 1}},
			map[string]any{"db": map[string]any{"port": 2}},
			map[string]any{"db": map[string]any{"host": "a", "port": 2}},
		},
		{
			"type change",
			map[string]any{"db": map[string]any{"host": "a"}},
			map[string]any{"db": "off"},
			map[string]any{"db": "off"},
		},
		{
			"slice replace",
			map[string]any{"to": []string{"a"}},
			map[string]any{"to": []string{"b", "c"}},
			map[string]any{"to": []string{"b", "c"}},
		},
		{
			"nil override keeps base",
			map[string]any{"a": 1},
			map[string]any{"a": nil},
			map[string]any{"a": 1},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := DeepMerge(tt.base, tt.override)
			if err != nil {
				t.Fatalf("DeepMerge() error = %v", err)
			}
			if !reflect.DeepEqual(got, tt.want) {
				t.Fatalf("DeepMerge() = %#v, want %#v", got, tt.want)
			}
		})
	}
}

func TestDeepMergeNoAlias(t *testing.T) {
	base := map[string]any{
		"db":    map[string]any{"host": "a"},
		"to":    []string{"a"},
		"items": []any{map[string]any{"id": 1}},
	}
	got, err := DeepMerge(base, nil)
	if err != nil {
		t.Fatal(err)
	}

	got["db"].(map[string]any)["host"] = "b"
	got["to"].([]string)[0] = "b"
	got["items"].([]any)[0].(map[string]any)["id"] = 2

	if base["db"].(map[string]any)["host"] != "a" {
		t.Fatal("base nested map was mutated")
	}
	if base["to"].([]string)[0] != "a" {
		t.Fatal("base slice was mutated")
	}
	if base["items"].([]any)[0].(map[string]any)["id"] != 1 {
		t.Fatal("base nested slice element was mutated")
	}
}
