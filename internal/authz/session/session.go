// +----------------------------------------------------------------------
// | darkerjoe [ TheNightGaveMeBlackEyes,ButIUseThemToSearchForLight ]
// +----------------------------------------------------------------------
// | Copyright (c) 2026 darkerjoe
// +----------------------------------------------------------------------
// | Licensed ( MIT )
// +----------------------------------------------------------------------
// | Author: darkerjoe <xujoehall@gmail.com> | <gzxuchao@163.com>
// +----------------------------------------------------------------------
// | Description: 源代码：internal/authz/session/session.go
// +----------------------------------------------------------------------

package session

import (
	"encoding/json"
	"fmt"
	"strings"

	"github.com/darkerjoe/liongo/v8/core"
)

// Config 描述 Session 中的 Principal 字段名。
type Config struct {
	SubjectID     string
	SubjectType   string
	HomeTenantID  string
	TenantIDs     string
	PlatformAdmin string
	Attributes    string
}

func (c Config) withDefaults() Config {
	if c.SubjectID == "" {
		c.SubjectID = "authz.subject_id"
	}
	if c.SubjectType == "" {
		c.SubjectType = "authz.subject_type"
	}
	if c.HomeTenantID == "" {
		c.HomeTenantID = "authz.tenant_id"
	}
	if c.TenantIDs == "" {
		c.TenantIDs = "authz.tenant_ids"
	}
	if c.PlatformAdmin == "" {
		c.PlatformAdmin = "authz.platform_admin"
	}
	if c.Attributes == "" {
		c.Attributes = "authz.attributes"
	}
	return c
}

// Load 从服务端 Session 组装 Principal；不信任请求头/body。
func Load(session core.Session, config Config) (core.Principal, error) {
	if session == nil {
		return core.Principal{}, fmt.Errorf("%w: session is nil", core.ErrAuthorizationDenied)
	}
	config = config.withDefaults()
	subjectValue, _ := session.Get(config.SubjectID)
	subjectID, _ := subjectValue.(string)
	if subjectID == "" {
		return core.Principal{}, fmt.Errorf("%w: subject is empty", core.ErrAuthorizationDenied)
	}
	principal := core.Principal{
		SubjectID:    subjectID,
		SubjectType:  stringValue(session, config.SubjectType),
		HomeTenantID: stringValue(session, config.HomeTenantID),
		TenantIDs:    tenantIDs(session, config.TenantIDs),
		Attributes:   attributes(session, config.Attributes),
	}
	if value, ok := session.Get(config.PlatformAdmin); ok {
		if flag, ok := value.(bool); ok {
			principal.PlatformAdmin = flag
		}
	}
	if principal.SubjectType == "" {
		principal.SubjectType = "user"
	}
	if principal.HomeTenantID != "" && !contains(principal.TenantIDs, principal.HomeTenantID) {
		principal.TenantIDs = append(principal.TenantIDs, principal.HomeTenantID)
	}
	if len(principal.TenantIDs) == 0 {
		return core.Principal{}, fmt.Errorf("%w: no authorized tenant", core.ErrTenantForbidden)
	}
	return principal, nil
}

func stringValue(session core.Session, key string) string {
	raw, _ := session.Get(key)
	value, _ := raw.(string)
	return value
}

func tenantIDs(session core.Session, key string) []string {
	value, ok := session.Get(key)
	if !ok || value == nil {
		return nil
	}
	switch items := value.(type) {
	case []string:
		return append([]string(nil), items...)
	case []any:
		result := make([]string, 0, len(items))
		for _, item := range items {
			if text, ok := item.(string); ok && text != "" {
				result = append(result, text)
			}
		}
		return result
	case string:
		text := strings.TrimSpace(items)
		if text == "" {
			return nil
		}
		var parsed []string
		if json.Unmarshal([]byte(text), &parsed) == nil {
			return trimAll(parsed)
		}
		return trimAll(strings.Split(text, ","))
	default:
		return nil
	}
}

func attributes(session core.Session, key string) map[string]any {
	value, _ := session.Get(key)
	switch item := value.(type) {
	case map[string]any:
		return item
	case string:
		var parsed map[string]any
		if json.Unmarshal([]byte(item), &parsed) == nil {
			return parsed
		}
	}
	return nil
}

func trimAll(items []string) []string {
	result := make([]string, 0, len(items))
	for _, item := range items {
		if item = strings.TrimSpace(item); item != "" {
			result = append(result, item)
		}
	}
	return result
}

func contains(items []string, target string) bool {
	for _, item := range items {
		if strings.TrimSpace(item) == target {
			return true
		}
	}
	return false
}
