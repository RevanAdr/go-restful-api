package main

import (
	"fmt"
	"log"
	"net/http"
	"time"

	"github.com/RevanAdr/go-restful-api/internal/config"
	"github.com/RevanAdr/go-restful-api/internal/user"
)

func main() {
	gorm := config.NewGormConfig()
	repository := user.NewRepository(gorm)
	service := user.NewService(repository)
	handler := user.NewHandler(service)
	router := user.NewRouter(handler)

	server := &http.Server{
		Addr:              ":8080",
		Handler:           router.Routes(),
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       10 * time.Second,
		WriteTimeout:      15 * time.Second,
		IdleTimeout:       60 * time.Second,
	}

	fmt.Printf("Server listening on %s", ":8080")
	log.Fatal(server.ListenAndServe())
}
