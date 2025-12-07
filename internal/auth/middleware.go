package auth

import (
	"context"
	"errors"
	"net/http"

	"github.com/labstack/echo/v4"
	"github.com/sparkymat/roli/internal/dbx"
)

type ConfigService interface {
	JWTSecret() string
	ProxyAuthNameHeader() string
	ProxyAuthUsernameHeader() string
}

type UserService interface {
	CreateUser(ctx context.Context, name string, email string, encryptedPassword string) (dbx.User, error)
	FetchUserByUsername(ctx context.Context, username string) (dbx.User, error)
}

const (
	UserKey = "user"
)

const (
	sessionName = "roli_session"
	tokenKey    = "auth_token"
)

var ErrTokenMissing = errors.New("token missing")

func Middleware(cfg ConfigService, userService UserService) echo.MiddlewareFunc {
	return func(next echo.HandlerFunc) echo.HandlerFunc {
		return func(c echo.Context) error {
			err := sessionAuth(c, cfg, userService)
			if err == nil {
				return next(c)
			}

			return c.Redirect(http.StatusSeeOther, "/login")
		}
	}
}

func APIMiddleware(cfg ConfigService, userService UserService) echo.MiddlewareFunc {
	return func(next echo.HandlerFunc) echo.HandlerFunc {
		return func(c echo.Context) error {
			err := sessionAuth(c, cfg, userService)
			if err == nil {
				return next(c)
			}

			return c.Redirect(http.StatusSeeOther, "/login")
		}
	}
}

func sessionAuth(c echo.Context, cfg ConfigService, userService UserService) error {
	username, err := LoadUsernameFromSession(cfg, c)
	if err != nil {
		return err
	}

	user, err := userService.FetchUserByUsername(c.Request().Context(), username)
	if err != nil {
		return err //nolint:wrapcheck
	}

	c.Set(UserKey, user)

	return nil
}
