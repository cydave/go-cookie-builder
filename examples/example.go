package main

import (
	"fmt"
	"net/http"
	"time"

	cb "github.com/cydave/go-cookie-builder"
)

type CookieProvider struct {
	builder *cb.Builder
	expiry  time.Duration
}

func (c *CookieProvider) getExpiry() []cb.Opt {
	exp := time.Now().UTC().Add(c.expiry)
	expiry := cb.WithExpires(exp)
	maxAge := cb.WithMaxAgeDuration(c.expiry)
	return []cb.Opt{expiry, maxAge}
}

func (c *CookieProvider) CSRF(token string) *http.Cookie {
	opts := []cb.Opt{
		cb.WithName("__Host-csrf"),
		cb.WithValue(token),
	}
	opts = append(opts, c.getExpiry()...)
	return c.builder.New(opts...)
}

func (c *CookieProvider) Session(sessionID string) *http.Cookie {
	opts := []cb.Opt{
		cb.WithName("__Host-session"),
		cb.WithValue(sessionID),
	}
	opts = append(opts, c.getExpiry()...)
	return c.builder.New(opts...)
}

func main() {
	provider := &CookieProvider{
		expiry: time.Duration(1) * time.Hour,
		builder: cb.NewBuilder(
			cb.WithPath("/"),
			cb.WithDomain("foo.bar"),
			cb.WithSameSite(http.SameSiteStrictMode),
			cb.WithSecure(true),
			cb.WithHttpOnly(true),
		),
	}
	sessionCookie := provider.Session("session-id")
	csrfCookie := provider.CSRF("csrf-token")
	fmt.Printf("%#v\n", sessionCookie)
	fmt.Printf("%#v\n", csrfCookie)
}
