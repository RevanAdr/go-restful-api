package main

import (
	"fmt"
	"log"
	"net/http"
	"time"

	"github.com/RevanAdr/go-restful-api/internal/app"
)

func main() {
	router := app.Run()
	server := &http.Server{
		Addr:              ":8080",
		Handler:           router,
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       10 * time.Second,
		WriteTimeout:      15 * time.Second,
		IdleTimeout:       60 * time.Second,
	}

	fmt.Printf("Server listening on %s", ":8080")
	log.Fatal(server.ListenAndServe())
}
