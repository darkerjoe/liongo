// +----------------------------------------------------------------------
// | darkerjoe [ TheNightGaveMeBlackEyes,ButIUseThemToSearchForLight ]
// +----------------------------------------------------------------------
// | Copyright (c) 2026 darkerjoe
// +----------------------------------------------------------------------
// | Licensed ( MIT )
// +----------------------------------------------------------------------
// | Author: darkerjoe <xujoehall@gmail.com> | <gzxuchao@163.com>
// +----------------------------------------------------------------------
// | Description: Validator helper, measurement and nested edge tests
// +----------------------------------------------------------------------
package validate

import (
	"reflect"
	"testing"
	"time"
)

type validateNamed struct {
	Label    string `label:"display"`
	JSON     string `json:"bee,omitempty"`
	Ignored  string `json:"-"`
	Fallback string
}

type validateNested struct {
	Child  *childForm
	When   time.Time
	Value  any
	Arrays [2]int
	Maps   map[string]int
}

func TestValidatorMoreStructEdges(t *testing.T) {
	v, err := NewWithLang(nil, map[string]any{"locale": "en"})
	if err != nil || v == nil {
		t.Fatalf("NewWithLang=%v err=%v", v, err)
	}
	validator := v.(*Validator)
	if errs := validator.StructFor("en", nil); len(errs) != 0 {
		t.Fatalf("nil target errors=%v", errs)
	}
	if errs := validator.StructFor("en", 123); len(errs["_"]) == 0 {
		t.Fatalf("non-struct errors=%v", errs)
	}
	var nilPointer *childForm
	if errs := v.Struct(nilPointer); len(errs) != 0 {
		t.Fatalf("nil pointer errors=%v", errs)
	}
	// Nil nested pointers, time.Time and interface values exercise walkNested.
	errs := v.Struct(&validateNested{When: time.Now(), Value: childForm{Email: "bad"}})
	if len(errs) == 0 {
		t.Fatal("nested interface value should be validated")
	}
	if errs := v.Struct(&validateNested{When: time.Now()}); len(errs) != 0 {
		t.Fatalf("nil nested values should be skipped: %v", errs)
	}
}

func TestFieldNameAndMeasureHelpers(t *testing.T) {
	typ := reflect.TypeOf(validateNamed{})
	cases := []struct {
		index int
		want  string
	}{
		{0, "display"},
		{1, "bee"},
		{2, "Ignored"},
		{3, "Fallback"},
	}
	for _, tc := range cases {
		if got := fieldName(typ.Field(tc.index)); got != tc.want {
			t.Fatalf("fieldName(%d)=%q, want %q", tc.index, got, tc.want)
		}
	}
	pointer := 7
	casesMeasure := []struct {
		value any
		want  float64
	}{
		{value: "abc", want: 3},
		{value: []int{1, 2}, want: 2},
		{value: map[string]int{"a": 1}, want: 1},
		{value: [2]int{1, 2}, want: 2},
		{value: int(2), want: 2},
		{value: uint(2), want: 2},
		{value: int8(3), want: 3},
		{value: int16(4), want: 4},
		{value: int32(5), want: 5},
		{value: int64(6), want: 6},
		{value: uint8(7), want: 7},
		{value: uint16(8), want: 8},
		{value: uint32(9), want: 9},
		{value: uint64(10), want: 10},
		{value: float32(11), want: 11},
		{value: float64(12), want: 12},
		{value: &pointer, want: 7},
		{value: (*int)(nil), want: 0},
		{value: "13", want: 2},
		{value: true, want: 0},
	}
	for _, tc := range casesMeasure {
		if got := measure(tc.value); got != tc.want {
			t.Fatalf("measure(%#v)=%v, want %v", tc.value, got, tc.want)
		}
	}
	zeroPointer := 0
	if !isZero(nil) || !isZero((*int)(nil)) || !isZero(&zeroPointer) || !isZero(false) || !isZero(0) || !isZero("") {
		t.Fatal("isZero should detect empty values")
	}
	if isZero(pointer) || isZero(true) || isZero("x") {
		t.Fatal("isZero should accept non-empty values")
	}
}
