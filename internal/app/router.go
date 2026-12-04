package app

import (
	"os"

	"github.com/RevanAdr/go-restful-api/internal/config"
	"github.com/RevanAdr/go-restful-api/internal/tasks"
	"github.com/RevanAdr/go-restful-api/internal/user"
	"github.com/go-chi/chi/v5"
	"github.com/joho/godotenv"
)

func Run() *chi.Mux {
	if err := godotenv.Load(".env"); err != nil {
		panic(err)
	}

	jwt := os.Getenv("JWT_KEY")
	token := []byte(jwt)

	config := config.NewGormConfig()

	userRepo := user.NewRepository(config)
	userService := user.NewService(userRepo, &token)
	userHandler := user.NewHandler(userService)

	taskRepo := tasks.NewRepository(config)
	taskService := tasks.NewService(taskRepo)
	taskHandler := tasks.NewHandler(taskService, token)

	r := chi.NewMux()
	r.Post("/users/register", userHandler.Register)
	r.Post("/users/login", userHandler.Login)

	r.Get("/tasks", taskHandler.List)
	r.Post("/tasks/create", taskHandler.Create)

	return r
}
