// +----------------------------------------------------------------------
// | darkerjoe [ TheNightGaveMeBlackEyes,ButIUseThemToSearchForLight ]
// +----------------------------------------------------------------------
// | Copyright (c) 2026 darkerjoe
// +----------------------------------------------------------------------
// | Licensed ( MIT )
// +----------------------------------------------------------------------
// | Author: darkerjoe <xujoehall@gmail.com> | <gzxuchao@163.com>
// +----------------------------------------------------------------------
// | Description: tag 验证器实现(12 条内置规则 + 自定义规则)
// +----------------------------------------------------------------------
package validate

import (
	"fmt"
	"net/url"
	"reflect"
	"regexp"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/darkerjoe/liongo/core"
)

// defaultMessages 默认错误消息
var defaultMessages = map[string]string{
	"validate.required": "该字段不能为空",
	"validate.min":      "长度或数值不能小于 {{param}}",
	"validate.max":      "长度或数值不能大于 {{param}}",
	"validate.len":      "长度必须等于 {{param}}",
	"validate.between":  "长度或数值必须在 {{param}} 之间",
	"validate.email":    "邮箱格式不正确",
	"validate.url":      "URL 格式不正确",
	"validate.regex":    "格式不匹配",
	"validate.in":       "取值必须在 {{param}} 中",
	"validate.numeric":  "必须是数字",
	"validate.date":     "日期格式不正确",
	"validate.bool":     "必须是布尔值",
	"validate.target":   "目标必须是结构体或结构体指针",
}

// Validator 验证器
type Validator struct {
	mu            sync.RWMutex
	rules         map[string]core.RuleFunc
	messages      map[string]string
	regexMu       sync.Mutex
	regexps       map[string]*regexp.Regexp
	lang          core.Lang
	defaultLocale string
}

// 架构函数
// 可选配置：lang (core.Lang)、locale (string，默认 en)
func New(config map[string]any) (core.Validate, error) {
	ins := &Validator{
		rules:    make(map[string]core.RuleFunc),
		messages: make(map[string]string),
		regexps:  make(map[string]*regexp.Regexp),
	}
	if config != nil {
		if lang, ok := config["lang"].(core.Lang); ok && lang != nil {
			ins.lang = lang
			ins.defaultLocale = "en"
		}
		if locale, ok := config["locale"].(string); ok && locale != "" {
			ins.defaultLocale = locale
		}
	}
	for name, fn := range builtinRules {
		ins.rules[name] = fn
	}
	// regex 规则复用编译缓存, 避免每次校验重复 regexp.Compile
	ins.rules["regex"] = func(value any, param string) bool {
		matcher, err := ins.regexpOf(param)
		if err != nil {
			return false
		}
		return matcher.MatchString(toString(value))
	}
	return ins, nil
}

// NewWithLang 创建带语言组件的验证器；默认 locale 为 en。
func NewWithLang(lang core.Lang, config map[string]any) (core.Validate, error) {
	copied := make(map[string]any, len(config)+1)
	for key, value := range config {
		copied[key] = value
	}
	copied["lang"] = lang
	return New(copied)
}

// Struct 按 validate tag 校验结构体
func (v *Validator) Struct(target any) core.FieldErrors {
	return v.StructFor(v.defaultLocale, target)
}

// StructFor 按指定 locale 校验结构体
func (v *Validator) StructFor(locale string, target any) core.FieldErrors {
	errs := core.FieldErrors{}
	if target == nil {
		return errs
	}
	rv := reflect.ValueOf(target)
	for rv.Kind() == reflect.Pointer {
		if rv.IsNil() {
			return errs
		}
		rv = rv.Elem()
	}
	if rv.Kind() != reflect.Struct {
		errs["_"] = []string{v.message(locale, "target", "", "")}
		return errs
	}
	v.validateStruct(rv, "", locale, errs)
	return errs
}

// validateStruct 递归校验结构体字段
func (v *Validator) validateStruct(rv reflect.Value, prefix, locale string, errs core.FieldErrors) {
	rt := rv.Type()
	for i := 0; i < rt.NumField(); i++ {
		field := rt.Field(i)
		if !field.IsExported() {
			continue
		}
		fieldValue := rv.Field(i)
		name := fieldName(field)

		// 未声明 validate tag 的嵌套结构体继续递归
		tag := field.Tag.Get("validate")
		if tag == "" {
			v.walkNested(fieldValue, name, prefix, locale, errs)
			continue
		}
		if tag == "-" {
			continue
		}

		value := fieldValue.Interface()
		for _, rule := range splitRules(tag) {
			ruleName, param := parseRule(rule)
			fn, ok := v.rule(ruleName)
			if !ok {
				continue
			}
			if ruleName == "required" && isZero(value) {
				v.addError(locale, errs, prefix+name, ruleName, param)
				break
			}
			if ruleName != "required" && isZero(value) {
				// 非必填且为空时跳过其它规则
				continue
			}
			if !fn(value, param) {
				v.addError(locale, errs, prefix+name, ruleName, param)
			}
		}

		v.walkNested(fieldValue, name, prefix, locale, errs)
	}
}

// walkNested 递归嵌套结构体
func (v *Validator) walkNested(fieldValue reflect.Value, name, prefix, locale string, errs core.FieldErrors) {
	for fieldValue.Kind() == reflect.Pointer || fieldValue.Kind() == reflect.Interface {
		if fieldValue.IsNil() {
			return
		}
		fieldValue = fieldValue.Elem()
	}
	if fieldValue.Kind() != reflect.Struct {
		return
	}
	if fieldValue.Type() == reflect.TypeOf(time.Time{}) {
		return
	}
	v.validateStruct(fieldValue, prefix+name+".", locale, errs)
}

// Var 按规则串校验单值
func (v *Validator) Var(value any, rules string) core.FieldErrors {
	return v.VarFor(v.defaultLocale, value, rules)
}

// VarFor 按指定 locale 校验单值
func (v *Validator) VarFor(locale string, value any, rules string) core.FieldErrors {
	errs := core.FieldErrors{}
	for _, rule := range splitRules(rules) {
		ruleName, param := parseRule(rule)
		fn, ok := v.rule(ruleName)
		if !ok {
			continue
		}
		if ruleName == "required" {
			if isZero(value) {
				v.addError(locale, errs, "value", ruleName, param)
				break
			}
			continue
		}
		if isZero(value) {
			continue
		}
		if !fn(value, param) {
			v.addError(locale, errs, "value", ruleName, param)
		}
	}
	return errs
}

// RegisterRule 注册自定义规则
func (v *Validator) RegisterRule(name string, fn core.RuleFunc) core.Validate {
	if fn != nil {
		v.mu.Lock()
		v.rules[name] = fn
		v.mu.Unlock()
	}
	return v
}

// SetMessages 覆盖默认错误消息
func (v *Validator) SetMessages(messages map[string]string) core.Validate {
	v.mu.Lock()
	defer v.mu.Unlock()
	for key, val := range messages {
		v.messages[key] = val
	}
	return v
}

// rule 查找规则
func (v *Validator) rule(name string) (core.RuleFunc, bool) {
	v.mu.RLock()
	defer v.mu.RUnlock()
	fn, ok := v.rules[name]
	return fn, ok
}

// addError 追加错误
func (v *Validator) addError(locale string, errs core.FieldErrors, field, rule, param string) {
	msg := v.message(locale, rule, param, field)
	errs[field] = append(errs[field], msg)
}

// message 按 locale 生成字段错误文案；自定义 SetMessages 优先。
func (v *Validator) message(locale, rule, param, field string) string {
	v.mu.RLock()
	custom := v.messages["validate."+rule]
	v.mu.RUnlock()

	msg := custom
	if msg == "" && v.lang != nil {
		if translator, ok := v.lang.(core.LocaleTranslator); ok {
			key := "validate." + rule
			if translated := translator.TranslateFor(locale, key, param); translated != "" && translated != key {
				msg = translated
			}
		}
	}
	if msg == "" {
		msg = defaultMessages["validate."+rule]
	}
	if msg == "" {
		msg = "validate failed: " + rule
	}
	msg = strings.ReplaceAll(msg, "{{param}}", param)
	msg = strings.ReplaceAll(msg, "{{field}}", field)
	return msg
}

// fieldName 取 label tag 优先, 其次 json tag, 缺省用字段名
func fieldName(field reflect.StructField) string {
	if label := field.Tag.Get("label"); label != "" {
		return label
	}
	tag := field.Tag.Get("json")
	if tag == "" || tag == "-" {
		return field.Name
	}
	name := strings.Split(tag, ",")[0]
	if name == "" {
		return field.Name
	}
	return name
}

// splitRules 拆分规则串
func splitRules(tag string) []string {
	var rules []string
	for _, item := range strings.Split(tag, ",") {
		item = strings.TrimSpace(item)
		if item != "" {
			rules = append(rules, item)
		}
	}
	return rules
}

// parseRule 解析 rule 与参数(支持 = 或 :)
func parseRule(raw string) (string, string) {
	if idx := strings.IndexAny(raw, "=:"); idx > 0 {
		return raw[:idx], raw[idx+1:]
	}
	return raw, ""
}

// regexpOf 缓存编译后的正则
func (v *Validator) regexpOf(pattern string) (*regexp.Regexp, error) {
	v.regexMu.Lock()
	defer v.regexMu.Unlock()
	if re, ok := v.regexps[pattern]; ok {
		return re, nil
	}
	re, err := regexp.Compile(pattern)
	if err != nil {
		return nil, err
	}
	v.regexps[pattern] = re
	return re, nil
}

// ---------- 内置规则
var _ core.LocaleValidate = (*Validator)(nil)

var builtinRules = map[string]core.RuleFunc{
	"required": func(value any, param string) bool { return !isZero(value) },
	"min": func(value any, param string) bool {
		limit, err := strconv.ParseFloat(param, 64)
		if err != nil || limit < 0 {
			return false
		}
		return measure(value) >= limit
	},
	"max": func(value any, param string) bool {
		limit, err := strconv.ParseFloat(param, 64)
		if err != nil {
			return false
		}
		return measure(value) <= limit
	},
	"len": func(value any, param string) bool {
		limit, err := strconv.ParseFloat(param, 64)
		if err != nil {
			return false
		}
		return measure(value) == limit
	},
	"between": func(value any, param string) bool {
		parts := strings.Split(param, "|")
		if len(parts) != 2 {
			return false
		}
		min, err1 := strconv.ParseFloat(strings.TrimSpace(parts[0]), 64)
		max, err2 := strconv.ParseFloat(strings.TrimSpace(parts[1]), 64)
		if err1 != nil || err2 != nil {
			return false
		}
		size := measure(value)
		return size >= min && size <= max
	},
	"email": func(value any, param string) bool {
		matched, _ := regexp.MatchString(`^[^@\s]+@[^@\s]+\.[^@\s]+$`, toString(value))
		return matched
	},
	"url": func(value any, param string) bool {
		parsed, err := url.ParseRequestURI(toString(value))
		return err == nil && parsed.Scheme != "" && parsed.Host != ""
	},
	"in": func(value any, param string) bool {
		target := toString(value)
		for _, item := range strings.Split(param, "|") {
			if strings.TrimSpace(item) == target {
				return true
			}
		}
		return false
	},
	"numeric": func(value any, param string) bool {
		_, err := strconv.ParseFloat(toString(value), 64)
		return err == nil
	},
	"date": func(value any, param string) bool {
		text := toString(value)
		for _, layout := range []string{"2006-01-02", "2006-01-02 15:04:05", time.RFC3339} {
			if _, err := time.Parse(layout, text); err == nil {
				return true
			}
		}
		return false
	},
	"bool": func(value any, param string) bool {
		switch value.(type) {
		case bool:
			return true
		}
		_, err := strconv.ParseBool(toString(value))
		return err == nil
	},
}

// regex 单独实现(需要编译缓存)
func init() {
	builtinRules["regex"] = func(value any, param string) bool {
		re, err := regexp.Compile(param)
		if err != nil {
			return false
		}
		return re.MatchString(toString(value))
	}
}

// measure 返回长度(字符串/切片/map)或数值
func measure(value any) float64 {
	rv := reflect.ValueOf(value)
	for rv.Kind() == reflect.Pointer {
		if rv.IsNil() {
			return 0
		}
		rv = rv.Elem()
	}
	switch rv.Kind() {
	case reflect.String, reflect.Slice, reflect.Map, reflect.Array:
		return float64(rv.Len())
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
		return float64(rv.Int())
	case reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64:
		return float64(rv.Uint())
	case reflect.Float32, reflect.Float64:
		return rv.Float()
	}
	number, err := strconv.ParseFloat(fmt.Sprint(value), 64)
	if err != nil {
		return 0
	}
	return number
}

// toString 转为字符串
func toString(value any) string {
	if value == nil {
		return ""
	}
	if str, ok := value.(string); ok {
		return str
	}
	return fmt.Sprint(value)
}

// isZero 判断零值
func isZero(value any) bool {
	if value == nil {
		return true
	}
	rv := reflect.ValueOf(value)
	for rv.Kind() == reflect.Pointer || rv.Kind() == reflect.Interface {
		if rv.IsNil() {
			return true
		}
		rv = rv.Elem()
	}
	switch rv.Kind() {
	case reflect.String:
		return rv.Len() == 0
	case reflect.Bool:
		return !rv.Bool()
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
		return rv.Int() == 0
	case reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64:
		return rv.Uint() == 0
	case reflect.Float32, reflect.Float64:
		return rv.Float() == 0
	case reflect.Slice, reflect.Map, reflect.Array:
		return rv.Len() == 0
	case reflect.Struct:
		return rv.IsZero()
	}
	return false
}

func init() {
	core.RegisterValidate("default", New)
}
