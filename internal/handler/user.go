package handler

import (
	"net/http"

	"projectjwt/internal/repository"

	"github.com/labstack/echo/v4"
)

type UserHandler struct {
	repo *repository.UserRepo
}

func NewUserHandler(repo *repository.UserRepo) *UserHandler {
	return &UserHandler{repo: repo}
}

func (h *UserHandler) Me(c echo.Context) error {
	id := c.Get("userID").(int64)

	u, err := h.repo.GetByID(c.Request().Context(), id)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, "error")
	}

	return c.JSON(http.StatusOK, u)
}
