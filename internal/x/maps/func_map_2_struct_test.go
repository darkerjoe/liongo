// +----------------------------------------------------------------------
// | darkerjoe [ TheNightGaveMeBlackEyes,ButIUseThemToSearchForLight ]
// +----------------------------------------------------------------------
// | Copyright (c) 2026 darkerjoe
// +----------------------------------------------------------------------
// | Licensed ( MIT )
// +----------------------------------------------------------------------
// | Author: darkerjoe <xujoehall@gmail.com> | <gzxuchao@163.com>
// +----------------------------------------------------------------------
// | Description: Map2Struct 单元测试
// +----------------------------------------------------------------------
package maps

import (
	"errors"
	"testing"
)

type map2StructOpts struct {
	Level       string `json:"level"`
	ContentType string `json:"content_type"`
}

func TestMap2Struct(t *testing.T) {
	tests := []struct {
		name      string
		in        any
		out       any
		wantLevel string
		wantErr   bool
	}{
		{"normal pointer", map[string]any{"level": "debug"}, &map2StructOpts{}, "debug", false},
		{"nil target", map[string]any{"level": "debug"}, nil, "", true},
		{"non-pointer", map[string]any{"level": "debug"}, map2StructOpts{}, "", true},
		{"nil pointer", map[string]any{"level": "debug"}, (*map2StructOpts)(nil), "", true},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			err := Map2Struct(tc.in, tc.out)
			if (err != nil) != tc.wantErr {
				t.Fatalf("Map2Struct() err = %v, wantErr %v", err, tc.wantErr)
			}
			if tc.wantErr {
				if !errors.Is(err, ErrInvalidTarget) {
					t.Errorf("Map2Struct() err = %v, want ErrInvalidTarget", err)
				}
				return
			}
			if got := tc.out.(*map2StructOpts).Level; got != tc.wantLevel {
				t.Errorf("Level = %q, want %q", got, tc.wantLevel)
			}
		})
	}
}
