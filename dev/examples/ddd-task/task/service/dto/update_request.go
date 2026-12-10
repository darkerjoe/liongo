package dto

import (
	"strings"
)

// UpdateRequest 更新任务请求; nil 表示不修改
type UpdateRequest struct {
	Title  *string `json:"title"`
	Status *string `json:"status"`
}

// Parse 解析更新参数
func (r *UpdateRequest) Parse(params map[string]any) error {
	if err := parseParams(params, r); err != nil {
		return err
	}
	if r.Title != nil {
		value := strings.TrimSpace(*r.Title)
		r.Title = &value
	}
	return nil
}

// Validate 校验更新字段
func (r *UpdateRequest) Validate() map[string][]string {
	errs := make(map[string][]string)
	if r.Title == nil && r.Status == nil {
		errs["patch"] = append(errs["patch"], "at least one field is required")
	}
	if r.Title != nil {
		if *r.Title == "" {
			errs["title"] = append(errs["title"], "title is required")
		}
		if len(*r.Title) > 128 {
			errs["title"] = append(errs["title"], "title is too long")
		}
	}
	if r.Status != nil {
		switch *r.Status {
		case "todo", "doing", "done":
		default:
			errs["status"] = append(errs["status"], "status must be todo, doing or done")
		}
	}
	return errs
}
