package helpers

import (
	rt "ShortedUrls/rt"
	"net/http"
)

// middleware de rate limit apenas para criacao
func WithRateLimit(next http.HandlerFunc) http.HandlerFunc {
	return func(rw http.ResponseWriter, req *http.Request) {
		ip := ClientIP(req)
		if !rt.Limiter.Allow(ip) {
			rw.Header().Set("Retry-After", "60")
			JsonError(rw, http.StatusTooManyRequests, "Muitas requisições de criação. Tente novamente em instantes.")
			return
		}
		next.ServeHTTP(rw, req)
	}
}
