package restMiddleware

import (
	"fmt"
	"net/http"

	loggerInterface "example_project/infrastructure/logger/interface"
)

func RequestMiddleware(logger loggerInterface.Logger) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			logger.Info(r.Context(), fmt.Sprintf("Request: Method=%s, Path=%s", r.Method, r.URL.Path))
			next.ServeHTTP(w, r)
		})
	}
}
