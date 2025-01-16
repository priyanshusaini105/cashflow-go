package middleware

import (
	"log"
	"net/http"
	"time"
)

// Logger wraps an http.Handler and logs request information
func Logger(inner http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()

		inner.ServeHTTP(w, r)

		log.Printf(
			"%s\t%s\t%s\n",
			r.Method,
			r.RequestURI,
			time.Since(start),
		)
	})
}
// Enhanced middleware
// Enhanced middleware
// Logging improvements
// Logging improvements
