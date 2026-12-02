package dto

import (
	"encoding/json"
	"fmt"
	"net/url"
	"strings"
)

// CreateRequest 创建任务请求
type CreateRequest struct {
	Title  string `json:"title"`
	Status string `json:"status"`
}

// Parse 把入口参数解析到 DTO
func (r *CreateRequest) Parse(params map[string]any) error {
	if params == nil {
		params = map[string]any{}
	}
	normalized := make(map[string]any, len(params))
	for key, value := range params {
		switch item := value.(type) {
		case url.Values:
			for field, values := range item {
				if len(values) == 1 {
					normalized[field] = values[0]
				} else {
					normalized[field] = values
				}
			}
		case []string:
			if len(item) == 1 {
				normalized[key] = item[0]
			} else {
				normalized[key] = item
			}
		case []any:
			if len(item) == 1 {
				normalized[key] = item[0]
			} else {
				normalized[key] = item
			}
		default:
			normalized[key] = value
		}
	}
	raw, err := json.Marshal(normalized)
	if err != nil {
		return err
	}
	if err := json.Unmarshal(raw, r); err != nil {
		return err
	}
	r.Title = strings.TrimSpace(r.Title)
	if r.Status == "" {
		r.Status = "todo"
	}
	return nil
}

// Validate 字段校验
func (r *CreateRequest) Validate() map[string][]string {
	errs := make(map[string][]string)
	if r.Title == "" {
		errs["title"] = append(errs["title"], "title is required")
	}
	if len(r.Title) > 128 {
		errs["title"] = append(errs["title"], "title is too long")
	}
	switch r.Status {
	case "todo", "doing", "done":
	default:
		errs["status"] = append(errs["status"], "status must be todo, doing or done")
	}
	return errs
}

// ErrMessage 把校验错误转成可展示消息
func ErrMessage(errs map[string][]string) error {
	if len(errs) == 0 {
		return nil
	}
	parts := make([]string, 0, len(errs))
	for field, messages := range errs {
		parts = append(parts, field+": "+strings.Join(messages, ", "))
	}
	return fmt.Errorf("%s", strings.Join(parts, "; "))
}
