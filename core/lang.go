// +----------------------------------------------------------------------
// | darkerjoe [ TheNightGaveMeBlackEyes,ButIUseThemToSearchForLight ]
// +----------------------------------------------------------------------
// | Copyright (c) 2026 darkerjoe
// +----------------------------------------------------------------------
// | Licensed ( MIT )
// +----------------------------------------------------------------------
// | Author: darkerjoe <xujoehall@gmail.com> | <gzxuchao@163.com>
// +----------------------------------------------------------------------
// | Description: Lang 多语言接口
// +----------------------------------------------------------------------
package core

import (
	"embed"
	"fmt"
)

type Lang interface {
	// 自动检测语种
	// AutoSwitch() error
	// Translate 翻译
	Translate(key string, args ...any) string
	// UseLang 语种切换
	// 参数 lang 必须符合 BCP 47 语言标签, 如 zh-CN
	UseLang(lang string) error
	// AddTranslateFile 添加 L10n 翻译文件
	AddTranslateFile(tf embed.FS) Lang
	// AddSupportedLang 添加支持语种
	// 参数 lang 必须符合 BCP 47 语言标签, 如 zh-CN
	AddSupportedLang(lang string) Lang
}

// LocaleTranslator 可选接口：按指定 locale 翻译，不影响全局 currentLang。
// 内置 Texter 已实现；第三方 Lang 驱动可按需实现。
type LocaleTranslator interface {
	TranslateFor(locale, key string, args ...any) string
}

// ----- 注册多语言组件
// LangFactory 工厂函数类型：接收配置，返回组件实例
type LangFactory func(config map[string]any) (Lang, error)

// langStore 日志组件注册存储
var langStore = make(map[string]LangFactory)

// RegisterLang 注册多语言组件
func RegisterLang(name string, factory LangFactory) {
	if _, exists := langStore[name]; exists {
		panic(fmt.Sprintf("the Lang component %s already registered", name))
	}
	langStore[name] = factory
}

// NewLang 选择多语言组件并返回实例化对象
func NewLang(name string, config map[string]any) (Lang, error) {
	if fn, ok := langStore[name]; ok {
		return fn(config)
	}
	return nil, fmt.Errorf("the Lang component %s not found", name)
}
