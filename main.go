package main

import (
	"test-back-go/config"
	"test-back-go/routes"

	"github.com/labstack/echo/v4"
)

func main() {
	config.ConnectDB()

	e := echo.New()

	// Register routes
	routes.RegisterRoutes(e)

	e.Logger.Fatal(e.Start(":8080"))
}
