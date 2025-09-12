package middleware

import (
	"net/http"

	"github.com/yourname/pulsetrack/services/common/logger"
)

// APIKeyMiddleware returns a middleware that checks X-API-Key header against provided key.
func APIKeyMiddleware(apiKey string) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			key := r.Header.Get("X-API-Key")
			if key == "" || key != apiKey {
				logger.Log.Sugar().Infow("unauthorized request", "path", r.URL.Path)
				http.Error(w, "unauthorized", http.StatusUnauthorized)
				return
			}
			next.ServeHTTP(w, r)
		})
	}
}
