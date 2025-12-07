package handler

import (
	"context"
	"fmt"

	"github.com/a-h/templ"
	"github.com/labstack/echo/v4"
	"github.com/labstack/echo/v4/middleware"
	"github.com/sparkymat/roli/internal/dbx"
)

type ConfigService interface {
	DisableRegistration() bool
	JWTSecret() string
	ProxyAuthUsernameHeader() string
	ProxyAuthNameHeader() string
}

type UserService interface {
	CreateUser(ctx context.Context, name string, username string, encryptedPassword string) (dbx.User, error)
	FetchUserByUsername(ctx context.Context, username string) (dbx.User, error)
}

func getCSRFToken(c echo.Context) string {
	csrfTokenVal := c.Get(middleware.DefaultCSRFConfig.ContextKey)
	if csrfTokenVal == nil {
		return ""
	}

	csrfToken, ok := csrfTokenVal.(string)
	if !ok {
		return ""
	}

	return csrfToken
}

func Render(c echo.Context, statusCode int, t templ.Component) error {
	buf := templ.GetBuffer()
	defer templ.ReleaseBuffer(buf)

	if err := t.Render(c.Request().Context(), buf); err != nil {
		return fmt.Errorf("failed to render response: %w", err)
	}

	return c.HTML(statusCode, buf.String()) //nolint:wrapcheck
}
