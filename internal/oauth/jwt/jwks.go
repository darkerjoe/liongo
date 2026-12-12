// +----------------------------------------------------------------------
// | darkerjoe [ TheNightGaveMeBlackEyes,ButIUseThemToSearchForLight ]
// +----------------------------------------------------------------------
// | Copyright (c) 2026 darkerjoe
// +----------------------------------------------------------------------
// | Licensed ( MIT )
// +----------------------------------------------------------------------
// | Author: darkerjoe <xujoehall@gmail.com> | <gzxuchao@163.com>
// +----------------------------------------------------------------------
// | Description: JWKS 拉取与缓存
// +----------------------------------------------------------------------
package jwt

import (
	"context"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rsa"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"math/big"
	"math/rand"
	"net/http"
	"sync"
	"time"

	"golang.org/x/sync/singleflight"
)

type cacheConfig struct {
	url          string
	softTTL      time.Duration
	hardTTL      time.Duration
	minRefresh   time.Duration
	fetchTimeout time.Duration
}

type keyCache struct {
	config cacheConfig
	client *http.Client
	group  singleflight.Group

	mu          sync.Mutex
	keys        map[string]any
	softExpiry  time.Time
	hardExpiry  time.Time
	lastAttempt time.Time
	refreshing  bool
}

func newKeyCache(config cacheConfig) *keyCache {
	if config.softTTL <= 0 {
		config.softTTL = 10 * time.Minute
	}
	if config.hardTTL <= 0 {
		config.hardTTL = time.Hour
	}
	if config.minRefresh <= 0 {
		config.minRefresh = 30 * time.Second
	}
	if config.fetchTimeout <= 0 {
		config.fetchTimeout = 5 * time.Second
	}
	return &keyCache{
		config: config, client: &http.Client{Timeout: config.fetchTimeout},
		keys: make(map[string]any),
	}
}

func (c *keyCache) key(ctx context.Context, kid string) (any, error) {
	now := time.Now()
	c.mu.Lock()
	key, exists := c.keys[kid]
	softExpired := now.After(c.softExpiry)
	hardExpired := now.After(c.hardExpiry)
	c.mu.Unlock()
	if exists && !softExpired {
		return key, nil
	}
	if exists && softExpired && !hardExpired {
		c.refreshAsync()
		return key, nil
	}
	if exists && hardExpired {
		if _, err := c.refresh(ctx); err != nil {
			return nil, err
		}
		c.mu.Lock()
		key, exists = c.keys[kid]
		c.mu.Unlock()
		if !exists {
			return nil, fmt.Errorf("oauth jwt: unknown key id %q", kid)
		}
		return key, nil
	}
	if !exists && !c.canRefresh(now) {
		return nil, fmt.Errorf("oauth jwt: unknown key id %q", kid)
	}
	if _, err := c.refresh(ctx); err != nil && (!exists || hardExpired) {
		return nil, err
	}
	c.mu.Lock()
	key, exists = c.keys[kid]
	c.mu.Unlock()
	if !exists {
		return nil, fmt.Errorf("oauth jwt: unknown key id %q", kid)
	}
	return key, nil
}

func (c *keyCache) canRefresh(now time.Time) bool {
	c.mu.Lock()
	defer c.mu.Unlock()
	return now.Sub(c.lastAttempt) >= c.config.minRefresh
}

func (c *keyCache) refreshAsync() {
	if !c.canRefresh(time.Now()) {
		return
	}
	c.mu.Lock()
	if c.refreshing {
		c.mu.Unlock()
		return
	}
	c.refreshing = true
	c.mu.Unlock()
	go func() {
		defer func() {
			c.mu.Lock()
			c.refreshing = false
			c.mu.Unlock()
		}()
		_, _ = c.refresh(context.Background())
	}()
}

func (c *keyCache) refresh(ctx context.Context) (map[string]any, error) {
	result, err, _ := c.group.Do("jwks", func() (any, error) {
		keys, err := c.fetch(ctx)
		if err != nil {
			return nil, err
		}
		now := time.Now()
		c.mu.Lock()
		c.keys = keys
		c.lastAttempt = now
		c.softExpiry = now.Add(jitter(c.config.softTTL))
		c.hardExpiry = now.Add(c.config.hardTTL)
		c.mu.Unlock()
		return keys, nil
	})
	if err != nil {
		c.mu.Lock()
		c.lastAttempt = time.Now()
		c.mu.Unlock()
		return nil, err
	}
	return result.(map[string]any), nil
}

type jwksDocument struct {
	Keys []struct {
		Kty string `json:"kty"`
		Kid string `json:"kid"`
		N   string `json:"n"`
		E   string `json:"e"`
		Crv string `json:"crv"`
		X   string `json:"x"`
		Y   string `json:"y"`
	} `json:"keys"`
}

func (c *keyCache) fetch(ctx context.Context) (map[string]any, error) {
	request, err := http.NewRequestWithContext(ctx, http.MethodGet, c.config.url, nil)
	if err != nil {
		return nil, err
	}
	response, err := c.client.Do(request)
	if err != nil {
		return nil, fmt.Errorf("oauth jwt: fetch jwks: %w", err)
	}
	defer response.Body.Close()
	if response.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("oauth jwt: jwks status %d", response.StatusCode)
	}
	var document jwksDocument
	if err := json.NewDecoder(response.Body).Decode(&document); err != nil {
		return nil, fmt.Errorf("oauth jwt: decode jwks: %w", err)
	}
	keys := make(map[string]any)
	for _, item := range document.Keys {
		key, err := parseKey(item.Kty, item.N, item.E, item.Crv, item.X, item.Y)
		if err != nil {
			continue
		}
		if item.Kid == "" {
			continue
		}
		keys[item.Kid] = key
	}
	if len(keys) == 0 {
		return nil, fmt.Errorf("oauth jwt: jwks has no usable keys")
	}
	return keys, nil
}

func parseKey(kty, n, e, crv, x, y string) (any, error) {
	switch kty {
	case "RSA":
		modulus, err := base64.RawURLEncoding.DecodeString(n)
		if err != nil {
			return nil, err
		}
		exponent, err := base64.RawURLEncoding.DecodeString(e)
		if err != nil {
			return nil, err
		}
		return &rsa.PublicKey{N: new(big.Int).SetBytes(modulus), E: int(new(big.Int).SetBytes(exponent).Int64())}, nil
	case "EC":
		curve := curveByName(crv)
		if curve == nil {
			return nil, fmt.Errorf("oauth jwt: unsupported curve %q", crv)
		}
		xBytes, err := base64.RawURLEncoding.DecodeString(x)
		if err != nil {
			return nil, err
		}
		yBytes, err := base64.RawURLEncoding.DecodeString(y)
		if err != nil {
			return nil, err
		}
		return &ecdsa.PublicKey{Curve: curve, X: new(big.Int).SetBytes(xBytes), Y: new(big.Int).SetBytes(yBytes)}, nil
	default:
		return nil, fmt.Errorf("oauth jwt: unsupported key type %q", kty)
	}
}

func curveByName(name string) elliptic.Curve {
	switch name {
	case "P-256":
		return elliptic.P256()
	case "P-384":
		return elliptic.P384()
	case "P-521":
		return elliptic.P521()
	default:
		return nil
	}
}

func jitter(ttl time.Duration) time.Duration {
	if ttl <= 0 {
		return ttl
	}
	factor := 0.9 + rand.Float64()*0.2
	return time.Duration(float64(ttl) * factor)
}
