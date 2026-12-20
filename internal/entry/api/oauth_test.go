// +----------------------------------------------------------------------
// | darkerjoe [ TheNightGaveMeBlackEyes,ButIUseThemToSearchForLight ]
// +----------------------------------------------------------------------
// | Copyright (c) 2026 darkerjoe
// +----------------------------------------------------------------------
// | Licensed ( MIT )
// +----------------------------------------------------------------------
// | Author: darkerjoe <xujoehall@gmail.com> | <gzxuchao@163.com>
// +----------------------------------------------------------------------
// | Description: API Entry OAuth 显式装配测试
// +----------------------------------------------------------------------
package api

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/darkerjoe/liongo/v8/core"
	oauthresource "github.com/darkerjoe/liongo/v8/internal/oauth/resource"
)

type oauthFake struct{}

func (oauthFake) Verify(_ context.Context, request core.OAuthRequest) (core.OAuthIdentity, error) {
	if request.Token != "good" {
		return core.OAuthIdentity{}, core.ErrOAuthTokenInvalid
	}
	return core.OAuthIdentity{Subject: "u1", Scopes: []string{"read"}}, nil
}

type dispatcherFake struct{}

func (dispatcherFake) Dispatch(context.Context, core.Invocation) (core.Reply, error) {
	return core.Reply{}, nil
}

func TestAPIOAuthExplicit(t *testing.T) {
	entry, err := New(map[string]any{
		"addr": ":0", "oauth": oauthFake{},
	})
	if err != nil {
		t.Fatal(err)
	}
	handler := entry.(*Entry).handler(dispatcherFake{})
	recorder := httptest.NewRecorder()
	handler.ServeHTTP(recorder, httptest.NewRequest(http.MethodGet, "/", nil))
	if recorder.Code != http.StatusUnauthorized {
		t.Fatalf("status=%d", recorder.Code)
	}
	request := httptest.NewRequest(http.MethodGet, "/", nil)
	request.Header.Set("Authorization", "Bearer good")
	recorder = httptest.NewRecorder()
	handler.ServeHTTP(recorder, request)
	if recorder.Code != http.StatusOK {
		t.Fatalf("status=%d body=%s", recorder.Code, recorder.Body.String())
	}
	recorder = httptest.NewRecorder()
	handler.ServeHTTP(recorder, httptest.NewRequest(http.MethodGet, oauthresource.MetadataPath, nil))
	if recorder.Code != http.StatusOK {
		t.Fatalf("metadata status=%d", recorder.Code)
	}
}
