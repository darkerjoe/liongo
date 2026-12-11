// +----------------------------------------------------------------------
// | darkerjoe [ TheNightGaveMeBlackEyes,ButIUseThemToSearchForLight ]
// +----------------------------------------------------------------------
// | Copyright (c) 2026 darkerjoe
// +----------------------------------------------------------------------
// | Licensed ( MIT )
// +----------------------------------------------------------------------
// | Author: darkerjoe <xujoehall@gmail.com> | <gzxuchao@163.com>
// +----------------------------------------------------------------------
// | Description: MCP OAuth Resource Server 接入点
// +----------------------------------------------------------------------
package server

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strings"
)

// OAuthConfig configures this MCP server as an OAuth 2.1 resource server.
// It does not issue tokens; the host application or an external IdP does.
type OAuthConfig struct {
	ResourceMetadataURL  string
	AuthorizationServers []string
	Scopes               []string
	Verify               func(ctx context.Context, token string) error
}

func (e *Entry) authorizeOAuth(r *http.Request) error {
	if e.opts.OAuth == nil {
		return nil
	}
	header := strings.TrimSpace(r.Header.Get("Authorization"))
	if header == "" {
		return errors.New("missing bearer token")
	}
	parts := strings.Fields(header)
	if len(parts) != 2 || !strings.EqualFold(parts[0], "Bearer") || parts[1] == "" {
		return errors.New("invalid bearer token")
	}
	if e.opts.OAuth.Verify == nil {
		return errors.New("oauth verifier is not configured")
	}
	if err := e.opts.OAuth.Verify(r.Context(), parts[1]); err != nil {
		return fmt.Errorf("token rejected: %w", err)
	}
	return nil
}

func (e *Entry) oauthChallenge(w http.ResponseWriter, r *http.Request) {
	metadataURL := e.opts.OAuth.ResourceMetadataURL
	if metadataURL == "" {
		scheme := "http"
		if r.TLS != nil {
			scheme = "https"
		}
		metadataURL = scheme + "://" + r.Host + "/.well-known/oauth-protected-resource"
	}
	challenge := `Bearer resource_metadata="` + metadataURL + `"`
	if len(e.opts.OAuth.Scopes) > 0 {
		challenge += `, scope="` + strings.Join(e.opts.OAuth.Scopes, " ") + `"`
	}
	w.Header().Set("WWW-Authenticate", challenge)
	http.Error(w, "unauthorized", http.StatusUnauthorized)
}

func (e *Entry) oauthMetadata(w http.ResponseWriter, r *http.Request) {
	scheme := "http"
	if r.TLS != nil {
		scheme = "https"
	}
	resource := scheme + "://" + r.Host + "/mcp"
	w.Header().Set("Content-Type", "application/json")
	_ = writeJSON(w, map[string]any{
		"resource":                 resource,
		"authorization_servers":    e.opts.OAuth.AuthorizationServers,
		"scopes_supported":         e.opts.OAuth.Scopes,
		"bearer_methods_supported": []string{"header"},
	})
}

func writeJSON(w http.ResponseWriter, value any) error {
	return json.NewEncoder(w).Encode(value)
}
