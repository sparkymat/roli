package main

import (
	"github.com/labstack/echo/v4"
	"github.com/sparkymat/roli/internal/handler"
)

func main() {
	e := echo.New()

	e.GET("/", handler.Home())

	e.Logger.Fatal(e.Start(":8080"))
}
