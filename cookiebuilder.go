package cookiebuilder

import (
	"net/http"
	"time"
)

type Opt func(cookie *http.Cookie)

func WithName(name string) Opt {
	return func(cookie *http.Cookie) {
		cookie.Name = name
	}
}

func WithValue(value string) Opt {
	return func(cookie *http.Cookie) {
		cookie.Value = value
	}
}

func WithQuoted(quoted bool) Opt {
	return func(cookie *http.Cookie) {
		cookie.Quoted = quoted
	}
}

func WithPath(path string) Opt {
	return func(cookie *http.Cookie) {
		cookie.Path = path
	}
}

func WithDomain(domain string) Opt {
	return func(cookie *http.Cookie) {
		cookie.Domain = domain
	}
}

func WithExpires(expires time.Time) Opt {
	return func(cookie *http.Cookie) {
		cookie.Expires = expires
	}
}

func WithMaxAge(maxAge int) Opt {
	return func(cookie *http.Cookie) {
		cookie.MaxAge = maxAge
	}
}

// WithMaxAgeDuration is an alias for WithMaxAge but accepts a time.Duration.
func WithMaxAgeDuration(maxAge time.Duration) Opt {
	return func(cookie *http.Cookie) {
		cookie.MaxAge = int(maxAge.Seconds())
	}
}

func WithExpired() Opt {
	return func(cookie *http.Cookie) {
		cookie.MaxAge = -1
		cookie.Expires = time.Now().UTC().Add(-time.Duration(1) * time.Minute)
	}
}

func WithSecure(secure bool) Opt {
	return func(cookie *http.Cookie) {
		cookie.Secure = secure
	}
}

func WithHttpOnly(httpOnly bool) Opt {
	return func(cookie *http.Cookie) {
		cookie.HttpOnly = httpOnly
	}
}

func WithSameSite(sameSite http.SameSite) Opt {
	return func(cookie *http.Cookie) {
		cookie.SameSite = sameSite
	}
}

func WithPartitioned(partitioned bool) Opt {
	return func(cookie *http.Cookie) {
		cookie.Partitioned = partitioned
	}
}

// WithSession configures a session cookie.
// A session cookie expires once the browser session ends.
func WithSession() Opt {
	return func(cookie *http.Cookie) {
		cookie.MaxAge = 0
		cookie.Expires = time.Time{}
	}
}

// Builder builds cookies with optional defaults.
type Builder struct {
	defaultOpts []Opt
}

// New creates a new http.Cookie.
func (b *Builder) New(opts ...Opt) *http.Cookie {
	cookie := &http.Cookie{}
	finalOpts := append(b.defaultOpts, opts...)
	for _, opt := range finalOpts {
		opt(cookie)
	}
	return cookie
}

// NewNameValue creates a new http.Cookie with the given name and value.
func (b *Builder) NewNameValue(name string, value string, opts ...Opt) *http.Cookie {
	cookie := &http.Cookie{}
	finalOpts := append(b.defaultOpts, []Opt{
		WithName(name),
		WithValue(value),
	}...)
	finalOpts = append(finalOpts, opts...)
	for _, opt := range finalOpts {
		opt(cookie)
	}
	return cookie
}

// NewValue creates a new http.Cookie with the required value.
func (b *Builder) NewValue(value string, opts ...Opt) *http.Cookie {
	cookie := &http.Cookie{}
	finalOpts := append(b.defaultOpts, WithValue(value))
	finalOpts = append(finalOpts, opts...)
	for _, opt := range finalOpts {
		opt(cookie)
	}
	return cookie
}

// NewExpired creates a new expired http.Cookie.
func (b *Builder) NewExpired(opts ...Opt) *http.Cookie {
	cookie := &http.Cookie{}
	finalOpts := append(b.defaultOpts, WithExpired(), WithValue(""))
	finalOpts = append(finalOpts, opts...)
	for _, opt := range finalOpts {
		opt(cookie)
	}
	return cookie
}

// NewBuilder creates a new cookie builder.
func NewBuilder(defaultOpts ...Opt) *Builder {
	return &Builder{defaultOpts: defaultOpts}
}

// NewCookie is a shortcut to build a cookie without a Builder.
func NewCookie(opts ...Opt) *http.Cookie {
	cookie := &http.Cookie{}
	for _, opt := range opts {
		opt(cookie)
	}
	return cookie
}
