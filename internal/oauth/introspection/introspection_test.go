// +----------------------------------------------------------------------
// | darkerjoe [ TheNightGaveMeBlackEyes,ButIUseThemToSearchForLight ]
// +----------------------------------------------------------------------
// | Copyright (c) 2026 darkerjoe
// +----------------------------------------------------------------------
// | Licensed ( MIT )
// +----------------------------------------------------------------------
// | Author: darkerjoe <xujoehall@gmail.com> | <gzxuchao@163.com>
// +----------------------------------------------------------------------
// | Description: Introspection 驱动测试
// +----------------------------------------------------------------------
package introspection

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"

	"github.com/darkerjoe/liongo/v8/core"
)

func TestIntrospectionVerifyAndCache(t *testing.T) {
	var calls atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls.Add(1)
		if err := r.ParseForm(); err != nil {
			t.Fatal(err)
		}
		w.Header().Set("Content-Type", "application/json")
		if r.Form.Get("token") == "good" {
			_, _ = w.Write([]byte(`{"active":true,"sub":"u1","tenant_id":"t1","scope":"read write","exp":9999999999}`))
			return
		}
		_, _ = w.Write([]byte(`{"active":false}`))
	}))
	defer server.Close()
	verifier, err := New(map[string]any{"endpoint": server.URL, "cache_ttl": "1s"})
	if err != nil {
		t.Fatal(err)
	}
	identity, err := verifier.Verify(context.Background(), core.OAuthRequest{Token: "good", Scopes: []string{"read"}})
	if err != nil || identity.Subject != "u1" || identity.TenantID != "t1" {
		t.Fatalf("identity=%+v err=%v", identity, err)
	}
	if _, err := verifier.Verify(context.Background(), core.OAuthRequest{Token: "good", Scopes: []string{"read"}}); err != nil {
		t.Fatal(err)
	}
	if calls.Load() != 1 {
		t.Fatalf("calls=%d", calls.Load())
	}
	if _, err := verifier.Verify(context.Background(), core.OAuthRequest{Token: "bad"}); !errors.Is(err, core.ErrOAuthTokenInvalid) {
		t.Fatalf("err=%v", err)
	}
}
