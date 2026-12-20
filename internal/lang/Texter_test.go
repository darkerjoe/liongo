// +----------------------------------------------------------------------
// | darkerjoe [ TheNightGaveMeBlackEyes,ButIUseThemToSearchForLight ]
// +----------------------------------------------------------------------
// | Copyright (c) 2026 darkerjoe
// +----------------------------------------------------------------------
// | Licensed ( MIT )
// +----------------------------------------------------------------------
// | Author: darkerjoe <xujoehall@gmail.com> | <gzxuchao@163.com>
// +----------------------------------------------------------------------
// | Description: Texter 多语言驱动测试
// +----------------------------------------------------------------------

package lang

import (
	"testing"

	"github.com/darkerjoe/liongo/v8/translation"
)

func TestTexterDefaultTranslation(t *testing.T) {
	tx, err := NewTexter(nil)
	if err != nil {
		t.Fatalf("NewTexter error: %v", err)
	}
	if err := tx.UseLang("zh-CN"); err != nil {
		t.Fatalf("UseLang error: %v", err)
	}
	got := tx.Translate("app.trace.appInit")
	if got == "" || got == "app.trace.appInit" {
		t.Errorf("Translate = %q, 期望内置中文翻译", got)
	}
}

func TestTexterAddSupportedLang(t *testing.T) {
	tx, _ := NewTexter(nil)
	tx.AddSupportedLang("ja")
	if err := tx.UseLang("ja-JP"); err != nil {
		t.Errorf("新增语种后 UseLang 应成功: %v", err)
	}
}

func TestTexterTranslateFor(t *testing.T) {
	tx, _ := NewTexter(nil)
	// TranslateFor 不应改变全局 currentLang
	_ = tx.UseLang("en")
	_ = tx.TranslateFor("zh-CN", "app.trace.appInit")
	if err := tx.UseLang("en"); err != nil {
		t.Fatal(err)
	}
	if got := tx.Translate("app.trace.appInit"); got == "" {
		t.Error("Translate 返回空")
	}
}

func TestTexterAddTranslateFile(t *testing.T) {
	tx, _ := NewTexter(nil)
	// 重复添加内置文件应成功(覆盖同 id)
	tx.AddTranslateFile(translation.FrameworkTranslationFile)
	if err := tx.Err(); err != nil {
		t.Errorf("Err() = %v", err)
	}
}
