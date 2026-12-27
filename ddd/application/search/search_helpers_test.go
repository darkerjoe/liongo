// +----------------------------------------------------------------------
// | darkerjoe [ TheNightGaveMeBlackEyes,ButIUseThemToSearchForLight ]
// +----------------------------------------------------------------------
// | Copyright (c) 2026 darkerjoe
// +----------------------------------------------------------------------
// | Licensed ( MIT )
// +----------------------------------------------------------------------
// | Author: darkerjoe <xujoehall@gmail.com> | <gzxuchao@163.com>
// +----------------------------------------------------------------------
// | Description: Search schema defaults and value conversion tests
// +----------------------------------------------------------------------
package search

import (
	"encoding/json"
	"testing"
)

func TestSearchDefaultOps(t *testing.T) {
	for _, fieldType := range []FieldType{String, Int, Float, Time, FieldType(99)} {
		_ = defaultOps(fieldType)
	}
	spec := FieldSpec{Column: "title", Type: String}
	if !opAllowed(spec, "like") || opAllowed(spec, "unsupported") {
		t.Fatal("default string ops mismatch")
	}
}

func TestSearchTextConversions(t *testing.T) {
	if _, err := toText(nil); err == nil {
		t.Fatal("nil text should fail")
	}
	if _, err := toText(""); err == nil {
		t.Fatal("empty text should fail")
	}
	cases := []struct {
		value any
		want  string
	}{
		{value: "text", want: "text"},
		{value: []byte("bytes"), want: "bytes"},
		{value: 42, want: "42"},
	}
	for _, tc := range cases {
		got, err := toText(tc.value)
		if err != nil || got != tc.want {
			t.Fatalf("toText(%#v)=(%q,%v), want %q", tc.value, got, err, tc.want)
		}
	}
}

func TestSearchNumericConversions(t *testing.T) {
	intCases := []struct {
		value any
		want  int64
		ok    bool
	}{
		{int(1), 1, true}, {int8(2), 2, true}, {int16(3), 3, true}, {int32(4), 4, true}, {int64(5), 5, true},
		{uint(6), 6, true}, {uint8(7), 7, true}, {uint16(8), 8, true}, {uint32(9), 9, true}, {uint64(10), 10, true},
		{float64(11), 11, true}, {float64(11.5), 0, false}, {float32(12), 12, true}, {float32(12.5), 0, false},
		{json.Number("13"), 13, true}, {" 14 ", 14, true}, {"bad", 0, false}, {true, 0, false}, {nil, 0, false},
	}
	for _, tc := range intCases {
		got, err := toInt64(tc.value)
		if (err == nil) != tc.ok || (tc.ok && got != tc.want) {
			t.Fatalf("toInt64(%#v)=(%d,%v), want (%d, ok=%v)", tc.value, got, err, tc.want, tc.ok)
		}
	}
	floatCases := []struct {
		value any
		want  float64
		ok    bool
	}{
		{float64(1.5), 1.5, true}, {float32(2.5), 2.5, true}, {int(3), 3, true}, {int64(4), 4, true},
		{json.Number("5.5"), 5.5, true}, {" 6.5 ", 6.5, true}, {"bad", 0, false},
		{int8(7), 7, true}, {true, 0, false},
	}
	for _, tc := range floatCases {
		got, err := toFloat64(tc.value)
		if (err == nil) != tc.ok || (tc.ok && got != tc.want) {
			t.Fatalf("toFloat64(%#v)=(%v,%v), want (%v, ok=%v)", tc.value, got, err, tc.want, tc.ok)
		}
	}
}

func TestSearchNormalizeSchemaAndRawValues(t *testing.T) {
	if _, err := normalizeSchema(nil); err == nil {
		t.Fatal("empty schema should fail")
	}
	for name, schema := range map[string]Schema{
		"empty name":      {" ": {Column: "x"}},
		"empty column":    {"title": {Column: ""}},
		"invalid type":    {"title": {Column: "x", Type: FieldType(99)}},
		"invalid op spec": {"title": {Column: "x", Ops: []string{"bad"}}},
	} {
		if _, err := normalizeSchema(schema); err == nil {
			t.Fatalf("%s schema should fail", name)
		}
	}
	values, err := rawValues(Filter{Value: []any{1, 2}}, "in")
	if err != nil || len(values) != 2 {
		t.Fatalf("raw []any values=%v err=%v", values, err)
	}
	values, err = rawValues(Filter{Value: []string{"a", "b"}}, "in")
	if err != nil || len(values) != 2 {
		t.Fatalf("raw []string values=%v err=%v", values, err)
	}
	values, err = rawValues(Filter{Value: "x"}, "eq")
	if err != nil || len(values) != 1 {
		t.Fatalf("raw single value=%v err=%v", values, err)
	}
	if _, err := buildInt(FieldSpec{Column: "amount", Type: Int}, Filter{Field: "amount", Op: "in", Values: []any{1, 2}}, "in"); err != nil {
		t.Fatalf("int in build error=%v", err)
	}
	if _, err := buildInt(FieldSpec{Column: "amount", Type: Int}, Filter{Field: "amount", Op: "between", From: 1, To: 2}, "between"); err != nil {
		t.Fatalf("int between build error=%v", err)
	}
	if _, err := intValues(Filter{Field: "amount", Value: "bad"}, "eq"); err == nil {
		t.Fatal("bad int value should fail")
	}
}

func TestSearchConversionErrorEdges(t *testing.T) {
	if _, err := buildString(FieldSpec{Column: "title", Type: String}, Filter{Field: "title", Value: ""}, "eq"); err == nil {
		t.Fatal("empty string filter should fail")
	}
	if _, err := buildTime(FieldSpec{Column: "created_at", Type: Time}, Filter{Field: "created_at", Value: "not-time"}, "gte"); err == nil {
		t.Fatal("invalid time filter should fail")
	}
	if _, err := timeValues(Filter{Field: "created_at", Value: "not-time"}, "gte"); err == nil {
		t.Fatal("invalid time values should fail")
	}
	if _, err := toTime("2026-12-03T10:11:12"); err != nil {
		t.Fatalf("local datetime time parse error=%v", err)
	}
	if _, err := toTime(nil); err == nil {
		t.Fatal("nil time should fail")
	}
}

func TestSearchBuildConversionEdges(t *testing.T) {
	if _, err := buildString(FieldSpec{Column: "title", Type: String}, Filter{Field: "title", From: "a", To: "b"}, "between"); err != nil {
		t.Fatalf("string between error=%v", err)
	}
	if _, err := buildString(FieldSpec{Column: "title", Type: String}, Filter{Field: "title"}, "between"); err == nil {
		t.Fatal("string between without values should fail")
	}
	if _, err := buildFloat(FieldSpec{Column: "score", Type: Float}, Filter{Field: "score", From: 1, To: 2}, "between"); err != nil {
		t.Fatalf("float between error=%v", err)
	}
	if _, err := buildFloat(FieldSpec{Column: "score", Type: Float}, Filter{Field: "score", From: "bad", To: 2}, "between"); err == nil {
		t.Fatal("bad float between should fail")
	}
	if _, err := buildFloat(FieldSpec{Column: "score", Type: Float}, Filter{Field: "score", Value: "bad"}, "eq"); err == nil {
		t.Fatal("bad float value should fail")
	}
}
