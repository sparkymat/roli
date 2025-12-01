package handler

import (
	"net/http"

	"github.com/labstack/echo/v4"
	"github.com/sparkymat/roli/internal/view"
)

func Home() echo.HandlerFunc {
	return func(c echo.Context) error {
		token := getCSRFToken(c)

		pageHTML := view.Home()
		document := view.BasicLayout(token, pageHTML)

		return Render(c, http.StatusOK, document)
	}
}
