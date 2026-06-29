package main

import (
	"errors"
	"log"
	"net/http"
	"os"
	"time"

	"github.com/allanflavio/rinha-de-backend-2026-go/internal/bootstrapapi"
)

func main() {
	port := os.Getenv("PORT")
	if port == "" {
		port = "9999"
	}

	server := &http.Server{
		Addr:              ":" + port,
		Handler:           bootstrapapi.NewHandler(),
		ReadHeaderTimeout: 2 * time.Second,
		IdleTimeout:       30 * time.Second,
	}

	log.Printf("starting bootstrap HTTP server on :%s", port)

	err := server.ListenAndServe()
	if err != nil && !errors.Is(err, http.ErrServerClosed) {
		log.Fatal(err)
	}
}
