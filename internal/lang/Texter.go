// +----------------------------------------------------------------------
// | darkerjoe [ TheNightGaveMeBlackEyes,ButIUseThemToSearchForLight ]
// +----------------------------------------------------------------------
// | Copyright (c) 2026 darkerjoe
// +----------------------------------------------------------------------
// | Licensed ( MIT )
// +----------------------------------------------------------------------
// | Author: darkerjoe <xujoehall@gmail.com> | <gzxuchao@163.com>
// +----------------------------------------------------------------------
// | Description: Texter 基于 golang.org/x/text 包多语言驱动实现类
// +----------------------------------------------------------------------
package lang

import (
	"embed"
	"encoding/json"
	"fmt"
	"sync"

	"github.com/darkerjoe/liongo/v8/core"
	"github.com/darkerjoe/liongo/v8/translation"
	"golang.org/x/text/language"
	"golang.org/x/text/message"
	"golang.org/x/text/message/catalog"
)

var _ core.Lang = (*Texter)(nil)

type Texter struct {
	mu               sync.Mutex
	translationFiles []embed.FS                        // L10n 翻译文件
	supportedTags    []language.Tag                    // 支持的语种
	matcher          language.Matcher                  // 语言匹配
	catalogBuilder   *catalog.Builder                  // 多语言目录
	currentLang      language.Tag                      // 当前语言
	printers         map[language.Tag]*message.Printer // 语言 printer map
	filepathFormat   string                            // 文件路径格式
	err              error                             // 最近一次加载错误
}

// 架构函数
// 默认加载框架内置翻译(en/zh), 加载失败返回 error
func NewTexter(config map[string]any) (*Texter, error) {
	ins := &Texter{
		translationFiles: []embed.FS{translation.FrameworkTranslationFile},
		filepathFormat:   "translations/%s/messages.gotext.json",
		catalogBuilder:   catalog.NewBuilder(),
		printers:         make(map[language.Tag]*message.Printer),
	}
	// 解析内置翻译
	if err := ins.parseAllCatalogBuilder(ins.translationFiles); err != nil {
		return nil, err
	}
	// 初始化支持的语种列表
	ins.supportedTags = []language.Tag{language.English, language.Chinese}
	ins.matcher = language.NewMatcher(ins.supportedTags)
	ins.currentLang = language.English
	ins.printerLocked(ins.currentLang)

	return ins, nil
}

// Translate 翻译
func (t *Texter) Translate(key string, args ...any) string {
	t.mu.Lock()
	printer := t.printerLocked(t.currentLang)
	t.mu.Unlock()
	return printer.Sprintf(key, args...)
}

// TranslateFor 使用指定语言翻译, 不影响全局 currentLang
func (t *Texter) TranslateFor(lang, key string, args ...any) string {
	tag := language.Make(lang)
	t.mu.Lock()
	matched, _, _ := t.matcher.Match(tag)
	printer := t.printerLocked(matched)
	t.mu.Unlock()
	return printer.Sprintf(key, args...)
}

// LangFor 返回指定语言的 printer(并发安全, 不复用全局 currentLang)
func (t *Texter) LangFor(lang string) *message.Printer {
	tag := language.Make(lang)
	t.mu.Lock()
	defer t.mu.Unlock()
	matched, _, _ := t.matcher.Match(tag)
	return t.printerLocked(matched)
}

// UseLang 语种切换
// 参数 lang 必须符合 BCP 47 语言标签, 如 zh-CN
func (t *Texter) UseLang(lang string) error {
	// 使用 Make, 避免 panic
	tag := language.Make(lang)
	// 如果 Make 解析失败，tag 就是 language.Und
	if tag == language.Und {
		return fmt.Errorf("invalid language tag: %s", lang)
	}
	t.mu.Lock()
	defer t.mu.Unlock()
	// 匹配最佳支持的语言
	matchedTag, _, _ := t.matcher.Match(tag)
	if matchedTag == language.Und {
		return fmt.Errorf("unsupported language: %s", tag)
	}
	t.printerLocked(matchedTag)
	// 切换当前语种
	t.currentLang = matchedTag
	return nil
}

// AddTranslateFile 新增 L10n 翻译文件
// 失败时不会 panic 或退出进程, 可通过 Err() 获取
func (t *Texter) AddTranslateFile(tf embed.FS) core.Lang {
	t.mu.Lock()
	defer t.mu.Unlock()
	if err := t.parseOneCatalogBuilder(tf); err != nil {
		t.err = err
		return t
	}
	t.translationFiles = append(t.translationFiles, tf)
	return t
}

// Err 返回最近一次翻译文件加载错误
func (t *Texter) Err() error {
	t.mu.Lock()
	defer t.mu.Unlock()
	return t.err
}

// SupportedTags 返回驱动支持的语种列表
func (t *Texter) SupportedTags() []language.Tag {
	t.mu.Lock()
	defer t.mu.Unlock()
	tags := make([]language.Tag, len(t.supportedTags))
	copy(tags, t.supportedTags)
	return tags
}

// AddSupportedLang 新增支持语种
// 参数 lang 必须符合 BCP 47 语言标签, 如 zh-CN
func (t *Texter) AddSupportedLang(lang string) core.Lang {
	langTag := language.Make(lang)
	if langTag == language.Und {
		return t
	}
	t.mu.Lock()
	defer t.mu.Unlock()
	t.supportedTags = append(t.supportedTags, langTag)
	// 重建 matcher, 否则新语种不会被匹配到
	t.matcher = language.NewMatcher(t.supportedTags)
	return t
}

// printerLocked 取得(必要时创建)指定语言的 printer, 调用方必须持有 t.mu
func (t *Texter) printerLocked(tag language.Tag) *message.Printer {
	if printer, exist := t.printers[tag]; exist {
		return printer
	}
	printer := message.NewPrinter(tag, message.Catalog(t.catalogBuilder))
	t.printers[tag] = printer
	return printer
}

// parseAllCatalogBuilder 解析所有 L10n 文件并添加到 CatalogBuilder
func (t *Texter) parseAllCatalogBuilder(files []embed.FS) error {
	for _, file := range files {
		if err := t.parseOneCatalogBuilder(file); err != nil {
			return err
		}
	}
	return nil
}

// parseOneCatalogBuilder 解析单个 L10n 文件并添加到 CatalogBuilder
func (t *Texter) parseOneCatalogBuilder(file embed.FS) error {
	entries, err := file.ReadDir("translations")
	if err != nil {
		return fmt.Errorf("lang: read translations dir: %w", err)
	}
	for _, entry := range entries {
		if !entry.IsDir() {
			continue
		}
		langDir := entry.Name()
		tag := language.Make(langDir)
		if tag == language.Und {
			return fmt.Errorf("lang: invalid language dir %q", langDir)
		}
		filePath := fmt.Sprintf(t.filepathFormat, langDir)
		data, err := file.ReadFile(filePath)
		if err != nil {
			return fmt.Errorf("lang: read file %q: %w", filePath, err)
		}
		// 文件内容结构体
		var fileContent struct {
			Language string `json:"language"`
			Messages []struct {
				ID          string `json:"id"`
				Message     string `json:"message"`
				Translation string `json:"translation"`
			} `json:"messages"`
		}
		if err := json.Unmarshal(data, &fileContent); err != nil {
			return fmt.Errorf("lang: parse JSON %q: %w", filePath, err)
		}
		for _, msg := range fileContent.Messages {
			if err := t.catalogBuilder.SetString(tag, msg.ID, msg.Translation); err != nil {
				return fmt.Errorf("lang: set message %q: %w", msg.ID, err)
			}
		}
	}
	return nil
}
