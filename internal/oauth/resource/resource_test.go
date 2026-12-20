// +----------------------------------------------------------------------
// | darkerjoe [ TheNightGaveMeBlackEyes,ButIUseThemToSearchForLight ]
// +----------------------------------------------------------------------
// | Copyright (c) 2026 darkerjoe
// +----------------------------------------------------------------------
// | Licensed ( MIT )
// +----------------------------------------------------------------------
// | Author: darkerjoe <xujoehall@gmail.com> | <gzxuchao@163.com>
// +----------------------------------------------------------------------
// | Description: OAuth Resource Server 中间件测试
// +----------------------------------------------------------------------
package resource

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/darkerjoe/liongo/v8/core"
)

type fakeOAuth struct{}

func (fakeOAuth) Verify(_ context.Context, request core.OAuthRequest) (core.OAuthIdentity, error) {
	if request.Token != "good" {
		return core.OAuthIdentity{}, core.ErrOAuthTokenInvalid
	}
	return core.OAuthIdentity{Subject: "u1", TenantID: "t1", Scopes: []string{"read"}}, nil
}

func TestMiddleware(t *testing.T) {
	middleware, err := New(Config{OAuth: fakeOAuth{}, Scopes: []string{"read"}})
	if err != nil {
		t.Fatal(err)
	}
	handler := middleware.Handler(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		principal, ok := core.PrincipalFrom(r.Context())
		if !ok || principal.SubjectID != "u1" || len(principal.Scopes) != 1 {
			t.Fatalf("principal=%+v ok=%v", principal, ok)
		}
		w.WriteHeader(http.StatusNoContent)
	}))
	request := httptest.NewRequest(http.MethodGet, "/", nil)
	request.Header.Set("Authorization", "Bearer good")
	recorder := httptest.NewRecorder()
	handler.ServeHTTP(recorder, request)
	if recorder.Code != http.StatusNoContent {
		t.Fatalf("status=%d", recorder.Code)
	}
	recorder = httptest.NewRecorder()
	handler.ServeHTTP(recorder, httptest.NewRequest(http.MethodGet, "/", nil))
	if recorder.Code != http.StatusUnauthorized || recorder.Header().Get("WWW-Authenticate") == "" {
		t.Fatalf("status=%d challenge=%q", recorder.Code, recorder.Header().Get("WWW-Authenticate"))
	}
}

func TestMetadata(t *testing.T) {
	middleware, _ := New(Config{
		OAuth: fakeOAuth{}, ResourceMetadataURL: "https://example.test/.well-known/oauth-protected-resource",
		AuthorizationServers: []string{"https://id.example"}, ScopesSupported: []string{"read"},
	})
	recorder := httptest.NewRecorder()
	middleware.MetadataHandler().ServeHTTP(recorder, httptest.NewRequest(http.MethodGet, MetadataPath, nil))
	if recorder.Code != http.StatusOK || recorder.Body.Len() == 0 {
		t.Fatalf("status=%d body=%s", recorder.Code, recorder.Body.String())
	}
}
