package restMiddleware

import (
	"fmt"
	"net/http"

	loggerInterface "example_project/infrastructure/logger/interface"
)

func ErrorMiddleware(logger loggerInterface.Logger) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			defer func() {
				if rec := recover(); rec != nil {
					logger.Error(r.Context(), fmt.Errorf("panic: %v, Path: %s, Method: %s", rec, r.URL.Path, r.Method))
					http.Error(w, "Internal Server Error", http.StatusInternalServerError)
				}
			}()
			next.ServeHTTP(w, r)
		})
	}
}
