package api

import (
	"fmt"
	"lambda-func/database"
	"lambda-func/types"
	"encoding/json"
	"net/http"

	"github.com/aws/aws-lambda-go/events"
)

type APIHandler struct {
	dbStore database.UserStore

}

func NewapiHandler(dbStore database.UserStore) APIHandler {
	
	return APIHandler{
		dbStore: dbStore,
	}
}

func (api APIHandler) RegisterUserHandler(request events.APIGatewayProxyRequest) (events.APIGatewayProxyResponse, error) {
	var registerUser types.RegesiterUser

	err := json.Unmarshal([]byte(request.Body), &registerUser)
	if err != nil {
		return events.APIGatewayProxyResponse{
			Body:       "Invalid Request",
			StatusCode: http.StatusBadRequest,
		}, err
	}

	if registerUser.Unsername == "" || registerUser.Password == "" {
		return events.APIGatewayProxyResponse{
			Body:       "Username and Password cannot be empty",
			StatusCode: http.StatusBadRequest,
		}, err
		}// or return an error if you want to enforce non-empty fields
 

	userExists, err := api.dbStore.DoesUserExist(registerUser.Unsername)
	if err != nil {
		return events.APIGatewayProxyResponse{
			Body:       "Internal Server Error",
			StatusCode: http.StatusInternalServerError,
		}, err
	}

	user, err := types.NewUser(registerUser)
	if err != nil {
		return events.APIGatewayProxyResponse{
			Body:       "Internal Server Error",
			StatusCode: http.StatusInternalServerError,
		}, fmt.Errorf("failed to create user: %w", err)
	}

	if userExists {
		return events.APIGatewayProxyResponse{
			Body:       "User already exists",
			StatusCode: http.StatusConflict,
		}, nil
	}

	err = api.dbStore.CreateUser(user)

	if err != nil {
		return events.APIGatewayProxyResponse{
			Body:       "Internal Server Error",
			StatusCode: http.StatusInternalServerError,
		}, fmt.Errorf("failed to create user: %w", err)
	}

	return events.APIGatewayProxyResponse{
		Body:       "User created successfully",
		StatusCode: http.StatusOK,
	}, nil

}

func (api APIHandler) LoginUser(request events.APIGatewayProxyRequest) (events.APIGatewayProxyResponse, error) {
	type LoginRequest struct {
		Username string `json:"username"`
		Password string `json:"password"`

	}

	var loginRequest LoginRequest
	err := json.Unmarshal([]byte(request.Body), &loginRequest)
	if err != nil {
		return events.APIGatewayProxyResponse{
			Body:       "Invalid Request",
			StatusCode: http.StatusBadRequest,
		}, err
	}

	user, err := api.dbStore.GetUser(loginRequest.Username)
	if err != nil {
		return events.APIGatewayProxyResponse{
			Body:       "Internal Server Error",
			StatusCode: http.StatusInternalServerError,
		}, fmt.Errorf("failed to get user: %w", err)
	}

	if !types.ValidatePassword(user.PasswordHash, loginRequest.Password) {
		return events.APIGatewayProxyResponse{
			Body:       "Invalid Credentials",
			StatusCode: http.StatusUnauthorized,
		}, nil
	}

	accessToken := types.GenerateJWT(user.Username)
	successMsg := fmt.Sprintf("{\"access_token\": \"%s\"}", accessToken)
	

	return events.APIGatewayProxyResponse{
		Body:       successMsg,
		StatusCode: http.StatusOK,
	}, nil
}