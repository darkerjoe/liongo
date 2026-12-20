// +----------------------------------------------------------------------
// | darkerjoe [ TheNightGaveMeBlackEyes,ButIUseThemToSearchForLight ]
// +----------------------------------------------------------------------
// | Copyright (c) 2026 darkerjoe
// +----------------------------------------------------------------------
// | Licensed ( MIT )
// +----------------------------------------------------------------------
// | Author: darkerjoe <xujoehall@gmail.com> | <gzxuchao@163.com>
// +----------------------------------------------------------------------
// | Description: JWT/JWKS 驱动测试
// +----------------------------------------------------------------------
package jwt

import (
	"context"
	"crypto/rand"
	"crypto/rsa"
	"encoding/base64"
	"encoding/json"
	"math/big"
	"net/http"
	"net/http/httptest"
	"os"
	"sync/atomic"
	"testing"
	"time"

	"github.com/darkerjoe/liongo/v8/core"
	jwtlib "github.com/golang-jwt/jwt/v5"
)

func TestJWTVerify(t *testing.T) {
	key, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatal(err)
	}
	document := jwksFor(key, "kid-1")
	var current atomic.Value
	current.Store(document)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write([]byte(current.Load().(string)))
	}))
	defer server.Close()

	verifier, err := New(map[string]any{
		"issuer": "https://id.example", "audience": "mcp",
		"jwks_url": server.URL, "min_refresh": "1ms", "soft_ttl": "1h",
	})
	if err != nil {
		t.Fatal(err)
	}
	token := signToken(t, key, "kid-1", "u1", "t1", "read", time.Now().Add(time.Hour))
	identity, err := verifier.Verify(context.Background(), core.OAuthRequest{Token: token, Audience: "mcp", Scopes: []string{"read"}})
	if err != nil || identity.Subject != "u1" || identity.TenantID != "t1" {
		t.Fatalf("identity=%+v err=%v", identity, err)
	}
	if _, err := verifier.Verify(context.Background(), core.OAuthRequest{Token: token, Audience: "other"}); err == nil {
		t.Fatal("wrong audience should fail")
	}
	expired := signToken(t, key, "kid-1", "u1", "t1", "read", time.Now().Add(-time.Hour))
	if _, err := verifier.Verify(context.Background(), core.OAuthRequest{Token: expired}); err == nil {
		t.Fatal("expired token should fail")
	}
}

func TestJWTRefreshesUnknownKid(t *testing.T) {
	first, _ := rsa.GenerateKey(rand.Reader, 2048)
	second, _ := rsa.GenerateKey(rand.Reader, 2048)
	var current atomic.Value
	current.Store(jwksFor(first, "kid-1"))
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write([]byte(current.Load().(string)))
	}))
	defer server.Close()
	verifier, err := New(map[string]any{
		"issuer": "https://id.example", "jwks_url": server.URL,
		"min_refresh": "1ms", "soft_ttl": "1h",
	})
	if err != nil {
		t.Fatal(err)
	}
	firstToken := signToken(t, first, "kid-1", "u1", "", "read", time.Now().Add(time.Hour))
	if _, err := verifier.Verify(context.Background(), core.OAuthRequest{Token: firstToken}); err != nil {
		t.Fatal(err)
	}
	current.Store(jwksFor(second, "kid-2"))
	time.Sleep(2 * time.Millisecond)
	secondToken := signToken(t, second, "kid-2", "u2", "", "read", time.Now().Add(time.Hour))
	identity, err := verifier.Verify(context.Background(), core.OAuthRequest{Token: secondToken})
	if err != nil || identity.Subject != "u2" {
		t.Fatalf("identity=%+v err=%v", identity, err)
	}
}

func jwksFor(key *rsa.PrivateKey, kid string) string {
	pub := key.PublicKey
	n := base64.RawURLEncoding.EncodeToString(pub.N.Bytes())
	e := base64.RawURLEncoding.EncodeToString(big.NewInt(int64(pub.E)).Bytes())
	payload, _ := json.Marshal(map[string]any{"keys": []any{map[string]any{
		"kty": "RSA", "kid": kid, "n": n, "e": e,
	}}})
	return string(payload)
}

func signToken(t *testing.T, key *rsa.PrivateKey, kid, subject, tenant, scope string, exp time.Time) string {
	t.Helper()
	token := jwtlib.NewWithClaims(jwtlib.SigningMethodRS256, jwtlib.MapClaims{
		"iss": "https://id.example", "aud": "mcp", "sub": subject,
		"tenant_id": tenant, "scope": scope, "exp": exp.Unix(),
	})
	token.Header["kid"] = kid
	signed, err := token.SignedString(key)
	if err != nil {
		t.Fatal(err)
	}
	return signed
}

func TestExternalJWKS(t *testing.T) {
	jwksURL := os.Getenv("LIONGO_JWKS_URL")
	issuer := os.Getenv("LIONGO_JWT_ISSUER")
	token := os.Getenv("LIONGO_JWT_TOKEN")
	audience := os.Getenv("LIONGO_JWT_AUDIENCE")
	if jwksURL == "" || issuer == "" || token == "" {
		t.Skip("LIONGO_JWKS_URL / LIONGO_JWT_ISSUER / LIONGO_JWT_TOKEN not set")
	}
	verifier, err := New(map[string]any{
		"issuer": issuer, "audience": audience, "jwks_url": jwksURL,
	})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := verifier.Verify(context.Background(), core.OAuthRequest{Token: token, Audience: audience}); err != nil {
		t.Fatal(err)
	}
}

func TestJWTPerIssuerJWKS(t *testing.T) {
	keyA, _ := rsa.GenerateKey(rand.Reader, 2048)
	keyB, _ := rsa.GenerateKey(rand.Reader, 2048)
	serverA := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write([]byte(jwksFor(keyA, "kid-a")))
	}))
	defer serverA.Close()
	serverB := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write([]byte(jwksFor(keyB, "kid-b")))
	}))
	defer serverB.Close()
	verifier, err := New(map[string]any{
		"issuers": []string{"https://a.example", "https://b.example"},
		"issuer_jwks": map[string]string{
			"https://a.example": serverA.URL,
			"https://b.example": serverB.URL,
		},
		"soft_ttl": "1h",
	})
	if err != nil {
		t.Fatal(err)
	}
	tokenA := signTokenForIssuer(t, keyA, "kid-a", "https://a.example", "a1", time.Now().Add(time.Hour))
	tokenB := signTokenForIssuer(t, keyB, "kid-b", "https://b.example", "b1", time.Now().Add(time.Hour))
	if identity, err := verifier.Verify(context.Background(), core.OAuthRequest{Token: tokenA}); err != nil || identity.Subject != "a1" {
		t.Fatalf("A identity=%+v err=%v", identity, err)
	}
	if identity, err := verifier.Verify(context.Background(), core.OAuthRequest{Token: tokenB}); err != nil || identity.Subject != "b1" {
		t.Fatalf("B identity=%+v err=%v", identity, err)
	}
}

func signTokenForIssuer(t *testing.T, key *rsa.PrivateKey, kid, issuer, subject string, exp time.Time) string {
	t.Helper()
	token := jwtlib.NewWithClaims(jwtlib.SigningMethodRS256, jwtlib.MapClaims{
		"iss": issuer, "aud": "mcp", "sub": subject,
		"tenant_id": "t1", "scope": "read", "exp": exp.Unix(),
	})
	token.Header["kid"] = kid
	signed, err := token.SignedString(key)
	if err != nil {
		t.Fatal(err)
	}
	return signed
}
