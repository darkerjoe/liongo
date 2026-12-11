// +----------------------------------------------------------------------
// | darkerjoe [ TheNightGaveMeBlackEyes,ButIUseThemToSearchForLight ]
// +----------------------------------------------------------------------
// | Copyright (c) 2026 darkerjoe
// +----------------------------------------------------------------------
// | Licensed ( MIT )
// +----------------------------------------------------------------------
// | Author: darkerjoe <xujoehall@gmail.com> | <gzxuchao@163.com>
// +----------------------------------------------------------------------
// | Description: 模板内置函数(参考 ThinkPHP 模板修饰符)
// +----------------------------------------------------------------------

package view

import (
	"crypto/md5"
	"crypto/sha1"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"html"
	"html/template"
	"net/url"
	"reflect"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"
)

// BuiltinFuncMap 返回内置模板函数表
// 自定义函数通过 HTMLOptions.FuncMap 传入, 同名时覆盖内置函数
func BuiltinFuncMap() template.FuncMap {
	funcs := make(template.FuncMap)
	// 字符串
	funcs["default"] = defaultValue
	funcs["raw"] = rawHTML
	funcs["htmlspecialchars"] = html.EscapeString
	funcs["escape"] = html.EscapeString
	funcs["nl2br"] = nl2br
	funcs["substr"] = substr
	funcs["upper"] = strings.ToUpper
	funcs["lower"] = strings.ToLower
	funcs["ucfirst"] = ucfirst
	funcs["trim"] = strings.TrimSpace
	funcs["ltrim"] = strings.TrimLeft
	funcs["rtrim"] = strings.TrimRight
	funcs["replace"] = strings.ReplaceAll
	funcs["repeat"] = strings.Repeat
	funcs["contains"] = contains
	funcs["hasprefix"] = hasPrefix
	funcs["hassuffix"] = hasSuffix
	funcs["split"] = strings.Split
	funcs["join"] = join
	funcs["strlen"] = runeLen

	// 数字
	funcs["add"] = add
	funcs["sub"] = sub
	funcs["mul"] = mul
	funcs["div"] = divide
	funcs["mod"] = modulo
	funcs["round"] = roundValue
	funcs["floor"] = floorValue
	funcs["ceil"] = ceilValue
	funcs["max"] = maxInt
	funcs["min"] = minInt
	funcs["number_format"] = numberFormat

	// 日期
	funcs["date"] = formatDate
	funcs["now"] = nowTime
	funcs["timestamp"] = unixNow

	// 编码
	funcs["json"] = toJSON
	funcs["json_encode"] = toJSON
	funcs["urlencode"] = url.QueryEscape
	funcs["base64"] = base64Encode
	funcs["base64_encode"] = base64Encode
	funcs["md5"] = md5Hex
	funcs["sha1"] = sha1Hex
	funcs["sprintf"] = fmt.Sprintf

	// 逻辑
	funcs["empty"] = isEmpty
	funcs["notempty"] = notEmpty
	funcs["isset"] = isset
	funcs["in"] = in
	funcs["between"] = between
	funcs["ternary"] = ternary
	return funcs
}

// defaultValue 为空时返回默认值
func defaultValue(value, fallback any) any {
	if isEmpty(value) {
		return fallback
	}
	return value
}

// rawHTML 标记为可信 HTML, 跳过转义
func rawHTML(value any) template.HTML {
	return template.HTML(fmt.Sprint(value))
}

// nl2br 将换行转为 <br/>
func nl2br(value any) template.HTML {
	escaped := html.EscapeString(fmt.Sprint(value))
	return template.HTML(strings.ReplaceAll(escaped, "\n", "<br/>"))
}

// substr 按字符截取
func substr(value any, start, length int) string {
	runes := []rune(fmt.Sprint(value))
	if start < 0 {
		start = len(runes) + start
	}
	if start < 0 {
		start = 0
	}
	if start >= len(runes) {
		return ""
	}
	end := start + length
	if length < 0 || end > len(runes) {
		end = len(runes)
	}
	return string(runes[start:end])
}

func ucfirst(s string) string {
	if s == "" {
		return s
	}
	runes := []rune(s)
	return strings.ToUpper(string(runes[0])) + string(runes[1:])
}

// contains 字符串或切片是否包含
func contains(haystack, needle any) bool {
	rv := reflect.ValueOf(haystack)
	switch rv.Kind() {
	case reflect.String:
		return strings.Contains(rv.String(), fmt.Sprint(needle))
	case reflect.Slice, reflect.Array:
		for i := 0; i < rv.Len(); i++ {
			if fmt.Sprint(rv.Index(i).Interface()) == fmt.Sprint(needle) {
				return true
			}
		}
	}
	return false
}

func hasPrefix(s, prefix string) bool {
	return strings.HasPrefix(s, prefix)
}

func hasSuffix(s, suffix string) bool {
	return strings.HasSuffix(s, suffix)
}

// join 连接切片
func join(values any, sep string) string {
	rv := reflect.ValueOf(values)
	if rv.Kind() != reflect.Slice && rv.Kind() != reflect.Array {
		return fmt.Sprint(values)
	}
	parts := make([]string, 0, rv.Len())
	for i := 0; i < rv.Len(); i++ {
		parts = append(parts, fmt.Sprint(rv.Index(i).Interface()))
	}
	return strings.Join(parts, sep)
}

func runeLen(s string) int {
	return utf8.RuneCountInString(s)
}

// formatDate 支持 time.Time / Unix 秒 / 字符串
func formatDate(layout string, value any) string {
	var t time.Time
	switch v := value.(type) {
	case time.Time:
		t = v
	case *time.Time:
		if v != nil {
			t = *v
		}
	case int64:
		t = time.Unix(v, 0)
	case int:
		t = time.Unix(int64(v), 0)
	case string:
		parsed, err := time.ParseInLocation("2006-01-02 15:04:05", v, time.Local)
		if err != nil {
			parsed, err = time.Parse(time.RFC3339, v)
		}
		if err != nil {
			parsed, err = time.ParseInLocation("2006-01-02", v, time.Local)
		}
		if err != nil {
			return v
		}
		t = parsed
	default:
		return fmt.Sprint(value)
	}
	return t.Format(layout)
}

func nowTime() time.Time {
	return time.Now()
}

func unixNow() int64 {
	return time.Now().Unix()
}

func numberFormat(value any, decimals int) string {
	return strconv.FormatFloat(toFloat64(value), 'f', decimals, 64)
}

func toJSON(value any) string {
	data, err := json.Marshal(value)
	if err != nil {
		return ""
	}
	return string(data)
}

func base64Encode(s string) string {
	return base64.StdEncoding.EncodeToString([]byte(s))
}

func md5Hex(s string) string {
	return fmt.Sprintf("%x", md5.Sum([]byte(s)))
}

func sha1Hex(s string) string {
	return fmt.Sprintf("%x", sha1.Sum([]byte(s)))
}

func isEmpty(value any) bool {
	if value == nil {
		return true
	}
	rv := reflect.ValueOf(value)
	switch rv.Kind() {
	case reflect.String, reflect.Slice, reflect.Map, reflect.Array:
		return rv.Len() == 0
	case reflect.Bool:
		return !rv.Bool()
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
		return rv.Int() == 0
	case reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64:
		return rv.Uint() == 0
	case reflect.Float32, reflect.Float64:
		return rv.Float() == 0
	case reflect.Ptr, reflect.Interface:
		return rv.IsNil()
	}
	return false
}

func notEmpty(value any) bool {
	return !isEmpty(value)
}

// isset 判断 map 是否存在 key, 或指针是否非空
func isset(value any, key any) bool {
	if value == nil {
		return false
	}
	rv := reflect.ValueOf(value)
	switch rv.Kind() {
	case reflect.Map:
		keyValue := reflect.ValueOf(key)
		if !keyValue.Type().AssignableTo(rv.Type().Key()) {
			return false
		}
		return rv.MapIndex(keyValue).IsValid()
	case reflect.Ptr, reflect.Interface:
		return !rv.IsNil()
	}
	return false
}

// in 判断值是否在集合中
func in(needle, haystack any) bool {
	return contains(haystack, needle)
}

// between 判断值是否在闭区间内
func between(value, min, max any) bool {
	v, lo, hi := toFloat64(value), toFloat64(min), toFloat64(max)
	return v >= lo && v <= hi
}

func ternary(condition bool, whenTrue, whenFalse any) any {
	if condition {
		return whenTrue
	}
	return whenFalse
}

func add(a, b any) int64 {
	return toInt64(a) + toInt64(b)
}

func sub(a, b any) int64 {
	return toInt64(a) - toInt64(b)
}

func mul(a, b any) int64 {
	return toInt64(a) * toInt64(b)
}

func divide(a, b any) int64 {
	divisor := toInt64(b)
	if divisor == 0 {
		return 0
	}
	return toInt64(a) / divisor
}

func modulo(a, b any) int64 {
	divisor := toInt64(b)
	if divisor == 0 {
		return 0
	}
	return toInt64(a) % divisor
}

func roundValue(value any, precision int) float64 {
	factor := float64(1)
	for i := 0; i < precision; i++ {
		factor *= 10
	}
	return float64(int64(toFloat64(value)*factor+0.5)) / factor
}

func floorValue(value any) float64 {
	return float64(int64(toFloat64(value)))
}

func ceilValue(value any) float64 {
	f := toFloat64(value)
	if float64(int64(f)) == f {
		return f
	}
	return float64(int64(f) + 1)
}

func maxInt(a, b any) int64 {
	if toInt64(a) > toInt64(b) {
		return toInt64(a)
	}
	return toInt64(b)
}

func minInt(a, b any) int64 {
	if toInt64(a) < toInt64(b) {
		return toInt64(a)
	}
	return toInt64(b)
}

func toInt64(value any) int64 {
	switch v := value.(type) {
	case int:
		return int64(v)
	case int8:
		return int64(v)
	case int16:
		return int64(v)
	case int32:
		return int64(v)
	case int64:
		return v
	case uint:
		return int64(v)
	case uint8:
		return int64(v)
	case uint16:
		return int64(v)
	case uint32:
		return int64(v)
	case uint64:
		return int64(v)
	case float32:
		return int64(v)
	case float64:
		return int64(v)
	case string:
		number, _ := strconv.ParseInt(strings.TrimSpace(v), 10, 64)
		return number
	}
	return 0
}

func toFloat64(value any) float64 {
	switch v := value.(type) {
	case float64:
		return v
	case float32:
		return float64(v)
	case int:
		return float64(v)
	case int64:
		return float64(v)
	case string:
		number, _ := strconv.ParseFloat(strings.TrimSpace(v), 64)
		return number
	}
	return float64(toInt64(value))
}

// MergeFuncMap 合并内置与自定义函数, 自定义优先
func MergeFuncMap(custom template.FuncMap) template.FuncMap {
	merged := BuiltinFuncMap()
	for name, fn := range custom {
		merged[name] = fn
	}
	return merged
}
