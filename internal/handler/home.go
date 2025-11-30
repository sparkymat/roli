package handler

import (
	"net/http"

	"github.com/labstack/echo/v4"
	"github.com/sparkymat/roli/internal/view"
)

func Home() echo.HandlerFunc {
	return func(c echo.Context) error {

		pageHTML := view.Home()
		document := view.Layout(pageHTML)

		return Render(c, http.StatusOK, document)
	}
}
