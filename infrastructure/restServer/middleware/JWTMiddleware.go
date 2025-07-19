package restMiddleware

import (
	"example_project/infrastructure/errors"
	jwtServiceInterface "example_project/infrastructure/jwtService/interface"
	logInterface "example_project/infrastructure/logger/interface"
	"net/http"
	"strings"
)

type JWTMiddleware struct {
	logger     logInterface.Logger
	jwtService jwtServiceInterface.JWTService
}

func NewJWTMiddleware(logger logInterface.Logger, jwtService jwtServiceInterface.JWTService) *JWTMiddleware {
	return &JWTMiddleware{
		logger:     logger,
		jwtService: jwtService,
	}
}

func (j *JWTMiddleware) Handler() func(http.Handler) http.Handler {

	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			token, err := extractAuthToken(r)
			if err != nil {
				http.Error(w, "Unauthorized", http.StatusUnauthorized)
				return
			}

			if !j.jwtService.Verify(token) {
				http.Error(w, "Unauthorized", http.StatusUnauthorized)
				return
			}

			ctx, err := j.jwtService.FillCtxWithParams(r.Context(), token)
			if err != nil {
				j.logger.Error(r.Context(), err)
				http.Error(w, "Unauthorized", http.StatusUnauthorized)
				return
			}

			r = r.WithContext(ctx)
			next.ServeHTTP(w, r)
		})

	}
}

func extractAuthToken(r *http.Request) (string, error) {
	authHeader := r.Header.Get("Authorization")
	if authHeader == "" {
		return "", errors.NewError("SYS", "missing token")
	}

	if strings.HasPrefix(authHeader, "Bearer ") {
		return strings.TrimPrefix(authHeader, "Bearer "), nil
	}

	return authHeader, nil
}
