package route

import (
	"github.com/labstack/echo/v4"
	"github.com/sparkymat/roli/internal/handler"
)

func registerWebRoutes(app *echo.Group) {
	webApp := app.Group("")

	authenticatedWebApp := webApp.Group("")

	authenticatedWebApp.GET("/", handler.Home())
}
