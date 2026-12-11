// +----------------------------------------------------------------------
// | darkerjoe [ TheNightGaveMeBlackEyes,ButIUseThemToSearchForLight ]
// +----------------------------------------------------------------------
// | Copyright (c) 2026 darkerjoe
// +----------------------------------------------------------------------
// | Licensed ( MIT )
// +----------------------------------------------------------------------
// | Author: darkerjoe <xujoehall@gmail.com> | <gzxuchao@163.com>
// +----------------------------------------------------------------------
// | Description: .env 与 ${VAR} 展开
// +----------------------------------------------------------------------

package config

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

func loadDotEnv(dir string) (map[string]string, error) {
	path := filepath.Join(dir, ".env")
	data, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			return map[string]string{}, nil
		}
		return nil, fmt.Errorf("config: read %q: %w", path, err)
	}
	values := make(map[string]string)
	lines := strings.Split(string(data), "\n")
	for i, raw := range lines {
		line := strings.TrimSpace(strings.TrimSuffix(raw, "\r"))
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		line = strings.TrimPrefix(line, "export ")
		key, value, ok := strings.Cut(line, "=")
		if !ok {
			return nil, fmt.Errorf("config: %s:%d: expected KEY=VALUE", path, i+1)
		}
		key = strings.TrimSpace(key)
		if key == "" {
			return nil, fmt.Errorf("config: %s:%d: empty key", path, i+1)
		}
		value = strings.TrimSpace(value)
		if len(value) >= 2 {
			if (value[0] == '"' && value[len(value)-1] == '"') || (value[0] == '\'' && value[len(value)-1] == '\'') {
				value = value[1 : len(value)-1]
			}
		}
		values[key] = value
	}
	return values, nil
}

func expandValue(value any, lookup func(string) (string, bool), path string) (any, error) {
	switch item := value.(type) {
	case string:
		return expandString(item, lookup, path)
	case []any:
		for i, child := range item {
			expanded, err := expandValue(child, lookup, fmt.Sprintf("%s[%d]", path, i))
			if err != nil {
				return nil, err
			}
			item[i] = expanded
		}
		return item, nil
	case map[string]any:
		for key, child := range item {
			expanded, err := expandValue(child, lookup, path+"."+key)
			if err != nil {
				return nil, err
			}
			item[key] = expanded
		}
		return item, nil
	default:
		return value, nil
	}
}

func expandString(value string, lookup func(string) (string, bool), path string) (string, error) {
	if !strings.Contains(value, "$") {
		return value, nil
	}
	var builder strings.Builder
	for i := 0; i < len(value); {
		if value[i] != '$' {
			builder.WriteByte(value[i])
			i++
			continue
		}
		if i+1 < len(value) && value[i+1] == '$' {
			builder.WriteByte('$')
			i += 2
			continue
		}
		if i+1 >= len(value) || value[i+1] != '{' {
			builder.WriteByte('$')
			i++
			continue
		}
		end := strings.IndexByte(value[i+2:], '}')
		if end < 0 {
			return "", fmt.Errorf("%s: unclosed ${...}", path)
		}
		expression := value[i+2 : i+2+end]
		name, fallback, hasFallback := strings.Cut(expression, ":")
		name = strings.TrimSpace(name)
		if name == "" {
			return "", fmt.Errorf("%s: empty environment variable name", path)
		}
		replacement, ok := lookup(name)
		if !ok {
			if !hasFallback {
				return "", fmt.Errorf("%s: environment variable %q is not set", path, name)
			}
			replacement = fallback
		}
		builder.WriteString(replacement)
		i += 2 + end + 1
	}
	return builder.String(), nil
}
