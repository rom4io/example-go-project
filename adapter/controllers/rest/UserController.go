package userRest

import (
	"bytes"
	"context"
	"encoding/json"
	userRestRequest "example_project/adapter/controllers/rest/request"
	"example_project/adapter/controllers/rest/serializer"
	usecaseInterface "example_project/boundary/domain/usecase"
	jwtservice "example_project/infrastructure/jwtService"
	loggerInterface "example_project/infrastructure/logger/interface"
	"example_project/infrastructure/restServer"
	"fmt"
	"io"
	"net/http"
)

type UserController struct {
	userUseCase usecaseInterface.UserUseCaseInterface
	logger      loggerInterface.Logger
}

func (c *UserController) RegisterUser(w http.ResponseWriter, r *http.Request) {
	requestData := &userRestRequest.RegistrationUserRequest{}
	requestBody, err := c.GetBody(r)
	if err != nil {
		http.Error(w, err.Error(), http.StatusForbidden)
		return
	}
	err = json.NewDecoder(bytes.NewReader(requestBody)).Decode(requestData)
	if err != nil {
		http.Error(w, err.Error(), http.StatusForbidden)
		return
	}

	responseDTO, err := c.userUseCase.Registration(r.Context(), requestData.GetRegistrationUserDto())
	if err != nil {
		http.Error(w, err.Error(), http.StatusForbidden)
		return
	}

	response, err := serializer.SerializeUserResponse(responseDTO)
	if err != nil {
		http.Error(w, err.Error(), http.StatusForbidden)
		return
	}

	c.JSONResponse(w, r, response, http.StatusCreated)
}

func (c *UserController) CreateAdminUser(w http.ResponseWriter, r *http.Request) {
	requestData := &userRestRequest.CreateAdminUserRequest{}
	requestBody, err := c.GetBody(r)
	if err != nil {
		http.Error(w, err.Error(), http.StatusForbidden)
		return
	}
	err = json.NewDecoder(bytes.NewReader(requestBody)).Decode(requestData)
	if err != nil {
		http.Error(w, err.Error(), http.StatusForbidden)
		return
	}

	createdUser, err := c.userUseCase.CreateAdmin(r.Context(), requestData.GetCreateAdminUserDto())
	if err != nil {
		http.Error(w, err.Error(), http.StatusForbidden)
		return
	}

	serializeUser, err := serializer.SerializeUserResponse(createdUser)
	if err != nil {
		http.Error(w, err.Error(), http.StatusForbidden)
		return
	}

	c.JSONResponse(w, r, serializeUser, http.StatusCreated)
}

func (c *UserController) GetUserByID(w http.ResponseWriter, r *http.Request) {
	executorRole, err := GetStrParamFromCtx(r.Context(), jwtservice.UserRoleKey)
	if err != nil {
		http.Error(w, err.Error(), http.StatusForbidden)
		return
	}

	userID, err := GetRouteParamFromCtx(r.Context(), "userID")
	if err != nil {
		http.Error(w, err.Error(), http.StatusForbidden)
		return
	}

	createdUser, err := c.userUseCase.GetUserByID(r.Context(), userID, executorRole)
	if err != nil {
		http.Error(w, err.Error(), http.StatusForbidden)
		return
	}

	serializeUser, err := serializer.SerializeUser(createdUser)
	if err != nil {
		http.Error(w, err.Error(), http.StatusForbidden)
		return
	}

	c.JSONResponse(w, r, serializeUser, http.StatusCreated)
}

func (c *UserController) Me(w http.ResponseWriter, r *http.Request) {
	executorUserID, err := GetStrParamFromCtx(r.Context(), jwtservice.UserIDKey)
	if err != nil {
		http.Error(w, err.Error(), http.StatusForbidden)
		return
	}

	user, err := c.userUseCase.GetMe(r.Context(), executorUserID)
	if err != nil {
		http.Error(w, err.Error(), http.StatusForbidden)
		return
	}

	response, err := serializer.SerializeUser(user)
	if err != nil {
		http.Error(w, err.Error(), http.StatusForbidden)
		return
	}

	c.JSONResponse(w, r, response, http.StatusCreated)
}

func (c *UserController) GetBody(r *http.Request) ([]byte, error) {
	if r.Body == nil {
		return nil, fmt.Errorf("Request body is nil")
	}
	requestBody, err := io.ReadAll(r.Body)
	if err != nil {
		return nil, err
	}

	return requestBody, nil
}

func (c *UserController) JSONResponse(w http.ResponseWriter, r *http.Request, result interface{}, responseCode int) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	body, err := json.Marshal(result)
	if err != nil {
		c.logger.Error(r.Context(), fmt.Errorf("Marshal json error %s", err.Error()))
		http.Error(w, err.Error(), http.StatusForbidden)
		return
	}
	w.WriteHeader(responseCode)
	_, err = w.Write(body)
	if err != nil {
		c.logger.Error(r.Context(), fmt.Errorf("response Writer Error %s", err.Error()))
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

}

func GetRouteParamFromCtx(ctx context.Context, key string) (string, error) {
	paramsInterface := ctx.Value(restServer.RequestParamsKey)
	if paramsInterface == nil {
		return "", ErrURLParamsIsEmpty
	}
	parsedParams, ok := paramsInterface.(map[string]string)
	if !ok {
		return "", ErrParseURLParams
	}

	val, ok := parsedParams[key]
	if !ok {
		return "", ErrParameterNotFoundByKey(key)
	}
	return val, nil
}

func GetStrParamFromCtx(ctx context.Context, key jwtservice.ContextKey) (string, error) {
	value := ctx.Value(key)
	if value == nil {
		return "", ErrParameterNotFoundByKey(string(key))
	}
	valueStr, ok := value.(string)
	if !ok {
		return "", ErrParseCtxParams
	}
	return valueStr, nil
}
