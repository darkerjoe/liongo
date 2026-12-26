// +----------------------------------------------------------------------
// | darkerjoe [ TheNightGaveMeBlackEyes,ButIUseThemToSearchForLight ]
// +----------------------------------------------------------------------
// | Copyright (c) 2026 darkerjoe
// +----------------------------------------------------------------------
// | Licensed ( MIT )
// +----------------------------------------------------------------------
// | Author: darkerjoe <xujoehall@gmail.com> | <gzxuchao@163.com>
// +----------------------------------------------------------------------
// | Description: Session-backed CSRF protection helper for MVC
// +----------------------------------------------------------------------
package mvc

import (
	"crypto/rand"
	"crypto/subtle"
	"encoding/hex"
	"fmt"
	"strings"

	"github.com/darkerjoe/liongo/core"
)

// CSRFProtection stores one token per session and verifies unsafe requests.
// Applications should set Security.CSRF to csrf.Verify and expose Token to
// their templates/forms.
type CSRFProtection struct {
	SessionKey string
	HeaderName string
	FormField  string
}

// NewCSRFProtection creates a CSRF helper with safe defaults.
func NewCSRFProtection() *CSRFProtection {
	return &CSRFProtection{
		SessionKey: "mvc.csrf", HeaderName: "X-CSRF-Token", FormField: "_csrf",
	}
}

func (c *CSRFProtection) key() string {
	if c != nil && c.SessionKey != "" {
		return c.SessionKey
	}
	return "mvc.csrf"
}

func (c *CSRFProtection) header() string {
	if c != nil && c.HeaderName != "" {
		return c.HeaderName
	}
	return "X-CSRF-Token"
}

func (c *CSRFProtection) field() string {
	if c != nil && c.FormField != "" {
		return c.FormField
	}
	return "_csrf"
}

// Token returns the session CSRF token, creating it on first use.
func (c *CSRFProtection) Token(ctx *Context) (string, error) {
	if ctx == nil || ctx.Session == nil {
		return "", fmt.Errorf("mvc: csrf requires a session")
	}
	if stored, ok := ctx.Session.Get(c.key()); ok {
		if token, ok := stored.(string); ok && token != "" {
			return token, nil
		}
	}
	buffer := make([]byte, 32)
	if _, err := rand.Read(buffer); err != nil {
		return "", fmt.Errorf("mvc: csrf token: %w", err)
	}
	token := hex.EncodeToString(buffer)
	ctx.Session.Set(c.key(), token)
	return token, nil
}

// Verify validates the CSRF token for unsafe HTTP methods. Safe methods are
// ignored, so the same function can be installed for every request.
func (c *CSRFProtection) Verify(ctx *Context) error {
	if ctx == nil || !isUnsafeMethod(ctx.Request.Method()) {
		return nil
	}
	if ctx.Session == nil {
		return fmt.Errorf("mvc: csrf requires a session")
	}
	stored, ok := ctx.Session.Get(c.key())
	if !ok {
		return core.NewAppErrorSpec(core.ErrSpecForbidden)
	}
	expected, ok := stored.(string)
	if !ok || expected == "" {
		return core.NewAppErrorSpec(core.ErrSpecForbidden)
	}
	token := strings.TrimSpace(ctx.Request.HR().Header.Get(c.header()))
	if token == "" {
		token = strings.TrimSpace(ctx.Request.HR().FormValue(c.field()))
	}
	if token == "" || subtle.ConstantTimeCompare([]byte(token), []byte(expected)) != 1 {
		return core.NewAppErrorSpec(core.ErrSpecForbidden)
	}
	return nil
}
