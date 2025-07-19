package restServer

import (
	"context"
	jwtServiceInterface "example_project/infrastructure/jwtService/interface"
	"net/http"

	loggerInterface "example_project/infrastructure/logger/interface"
	restServerInterface "example_project/infrastructure/restServer/interface"
	middleware "example_project/infrastructure/restServer/middleware"
	"github.com/gorilla/mux"
)

type ctxKey string

const RequestParamsKey ctxKey = "requestParams"

type MuxServer struct {
	router               *mux.Router
	server               *http.Server
	logger               loggerInterface.Logger
	jwtMiddlewareHandler func(http.Handler) http.Handler
}

func NewMuxServer(logger loggerInterface.Logger, jwtService jwtServiceInterface.JWTService) restServerInterface.Server {
	router := mux.NewRouter()
	jwtMiddleware := middleware.NewJWTMiddleware(logger, jwtService)
	router.Use(middleware.RequestMiddleware(logger))
	router.Use(middleware.ErrorMiddleware(logger))

	return &MuxServer{
		router:               router,
		server:               &http.Server{Handler: router},
		logger:               logger,
		jwtMiddlewareHandler: jwtMiddleware.Handler(),
	}
}

func (s *MuxServer) RegisterPublicRoute(method, path string, handler http.HandlerFunc) {
	s.router.HandleFunc(path, func(w http.ResponseWriter, r *http.Request) {
		ctx := context.WithValue(r.Context(), RequestParamsKey, mux.Vars(r))
		handler(w, r.WithContext(ctx))
	}).Methods(method)
}

func (s *MuxServer) RegisterPrivateRoute(method, path string, handler http.HandlerFunc) {
	protectedHandler := s.jwtMiddlewareHandler(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		ctx := context.WithValue(r.Context(), RequestParamsKey, mux.Vars(r))
		handler(w, r.WithContext(ctx))
	}))
	s.router.Handle(path, protectedHandler).Methods(method)
}

func (s *MuxServer) Start(address string) error {
	s.server.Addr = address
	return s.server.ListenAndServe()
}
