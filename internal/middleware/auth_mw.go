package middleware

import (
	"net/http"
	"strings"

	"projectjwt/internal/service"

	"github.com/labstack/echo/v4"
)

func AuthMiddleware(auth *service.AuthService) echo.MiddlewareFunc {
	return func(next echo.HandlerFunc) echo.HandlerFunc {
		return func(c echo.Context) error {
			h := c.Request().Header.Get("Authorization")
			if !strings.HasPrefix(h, "Bearer ") {
				return c.JSON(http.StatusUnauthorized, "unauthorized")
			}

			token := strings.TrimPrefix(h, "Bearer ")
			userID, err := auth.ParseToken(token)
			if err != nil {
				return c.JSON(http.StatusUnauthorized, "invalid token")
			}

			c.Set("userID", userID)
			return next(c)
		}
	}
}
