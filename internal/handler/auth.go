package handler

import (
	"net/http"

	"projectjwt/internal/service"

	"github.com/labstack/echo/v4"
)

type AuthHandler struct {
	auth *service.AuthService
}

func NewAuthHandler(auth *service.AuthService) *AuthHandler {
	return &AuthHandler{auth: auth}
}

type authReq struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

func (h *AuthHandler) Register(c echo.Context) error {
	var r authReq
	if err := c.Bind(&r); err != nil {
		return c.JSON(http.StatusBadRequest, "bad request")
	}

	id, err := h.auth.Register(c.Request().Context(), r.Email, r.Password)
	if err != nil {
		return c.JSON(http.StatusBadRequest, err.Error())
	}

	return c.JSON(http.StatusCreated, map[string]any{"id": id, "email": r.Email})
}

func (h *AuthHandler) Login(c echo.Context) error {
	var r authReq
	if err := c.Bind(&r); err != nil {
		return c.JSON(http.StatusBadRequest, "bad request")
	}

	token, err := h.auth.Login(c.Request().Context(), r.Email, r.Password)
	if err != nil {
		return c.JSON(http.StatusUnauthorized, "invalid credentials")
	}

	return c.JSON(http.StatusOK, map[string]string{"token": token})
}
