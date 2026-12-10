package dto

import (
	"encoding/json"
	"net/url"
	"strings"
)

func normalizeParams(params map[string]any) map[string]any {
	if params == nil {
		return map[string]any{}
	}
	normalized := make(map[string]any, len(params))
	for key, value := range params {
		switch item := value.(type) {
		case url.Values:
			for field, values := range item {
				if len(values) == 1 {
					normalized[field] = expandJSON(values[0])
				} else {
					normalized[field] = values
				}
			}
		case []string:
			if len(item) == 1 {
				normalized[key] = expandJSON(item[0])
			} else {
				normalized[key] = item
			}
		case []any:
			if len(item) == 1 {
				switch item[0].(type) {
				case map[string]any, []any:
					normalized[key] = item
				default:
					normalized[key] = expandJSON(item[0])
				}
			} else {
				normalized[key] = item
			}
		default:
			normalized[key] = expandJSON(value)
		}
	}
	return normalized
}

func expandJSON(value any) any {
	text, ok := value.(string)
	if !ok {
		return value
	}
	trimmed := strings.TrimSpace(text)
	if len(trimmed) < 2 {
		return value
	}
	if (trimmed[0] == '{' && trimmed[len(trimmed)-1] == '}') ||
		(trimmed[0] == '[' && trimmed[len(trimmed)-1] == ']') {
		var decoded any
		if err := json.Unmarshal([]byte(trimmed), &decoded); err == nil {
			return decoded
		}
	}
	return value
}

func parseParams(params map[string]any, target any) error {
	raw, err := json.Marshal(normalizeParams(params))
	if err != nil {
		return err
	}
	return json.Unmarshal(raw, target)
}

func valueString(value any) string {
	switch item := value.(type) {
	case string:
		return strings.TrimSpace(item)
	case []string:
		if len(item) > 0 {
			return strings.TrimSpace(item[0])
		}
	case []any:
		if len(item) > 0 {
			return valueString(item[0])
		}
	}
	return ""
}

// ValueString 从入口值中提取字符串
func ValueString(value any) string {
	return valueString(value)
}
