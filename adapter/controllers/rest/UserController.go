package userRest

import (
	"bytes"
	"context"
	"encoding/json"
	userRestRequest "example_project/adapter/controllers/rest/request"
	"example_project/adapter/controllers/rest/serializer"
	usecaseInterface "example_project/boundary/domain/usecase"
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

func (c *UserController) CreateUser(w http.ResponseWriter, r *http.Request) {
	requestData := &userRestRequest.CreateUserRequest{}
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

	createdUser, err := c.userUseCase.Create(r.Context(), requestData.GetCreateUserDto())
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

func (c *UserController) GetUserByID(w http.ResponseWriter, r *http.Request) {
	userID, err := GetRouteParamFromCtx(r.Context(), "userID")
	if err != nil {
		http.Error(w, err.Error(), http.StatusForbidden)
		return
	}

	createdUser, err := c.userUseCase.GetUserByID(r.Context(), userID)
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
