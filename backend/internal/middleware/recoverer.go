package middleware

import (
	"log/slog"
	"net/http"
	"runtime/debug"

	"github.com/squad2/taskflow/internal/pkg/response"
)

// Recoverer recovers from panics, logs the stack trace, and returns a JSON
// 500 error envelope instead of letting the connection drop.
func Recoverer(logger *slog.Logger) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			defer func() {
				if rec := recover(); rec != nil && rec != http.ErrAbortHandler {
					logger.Error("panic recovered",
						"error", rec,
						"path", r.URL.Path,
						"stack", string(debug.Stack()),
					)
					response.Error(w, http.StatusInternalServerError,
						"INTERNAL_ERROR", "an unexpected error occurred", nil)
				}
			}()

			next.ServeHTTP(w, r)
		})
	}
}
