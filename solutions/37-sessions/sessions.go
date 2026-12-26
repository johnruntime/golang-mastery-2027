package sessions

import "net/http"

// SessionCookie returns a cookie named "__Host-session" for token with safe
// attributes: path "/", HttpOnly, Secure and SameSite Lax.
func SessionCookie(token string) *http.Cookie {
	return &http.Cookie{
		Name: "__Host-session", Value: token, Path: "/",
		HttpOnly: true, Secure: true, SameSite: http.SameSiteLaxMode,
	}
}
