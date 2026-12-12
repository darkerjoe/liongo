// +----------------------------------------------------------------------
// | darkerjoe [ TheNightGaveMeBlackEyes,ButIUseThemToSearchForLight ]
// +----------------------------------------------------------------------
// | Copyright (c) 2026 darkerjoe
// +----------------------------------------------------------------------
// | Licensed ( MIT )
// +----------------------------------------------------------------------
// | Author: darkerjoe <xujoehall@gmail.com> | <gzxuchao@163.com>
// +----------------------------------------------------------------------
// | Description: OAuth 认证契约与驱动注册表
// +----------------------------------------------------------------------
package core

import (
	"context"
	"errors"
	"fmt"
	"sync"
)

var (
	ErrOAuthTokenInvalid = errors.New("oauth: token invalid")
	ErrOAuthScopeMissing = errors.New("oauth: scope missing")
	ErrOAuthUnavailable  = errors.New("oauth: verifier unavailable")
)

// OAuthRequest is one bearer token verification request.
type OAuthRequest struct {
	Token    string
	Audience string
	Scopes   []string
}

// OAuthIdentity is the authenticated subject returned by an OAuth driver.
type OAuthIdentity struct {
	Subject  string
	TenantID string
	Issuer   string
	Scopes   []string
	Claims   map[string]any
}

// OAuth verifies bearer tokens. Implementations must not depend on HTTP.
type OAuth interface {
	Verify(ctx context.Context, request OAuthRequest) (OAuthIdentity, error)
}

// OAuthMetadata is optional deployment metadata exposed by a driver.
type OAuthMetadata struct {
	Issuer                string
	Issuers               []string
	AuthorizationServers  []string
	ScopesSupported       []string
	ResourceDocumentation string
}

// OAuthMetadataProvider is implemented by drivers that expose metadata.
type OAuthMetadataProvider interface {
	Metadata() OAuthMetadata
}

// OAuthFactory creates an OAuth driver from configuration.
type OAuthFactory func(config map[string]any) (OAuth, error)

var (
	oauthMu    sync.RWMutex
	oauthStore = make(map[string]OAuthFactory)
)

// RegisterOAuth registers an OAuth driver; duplicate names panic.
func RegisterOAuth(name string, factory OAuthFactory) {
	if name == "" {
		panic("oauth: driver name cannot be empty")
	}
	if factory == nil {
		panic("oauth: factory cannot be nil")
	}
	oauthMu.Lock()
	defer oauthMu.Unlock()
	if _, exists := oauthStore[name]; exists {
		panic(fmt.Sprintf("the OAuth component %s already registered", name))
	}
	oauthStore[name] = factory
}

// NewOAuth creates a registered OAuth driver.
func NewOAuth(name string, config map[string]any) (OAuth, error) {
	oauthMu.RLock()
	factory, ok := oauthStore[name]
	oauthMu.RUnlock()
	if !ok {
		return nil, fmt.Errorf("the OAuth component %s not found", name)
	}
	return factory(config)
}

// OAuthNames returns registered driver names.
func OAuthNames() []string {
	oauthMu.RLock()
	defer oauthMu.RUnlock()
	names := make([]string, 0, len(oauthStore))
	for name := range oauthStore {
		names = append(names, name)
	}
	return names
}
