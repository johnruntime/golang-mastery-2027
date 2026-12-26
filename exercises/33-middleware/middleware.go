package middleware

import "net/http"

// RequireHeader responds 401 unless the request has a non-empty header name.
// This practises middleware; it is not authentication.
func RequireHeader(name string, next http.Handler) http.Handler {
	return next // TODO
}
