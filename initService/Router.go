package initService

import (
	userRest "example_project/adapter/controllers/rest"
	restServerInterface "example_project/infrastructure/restServer/interface"
)

type Router interface {
	RegisterRoutes()
}

type UserRouter struct {
	server     restServerInterface.Server
	controller *userRest.UserController
}

func NewUserRouter(
	server restServerInterface.Server,
	controller *userRest.UserController,
) *UserRouter {
	return &UserRouter{controller: controller, server: server}
}

func (r *UserRouter) RegisterRoutes() {
	r.server.RegisterPublicRoute("POST", "/user/create", r.controller.CreateAdminUser)
	r.server.RegisterPublicRoute("POST", "/user/register", r.controller.RegisterUser)
	r.server.RegisterPrivateRoute("GET", "/user/me", r.controller.Me)
	r.server.RegisterPrivateRoute("GET", "/user/{userID}", r.controller.GetUserByID)
}
