// +----------------------------------------------------------------------
// | darkerjoe [ TheNightGaveMeBlackEyes,ButIUseThemToSearchForLight ]
// +----------------------------------------------------------------------
// | Copyright (c) 2026 darkerjoe
// +----------------------------------------------------------------------
// | Licensed ( MIT )
// +----------------------------------------------------------------------
// | Author: darkerjoe <xujoehall@gmail.com> | <gzxuchao@163.com>
// +----------------------------------------------------------------------
// | Description: 静态 OAuth 驱动测试
// +----------------------------------------------------------------------
package static

import (
	"context"
	"errors"
	"testing"

	"github.com/darkerjoe/liongo/v8/core"
)

func TestStaticVerify(t *testing.T) {
	verifier, err := New(map[string]any{
		"audience": "mcp",
		"tokens": map[string]any{
			"good": map[string]any{"subject": "u1", "tenant": "t1", "scopes": []any{"mcp:read"}},
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	identity, err := verifier.Verify(context.Background(), core.OAuthRequest{
		Token: "good", Audience: "mcp", Scopes: []string{"mcp:read"},
	})
	if err != nil || identity.Subject != "u1" || identity.TenantID != "t1" {
		t.Fatalf("identity=%+v err=%v", identity, err)
	}
	if _, err := verifier.Verify(context.Background(), core.OAuthRequest{Token: "bad"}); !errors.Is(err, core.ErrOAuthTokenInvalid) {
		t.Fatalf("err=%v", err)
	}
	if _, err := verifier.Verify(context.Background(), core.OAuthRequest{Token: "good", Scopes: []string{"mcp:write"}}); !errors.Is(err, core.ErrOAuthScopeMissing) {
		t.Fatalf("err=%v", err)
	}
}
