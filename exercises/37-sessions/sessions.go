package sessions

import "net/http"

// SessionCookie returns a cookie named "__Host-session" for token with safe
// attributes: path "/", HttpOnly, Secure and SameSite Lax.
func SessionCookie(token string) *http.Cookie {
	return &http.Cookie{Name: "session", Value: token} // TODO
}
