package main

import (
	"context"
	"os"

	"projectjwt/internal/handler"
	"projectjwt/internal/middleware"
	"projectjwt/internal/repository"
	"projectjwt/internal/service"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/labstack/echo/v4"
)

func main() {
	db, err := pgxpool.New(context.Background(), os.Getenv("DATABASE_URL"))
	if err != nil {
		panic(err)
	}
	defer db.Close()

	repo := repository.NewUserRepo(db)
	authService := service.NewAuthService(repo)

	authHandler := handler.NewAuthHandler(authService)
	userHandler := handler.NewUserHandler(repo)

	e := echo.New()

	api := e.Group("/api")

	api.POST("/auth/register", authHandler.Register)
	api.POST("/auth/login", authHandler.Login)

	api.GET("/users/me", userHandler.Me, middleware.AuthMiddleware(authService))

	e.Logger.Fatal(e.Start(":8080"))
}
