// +----------------------------------------------------------------------
// | darkerjoe [ TheNightGaveMeBlackEyes,ButIUseThemToSearchForLight ]
// +----------------------------------------------------------------------
// | Copyright (c) 2026 darkerjoe
// +----------------------------------------------------------------------
// | Licensed ( MIT )
// +----------------------------------------------------------------------
// | Author: darkerjoe <xujoehall@gmail.com> | <gzxuchao@163.com>
// +----------------------------------------------------------------------
// | Description: JWT/JWKS OAuth 驱动
// +----------------------------------------------------------------------
package jwt

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/darkerjoe/liongo/v8/core"
	jwtlib "github.com/golang-jwt/jwt/v5"
)

func init() {
	core.RegisterOAuth("jwt", New)
}

type Verifier struct {
	issuers    []string
	audience   string
	algorithms []string
	leeway     time.Duration
	caches     map[string]*keyCache
}

func New(config map[string]any) (core.OAuth, error) {
	issuers := stringSlice(config["issuers"])
	if issuer, ok := config["issuer"].(string); ok && issuer != "" {
		issuers = append(issuers, issuer)
	}
	if len(issuers) == 0 {
		return nil, fmt.Errorf("oauth jwt: issuer or issuers is required")
	}
	jwksURL, _ := config["jwks_url"].(string)
	issuerJWKS := stringMap(config["issuer_jwks"])
	if jwksURL == "" && len(issuerJWKS) == 0 {
		return nil, fmt.Errorf("oauth jwt: jwks_url or issuer_jwks is required")
	}
	if len(issuers) == 0 {
		for issuer := range issuerJWKS {
			issuers = append(issuers, issuer)
		}
	}
	if len(issuers) == 0 {
		return nil, fmt.Errorf("oauth jwt: issuer or issuers is required")
	}
	audience, _ := config["audience"].(string)
	algorithms := stringSlice(config["algorithms"])
	if len(algorithms) == 0 {
		algorithms = []string{"RS256", "RS384", "RS512", "ES256", "ES384", "ES512"}
	}
	leeway := durationValue(config["clock_skew"])
	if leeway == 0 {
		leeway = time.Minute
	}
	cacheConfigBase := cacheConfig{
		softTTL:      durationValue(config["soft_ttl"]),
		hardTTL:      durationValue(config["hard_ttl"]),
		minRefresh:   durationValue(config["min_refresh"]),
		fetchTimeout: durationValue(config["fetch_timeout"]),
	}
	caches := make(map[string]*keyCache)
	var shared *keyCache
	if jwksURL != "" {
		base := cacheConfigBase
		base.url = jwksURL
		shared = newKeyCache(base)
	}
	for _, issuer := range issuers {
		url := issuerJWKS[issuer]
		if url == "" {
			url = jwksURL
		}
		if url == "" {
			return nil, fmt.Errorf("oauth jwt: missing jwks url for issuer %q", issuer)
		}
		cfg := cacheConfigBase
		cfg.url = url
		caches[issuer] = newKeyCache(cfg)
	}
	if len(issuers) == 1 && shared != nil {
		caches[issuers[0]] = shared
	}
	return &Verifier{
		issuers: issuers, audience: audience, algorithms: algorithms,
		leeway: leeway, caches: caches,
	}, nil
}

func (v *Verifier) Verify(ctx context.Context, request core.OAuthRequest) (core.OAuthIdentity, error) {
	if v.audience != "" && request.Audience != "" && request.Audience != v.audience {
		return core.OAuthIdentity{}, core.ErrOAuthTokenInvalid
	}
	claims := jwtlib.MapClaims{}
	options := []jwtlib.ParserOption{
		jwtlib.WithValidMethods(v.algorithms),
		jwtlib.WithLeeway(v.leeway),
		jwtlib.WithExpirationRequired(),
	}
	if v.audience != "" {
		options = append(options, jwtlib.WithAudience(v.audience))
	}
	parser := jwtlib.NewParser(options...)
	token, err := parser.ParseWithClaims(request.Token, claims, func(token *jwtlib.Token) (any, error) {
		issuer, _ := token.Claims.(jwtlib.MapClaims)["iss"].(string)
		if !v.allowedIssuer(issuer) {
			return nil, fmt.Errorf("oauth jwt: issuer %q is not allowed", issuer)
		}
		kid, _ := token.Header["kid"].(string)
		if kid == "" {
			return nil, fmt.Errorf("oauth jwt: kid is required")
		}
		cache := v.caches[issuer]
		if cache == nil {
			return nil, fmt.Errorf("oauth jwt: no key cache for issuer %q", issuer)
		}
		return cache.key(ctx, kid)
	})
	if err != nil || !token.Valid {
		return core.OAuthIdentity{}, fmt.Errorf("%w: %v", core.ErrOAuthTokenInvalid, err)
	}
	issuer, _ := claims["iss"].(string)
	subject, _ := claims["sub"].(string)
	if subject == "" {
		return core.OAuthIdentity{}, fmt.Errorf("%w: sub is required", core.ErrOAuthTokenInvalid)
	}
	tenant, _ := claims["tenant_id"].(string)
	if tenant == "" {
		tenant, _ = claims["tid"].(string)
	}
	scopes := claimScopes(claims)
	for _, scope := range request.Scopes {
		if !hasScope(scopes, scope) {
			return core.OAuthIdentity{}, core.ErrOAuthScopeMissing
		}
	}
	return core.OAuthIdentity{
		Subject: subject, TenantID: tenant, Issuer: issuer,
		Scopes: scopes, Claims: map[string]any(claims),
	}, nil
}

func (v *Verifier) Metadata() core.OAuthMetadata {
	return core.OAuthMetadata{Issuer: v.issuers[0], Issuers: append([]string(nil), v.issuers...)}
}

func (v *Verifier) allowedIssuer(issuer string) bool {
	for _, allowed := range v.issuers {
		if issuer == allowed {
			return true
		}
	}
	return false
}

func claimScopes(claims jwtlib.MapClaims) []string {
	if raw, ok := claims["scope"].(string); ok {
		return strings.Fields(raw)
	}
	return stringSlice(claims["scp"])
}

func hasScope(scopes []string, want string) bool {
	for _, scope := range scopes {
		if scope == want {
			return true
		}
	}
	return false
}

func stringSlice(value any) []string {
	switch items := value.(type) {
	case []string:
		return append([]string(nil), items...)
	case []any:
		out := make([]string, 0, len(items))
		for _, item := range items {
			if text, ok := item.(string); ok {
				out = append(out, text)
			}
		}
		return out
	case string:
		if items == "" {
			return nil
		}
		return strings.Fields(items)
	default:
		return nil
	}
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

func stringMap(value any) map[string]string {
	out := make(map[string]string)
	switch items := value.(type) {
	case map[string]string:
		for key, item := range items {
			out[key] = item
		}
	case map[string]any:
		for key, item := range items {
			if text, ok := item.(string); ok {
				out[key] = text
			}
		}
	}
	return out
}
