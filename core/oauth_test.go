// +----------------------------------------------------------------------
// | darkerjoe [ TheNightGaveMeBlackEyes,ButIUseThemToSearchForLight ]
// +----------------------------------------------------------------------
// | Copyright (c) 2026 darkerjoe
// +----------------------------------------------------------------------
// | Licensed ( MIT )
// +----------------------------------------------------------------------
// | Author: darkerjoe <xujoehall@gmail.com> | <gzxuchao@163.com>
// +----------------------------------------------------------------------
// | Description: OAuth 注册表测试
// +----------------------------------------------------------------------
package core

import (
	"context"
	"testing"
)

type oauthFake struct{}

func (oauthFake) Verify(context.Context, OAuthRequest) (OAuthIdentity, error) {
	return OAuthIdentity{}, nil
}

func TestOAuthRegistry(t *testing.T) {
	name := "test-oauth-registry"
	RegisterOAuth(name, func(map[string]any) (OAuth, error) { return oauthFake{}, nil })
	defer func() {
		oauthMu.Lock()
		delete(oauthStore, name)
		oauthMu.Unlock()
	}()
	if _, err := NewOAuth(name, nil); err != nil {
		t.Fatal(err)
	}
	if _, err := NewOAuth("missing-oauth", nil); err == nil {
		t.Fatal("missing driver should fail")
	}
	registered := false
	for _, item := range OAuthNames() {
		if item == name {
			registered = true
		}
	}
	if !registered {
		t.Fatal("driver name not listed")
	}
	defer func() {
		if recover() == nil {
			t.Fatal("duplicate registration should panic")
		}
	}()
	RegisterOAuth(name, func(map[string]any) (OAuth, error) { return oauthFake{}, nil })
}
