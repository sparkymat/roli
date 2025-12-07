package auth

import (
	"errors"
	"net/http"
	"strings"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/labstack/echo/v4"
	"golang.org/x/crypto/bcrypt"
)

const defaultBcryptCost = 10

func ProxyAuthMiddleware(cfg ConfigService, userService UserService) echo.MiddlewareFunc {
	return func(next echo.HandlerFunc) echo.HandlerFunc {
		return func(c echo.Context) error {
			name := c.Request().Header.Get(cfg.ProxyAuthNameHeader())

			username := c.Request().Header.Get(cfg.ProxyAuthUsernameHeader())
			if username == "" {
				return c.String(http.StatusUnauthorized, "user header missing")
			}

			user, err := userService.FetchUserByUsername(c.Request().Context(), username)
			if err == nil {
				c.Set(UserKey, user)

				return next(c)
			}

			if !errors.Is(err, pgx.ErrNoRows) {
				return c.String(http.StatusUnauthorized, "failed to fetch user")
			}

			password := strings.ReplaceAll(uuid.New().String(), "-", "")

			encryptedPasswordBytes, err := bcrypt.GenerateFromPassword([]byte(password), defaultBcryptCost)
			if err != nil {
				return c.String(http.StatusUnauthorized, "failed to generate password")
			}

			user, err = userService.CreateUser(c.Request().Context(), name, username, string(encryptedPasswordBytes))
			if err != nil {
				return c.String(http.StatusUnauthorized, "failed to add new user")
			}

			c.Set(UserKey, user)

			return next(c)
		}
	}
}
