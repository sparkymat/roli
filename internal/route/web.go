package route

import (
	"github.com/labstack/echo/v4"
	"github.com/labstack/echo/v4/middleware"
	"github.com/sparkymat/roli/internal/auth"
	"github.com/sparkymat/roli/internal/config"
	"github.com/sparkymat/roli/internal/handler"
	"github.com/sparkymat/roli/internal/service/user"
)

func registerWebRoutes(app *echo.Group, cfg *config.Service, userService *user.Service) {
	webApp := app.Group("")

	webApp.Use(middleware.CSRFWithConfig(middleware.CSRFConfig{
		TokenLookup: "form:csrf",
	}))

	webApp.GET("/login", handler.Login(cfg, userService))
	webApp.POST("/login", handler.DoLogin(cfg, userService))

	if !cfg.DisableRegistration() {
		webApp.GET("/register", handler.Register(cfg, userService))
		webApp.POST("/register", handler.DoRegister(cfg, userService))
	}

	authenticatedWebApp := webApp.Group("")

	if cfg.ReverseProxyAuthentication() {
		authenticatedWebApp.Use(auth.ProxyAuthMiddleware(cfg, userService))
	} else {
		authenticatedWebApp.Use(auth.Middleware(cfg, userService))
	}

	authenticatedWebApp.GET("/", handler.Home())
}
