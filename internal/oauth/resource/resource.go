// +----------------------------------------------------------------------
// | darkerjoe [ TheNightGaveMeBlackEyes,ButIUseThemToSearchForLight ]
// +----------------------------------------------------------------------
// | Copyright (c) 2026 darkerjoe
// +----------------------------------------------------------------------
// | Licensed ( MIT )
// +----------------------------------------------------------------------
// | Author: darkerjoe <xujoehall@gmail.com> | <gzxuchao@163.com>
// +----------------------------------------------------------------------
// | Description: 通用 OAuth Resource Server 中间件
// +----------------------------------------------------------------------
package resource

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strings"

	"github.com/darkerjoe/liongo/v8/core"
)

const MetadataPath = "/.well-known/oauth-protected-resource"

type Config struct {
	OAuth                core.OAuth
	Audience             string
	Scopes               []string
	Resource             string
	ResourceMetadataURL  string
	AuthorizationServers []string
	ScopesSupported      []string
}

type Middleware struct {
	config Config
}

func New(config Config) (*Middleware, error) {
	if config.OAuth == nil {
		return nil, fmt.Errorf("oauth resource: verifier is required")
	}
	return &Middleware{config: config}, nil
}

// Authenticate validates one HTTP request and returns the principal.
func (m *Middleware) Authenticate(r *http.Request) (core.Principal, error) {
	token, err := bearerToken(r)
	if err != nil {
		return core.Principal{}, err
	}
	identity, err := m.config.OAuth.Verify(r.Context(), core.OAuthRequest{
		Token: token, Audience: m.config.Audience, Scopes: m.config.Scopes,
	})
	if err != nil {
		return core.Principal{}, err
	}
	return core.Principal{
		SubjectID: identity.Subject, SubjectType: "oauth",
		HomeTenantID: identity.TenantID, Scopes: identity.Scopes,
		Attributes: identity.Claims,
	}, nil
}

// Handler enforces OAuth and injects the verified principal.
func (m *Middleware) Handler(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		principal, err := m.Authenticate(r)
		if err != nil {
			m.Challenge(w, r, err)
			return
		}
		next.ServeHTTP(w, r.WithContext(core.WithPrincipal(r.Context(), principal)))
	})
}

// AuthenticateContext is a helper for non-HTTP adapters.
func (m *Middleware) AuthenticateContext(ctx context.Context, token string) (core.Principal, error) {
	identity, err := m.config.OAuth.Verify(ctx, core.OAuthRequest{
		Token: token, Audience: m.config.Audience, Scopes: m.config.Scopes,
	})
	if err != nil {
		return core.Principal{}, err
	}
	return core.Principal{
		SubjectID: identity.Subject, SubjectType: "oauth",
		HomeTenantID: identity.TenantID, Scopes: identity.Scopes,
		Attributes: identity.Claims,
	}, nil
}

func (m *Middleware) Challenge(w http.ResponseWriter, r *http.Request, err error) {
	status := http.StatusUnauthorized
	challenge := `Bearer realm="liongo"`
	if errors.Is(err, core.ErrOAuthScopeMissing) {
		status = http.StatusForbidden
		challenge = `Bearer error="insufficient_scope"`
	}
	if len(m.config.Scopes) > 0 {
		challenge += `, scope="` + strings.Join(m.config.Scopes, " ") + `"`
	}
	if metadataURL := m.metadataURL(r); metadataURL != "" {
		challenge += `, resource_metadata="` + metadataURL + `"`
	}
	w.Header().Set("WWW-Authenticate", challenge)
	http.Error(w, http.StatusText(status), status)
}

func (m *Middleware) MetadataHandler() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		resource := m.config.Resource
		if resource == "" {
			scheme := "http"
			if r.TLS != nil {
				scheme = "https"
			}
			resource = scheme + "://" + r.Host + "/"
		}
		authorizationServers := m.config.AuthorizationServers
		scopes := m.config.ScopesSupported
		if provider, ok := m.config.OAuth.(core.OAuthMetadataProvider); ok {
			metadata := provider.Metadata()
			if len(authorizationServers) == 0 {
				authorizationServers = metadata.AuthorizationServers
			}
			if len(scopes) == 0 {
				scopes = metadata.ScopesSupported
			}
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]any{
			"resource":                 resource,
			"authorization_servers":    authorizationServers,
			"scopes_supported":         scopes,
			"bearer_methods_supported": []string{"header"},
		})
	}
}

func (m *Middleware) metadataURL(r *http.Request) string {
	if m.config.ResourceMetadataURL != "" {
		return m.config.ResourceMetadataURL
	}
	scheme := "http"
	if r.TLS != nil {
		scheme = "https"
	}
	return scheme + "://" + r.Host + MetadataPath
}

func bearerToken(r *http.Request) (string, error) {
	header := strings.TrimSpace(r.Header.Get("Authorization"))
	if header == "" {
		return "", core.ErrOAuthTokenInvalid
	}
	parts := strings.Fields(header)
	if len(parts) != 2 || !strings.EqualFold(parts[0], "Bearer") || parts[1] == "" {
		return "", core.ErrOAuthTokenInvalid
	}
	return parts[1], nil
}
