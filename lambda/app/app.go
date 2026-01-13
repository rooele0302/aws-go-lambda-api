package app

import (
	"lambda-func/api"
	"lambda-func/database"
)

type App struct {
	APIHandler api.APIHandler
}

func NewApp() App {
	// Initialize the database client
	db := database.NewDynamoDBClient()

	apiHandler := api.NewapiHandler(db)

	return App{
		APIHandler: apiHandler,
	}


}