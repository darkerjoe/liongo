// +----------------------------------------------------------------------
// | darkerjoe [ TheNightGaveMeBlackEyes,ButIUseThemToSearchForLight ]
// +----------------------------------------------------------------------
// | Copyright (c) 2026 darkerjoe
// +----------------------------------------------------------------------
// | Licensed ( MIT )
// +----------------------------------------------------------------------
// | Author: darkerjoe <xujoehall@gmail.com> | <gzxuchao@163.com>
// +----------------------------------------------------------------------
// | Description: RFC 7662 introspection OAuth 驱动
// +----------------------------------------------------------------------
package introspection

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"strings"
	"sync"
	"time"

	"github.com/darkerjoe/liongo/v8/core"
)

func init() {
	core.RegisterOAuth("introspection", New)
}

type Verifier struct {
	endpoint     string
	clientID     string
	clientSecret string
	audience     string
	cacheTTL     time.Duration
	client       *http.Client

	mu    sync.Mutex
	cache map[string]cacheEntry
}

type cacheEntry struct {
	identity core.OAuthIdentity
	expiry   time.Time
}

type introspectionResponse struct {
	Active   bool   `json:"active"`
	Subject  string `json:"sub"`
	TenantID string `json:"tenant_id"`
	TID      string `json:"tid"`
	Issuer   string `json:"iss"`
	Scope    string `json:"scope"`
	Exp      int64  `json:"exp"`
	Claims   map[string]any
}

func New(config map[string]any) (core.OAuth, error) {
	endpoint, _ := config["endpoint"].(string)
	if endpoint == "" {
		return nil, fmt.Errorf("oauth introspection: endpoint is required")
	}
	audience, _ := config["audience"].(string)
	clientID, _ := config["client_id"].(string)
	clientSecret, _ := config["client_secret"].(string)
	timeout := durationValue(config["timeout"])
	if timeout <= 0 {
		timeout = 5 * time.Second
	}
	cacheTTL := durationValue(config["cache_ttl"])
	if cacheTTL < 0 {
		cacheTTL = 0
	}
	return &Verifier{
		endpoint: endpoint, clientID: clientID, clientSecret: clientSecret,
		audience: audience, cacheTTL: cacheTTL,
		client: &http.Client{Timeout: timeout}, cache: make(map[string]cacheEntry),
	}, nil
}

func (v *Verifier) Verify(ctx context.Context, request core.OAuthRequest) (core.OAuthIdentity, error) {
	if v.audience != "" && request.Audience != "" && request.Audience != v.audience {
		return core.OAuthIdentity{}, core.ErrOAuthTokenInvalid
	}
	key := cacheKey(request.Token)
	if v.cacheTTL > 0 {
		v.mu.Lock()
		entry, ok := v.cache[key]
		v.mu.Unlock()
		if ok && time.Now().Before(entry.expiry) {
			return checkScopes(entry.identity, request.Scopes)
		}
	}
	identity, expiresAt, err := v.introspect(ctx, request.Token)
	if err != nil {
		return core.OAuthIdentity{}, err
	}
	if v.cacheTTL > 0 {
		expiry := time.Now().Add(v.cacheTTL)
		if !expiresAt.IsZero() && expiresAt.Before(expiry) {
			expiry = expiresAt
		}
		if time.Now().Before(expiry) {
			v.mu.Lock()
			v.cache[key] = cacheEntry{identity: identity, expiry: expiry}
			v.mu.Unlock()
		}
	}
	return checkScopes(identity, request.Scopes)
}

func (v *Verifier) introspect(ctx context.Context, token string) (core.OAuthIdentity, time.Time, error) {
	form := url.Values{}
	form.Set("token", token)
	form.Set("token_type_hint", "access_token")
	request, err := http.NewRequestWithContext(ctx, http.MethodPost, v.endpoint, strings.NewReader(form.Encode()))
	if err != nil {
		return core.OAuthIdentity{}, time.Time{}, err
	}
	request.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	if v.clientID != "" {
		request.SetBasicAuth(v.clientID, v.clientSecret)
	}
	response, err := v.client.Do(request)
	if err != nil {
		return core.OAuthIdentity{}, time.Time{}, fmt.Errorf("%w: %v", core.ErrOAuthUnavailable, err)
	}
	defer response.Body.Close()
	if response.StatusCode != http.StatusOK {
		return core.OAuthIdentity{}, time.Time{}, fmt.Errorf("%w: introspection status %d", core.ErrOAuthUnavailable, response.StatusCode)
	}
	var payload introspectionResponse
	if err := json.NewDecoder(response.Body).Decode(&payload); err != nil {
		return core.OAuthIdentity{}, time.Time{}, fmt.Errorf("%w: decode introspection: %v", core.ErrOAuthUnavailable, err)
	}
	if !payload.Active {
		return core.OAuthIdentity{}, time.Time{}, core.ErrOAuthTokenInvalid
	}
	tenant := payload.TenantID
	if tenant == "" {
		tenant = payload.TID
	}
	identity := core.OAuthIdentity{
		Subject: payload.Subject, TenantID: tenant, Issuer: payload.Issuer,
		Scopes: strings.Fields(payload.Scope), Claims: payload.Claims,
	}
	var expiresAt time.Time
	if payload.Exp > 0 {
		expiresAt = time.Unix(payload.Exp, 0)
	}
	return identity, expiresAt, nil
}

func checkScopes(identity core.OAuthIdentity, required []string) (core.OAuthIdentity, error) {
	for _, scope := range required {
		if !hasScope(identity.Scopes, scope) {
			return core.OAuthIdentity{}, core.ErrOAuthScopeMissing
		}
	}
	return identity, nil
}

func hasScope(scopes []string, want string) bool {
	for _, scope := range scopes {
		if scope == want {
			return true
		}
	}
	return false
}

func cacheKey(token string) string {
	sum := sha256.Sum256([]byte(token))
	return hex.EncodeToString(sum[:])
}

func durationValue(value any) time.Duration {
	switch item := value.(type) {
	case time.Duration:
		return item
	case string:
		duration, _ := time.ParseDuration(item)
		return duration
	case int:
		return time.Duration(item) * time.Second
	case int64:
		return time.Duration(item) * time.Second
	case float64:
		return time.Duration(item * float64(time.Second))
	default:
		return 0
	}
}
