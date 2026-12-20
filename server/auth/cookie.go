package auth

import (
	"context"
	"net/http"
	"strings"
	"time"

	"github.com/bigint/rag.computer/server/config"
	"github.com/bigint/rag.computer/server/settings"
)

type CookiePolicy struct {
	Secure   bool
	SameSite http.SameSite
	Domain   string
}

func CookiePolicyFor(ctx context.Context, cfg config.Config, runtime *settings.Settings) CookiePolicy {
	policy := CookiePolicy{
		Secure:   cfg.HTTPS || runtime.Bool(ctx, settings.SessionCookieSecure),
		SameSite: http.SameSiteLaxMode,
		Domain:   strings.TrimSpace(runtime.String(ctx, settings.SessionCookieDomain)),
	}
	switch strings.ToLower(runtime.String(ctx, settings.SessionCookieSameSite)) {
	case "strict":
		policy.SameSite = http.SameSiteStrictMode
	case "none":
		policy.SameSite = http.SameSiteNoneMode
		policy.Secure = true
	}
	return policy
}

func (c CookiePolicy) SessionCookie(session Session) string {
	return (&http.Cookie{
		Name:     CookieName,
		Value:    session.Token.value,
		Path:     "/",
		Domain:   c.Domain,
		Expires:  session.ExpiresAt,
		MaxAge:   int(time.Until(session.ExpiresAt) / time.Second),
		HttpOnly: true,
		Secure:   c.Secure,
		SameSite: c.SameSite,
	}).String()
}

func (c CookiePolicy) ClearedCookie() string {
	return (&http.Cookie{
		Name:     CookieName,
		Path:     "/",
		Domain:   c.Domain,
		MaxAge:   -1,
		HttpOnly: true,
		Secure:   c.Secure,
		SameSite: c.SameSite,
	}).String()
}
