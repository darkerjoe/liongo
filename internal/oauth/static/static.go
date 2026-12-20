// +----------------------------------------------------------------------
// | darkerjoe [ TheNightGaveMeBlackEyes,ButIUseThemToSearchForLight ]
// +----------------------------------------------------------------------
// | Copyright (c) 2026 darkerjoe
// +----------------------------------------------------------------------
// | Licensed ( MIT )
// +----------------------------------------------------------------------
// | Author: darkerjoe <xujoehall@gmail.com> | <gzxuchao@163.com>
// +----------------------------------------------------------------------
// | Description: 静态 OAuth 驱动（测试/开发）
// +----------------------------------------------------------------------
package static

import (
	"context"
	"fmt"
	"strings"

	"github.com/darkerjoe/liongo/v8/core"
)

func init() {
	core.RegisterOAuth("static", New)
}

type token struct {
	subject string
	tenant  string
	scopes  []string
}

type Verifier struct {
	audience string
	tokens   map[string]token
}

func New(config map[string]any) (core.OAuth, error) {
	verifier := &Verifier{tokens: make(map[string]token)}
	if audience, ok := config["audience"].(string); ok {
		verifier.audience = audience
	}
	rawTokens, ok := config["tokens"].(map[string]any)
	if !ok || len(rawTokens) == 0 {
		return nil, fmt.Errorf("oauth static: tokens are required")
	}
	for value, raw := range rawTokens {
		attrs, ok := raw.(map[string]any)
		if !ok {
			return nil, fmt.Errorf("oauth static: token %q config must be an object", value)
		}
		item := token{subject: stringValue(attrs["subject"]), tenant: stringValue(attrs["tenant"])}
		item.scopes = stringSlice(attrs["scopes"])
		if item.subject == "" {
			return nil, fmt.Errorf("oauth static: token %q subject is required", value)
		}
		verifier.tokens[value] = item
	}
	return verifier, nil
}

func (v *Verifier) Verify(_ context.Context, request core.OAuthRequest) (core.OAuthIdentity, error) {
	if v.audience != "" && request.Audience != "" && request.Audience != v.audience {
		return core.OAuthIdentity{}, core.ErrOAuthTokenInvalid
	}
	item, ok := v.tokens[request.Token]
	if !ok {
		return core.OAuthIdentity{}, core.ErrOAuthTokenInvalid
	}
	for _, scope := range request.Scopes {
		if !hasScope(item.scopes, scope) {
			return core.OAuthIdentity{}, core.ErrOAuthScopeMissing
		}
	}
	return core.OAuthIdentity{
		Subject: item.subject, TenantID: item.tenant,
		Scopes: append([]string(nil), item.scopes...),
		Claims: map[string]any{"iss": "static"},
	}, nil
}

func (v *Verifier) Metadata() core.OAuthMetadata {
	return core.OAuthMetadata{Issuer: "static"}
}

func stringValue(value any) string {
	text, _ := value.(string)
	return text
}

func stringSlice(value any) []string {
	switch items := value.(type) {
	case []string:
		return append([]string(nil), items...)
	case []any:
		out := make([]string, 0, len(items))
		for _, item := range items {
			if text, ok := item.(string); ok {
				out = append(out, text)
			}
		}
		return out
	case string:
		if items == "" {
			return nil
		}
		parts := strings.Split(items, " ")
		out := make([]string, 0, len(parts))
		for _, part := range parts {
			if part != "" {
				out = append(out, part)
			}
		}
		return out
	default:
		return nil
	}
}

func hasScope(scopes []string, want string) bool {
	for _, scope := range scopes {
		if scope == want {
			return true
		}
	}
	return false
}
