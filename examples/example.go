package main

import (
	"fmt"
	"net/http"
	"time"

	cb "github.com/cydave/go-cookie-builder"
)

func main() {
	// Configure a builder...
	expDuration := time.Duration(1) * time.Hour
	expTime := time.Now().UTC().Add(expDuration)
	builder := cb.NewBuilder(
		cb.WithSameSite(http.SameSiteStrictMode),
		cb.WithSecure(true),
		cb.WithHttpOnly(true),
		cb.WithPath("/"),
		cb.WithDomain("foo.bar"),
		cb.WithExpires(expTime),
		cb.WithMaxAgeDuration(expDuration),
	)
	// ... and start producing cookies.
	cookie := builder.New(cb.WithName("name"), cb.WithValue("value"))
	fmt.Println(cookie)

	cookie = builder.NewNameValue("name", "value")
	fmt.Println(cookie)

	cookie = builder.NewExpired(cb.WithName("this_cookie_is"), cb.WithValue("expired"))
	fmt.Println(cookie)

	//
	// OR ...
	//
	// Create a cookie without requiring a builder.
	cookie = cb.NewCookie(
		cb.WithName("name"),
		cb.WithValue("value"),
		cb.WithSameSite(http.SameSiteStrictMode),
		cb.WithSecure(true),
		cb.WithHttpOnly(true),
		cb.WithPath("/"),
		cb.WithDomain("foo.bar"),
	)
	fmt.Println(cookie)
}
