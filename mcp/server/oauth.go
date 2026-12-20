// +----------------------------------------------------------------------
// | darkerjoe [ TheNightGaveMeBlackEyes,ButIUseThemToSearchForLight ]
// +----------------------------------------------------------------------
// | Copyright (c) 2026 darkerjoe
// +----------------------------------------------------------------------
// | Licensed ( MIT )
// +----------------------------------------------------------------------
// | Author: darkerjoe <xujoehall@gmail.com> | <gzxuchao@163.com>
// +----------------------------------------------------------------------
// | Description: MCP OAuth Resource Server 适配层
// +----------------------------------------------------------------------
package server

import (
	"encoding/json"
	"errors"
	"net/http"
	"strings"

	"github.com/darkerjoe/liongo/v8/core"
)

// OAuthConfig adapts a core.OAuth driver to MCP's HTTP behavior.
type OAuthConfig struct {
	OAuth                core.OAuth
	Audience             string
	ResourceMetadataURL  string
	AuthorizationServers []string
	Scopes               []string
}

func (e *Entry) authenticateOAuth(r *http.Request) (core.Principal, error) {
	header := strings.TrimSpace(r.Header.Get("Authorization"))
	if header == "" {
		return core.Principal{}, core.ErrOAuthTokenInvalid
	}
	parts := strings.Fields(header)
	if len(parts) != 2 || !strings.EqualFold(parts[0], "Bearer") || parts[1] == "" {
		return core.Principal{}, core.ErrOAuthTokenInvalid
	}
	identity, err := e.opts.OAuth.OAuth.Verify(r.Context(), core.OAuthRequest{
		Token: parts[1], Audience: e.opts.OAuth.Audience, Scopes: e.opts.OAuth.Scopes,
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

func (e *Entry) oauthChallenge(w http.ResponseWriter, r *http.Request, err error) {
	status := http.StatusUnauthorized
	challenge := `Bearer realm="liongo"`
	if errors.Is(err, core.ErrOAuthScopeMissing) {
		status = http.StatusForbidden
		challenge = `Bearer error="insufficient_scope"`
	}
	metadataURL := e.opts.OAuth.ResourceMetadataURL
	if metadataURL == "" {
		scheme := "http"
		if r.TLS != nil {
			scheme = "https"
		}
		metadataURL = scheme + "://" + r.Host + "/.well-known/oauth-protected-resource"
	}
	challenge += `, resource_metadata="` + metadataURL + `"`
	if len(e.opts.OAuth.Scopes) > 0 {
		challenge += `, scope="` + strings.Join(e.opts.OAuth.Scopes, " ") + `"`
	}
	w.Header().Set("WWW-Authenticate", challenge)
	http.Error(w, http.StatusText(status), status)
}

func (e *Entry) oauthMetadata(w http.ResponseWriter, r *http.Request) {
	scheme := "http"
	if r.TLS != nil {
		scheme = "https"
	}
	resource := scheme + "://" + r.Host + "/mcp"
	servers := e.opts.OAuth.AuthorizationServers
	scopes := e.opts.OAuth.Scopes
	if provider, ok := e.opts.OAuth.OAuth.(core.OAuthMetadataProvider); ok {
		metadata := provider.Metadata()
		if len(servers) == 0 {
			servers = metadata.AuthorizationServers
		}
		if len(scopes) == 0 {
			scopes = metadata.ScopesSupported
		}
	}
	w.Header().Set("Content-Type", "application/json")
	_ = writeJSON(w, map[string]any{
		"resource":                 resource,
		"authorization_servers":    servers,
		"scopes_supported":         scopes,
		"bearer_methods_supported": []string{"header"},
	})
}

func writeJSON(w http.ResponseWriter, value any) error {
	return json.NewEncoder(w).Encode(value)
}
