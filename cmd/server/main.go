package main

import (
	"fmt"
	"log"
	"net/http"
	"os"

	"github.com/danielgtaylor/huma/v2"
	"github.com/danielgtaylor/huma/v2/adapters/humachi"
	"github.com/eveleighoj/houseplant-api/internal/tides"
	"github.com/go-chi/chi/v5"
	"github.com/joho/godotenv"
)

func main() {
	godotenv.Load()

	apiKey := os.Getenv("UKHO_API_KEY")
	if apiKey == "" {
		log.Fatal("UKHO_API_KEY is not set")
	}

	router := chi.NewMux()
	api := humachi.New(router, huma.DefaultConfig("Windsurf API", "1.0.0"))

	tides.RegisterRoutes(api, apiKey)

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	fmt.Printf("Server running on http://localhost:%s\n", port)
	fmt.Printf("API docs at  http://localhost:%s/docs\n", port)
	if err := http.ListenAndServe(":"+port, router); err != nil {
		log.Fatal(err)
	}
}
