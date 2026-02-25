package main

import (
	"log"
	"net/http"
	"os"

	httpapi "github.com/felix/calculator/backend/internal/api/http"
	"github.com/felix/calculator/backend/internal/observability"
	"github.com/felix/calculator/backend/pkg/version"
)

func main() {
	logger := observability.NewLogger(os.Stdout)
	handler := httpapi.NewRouter(logger)

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	addr := ":" + port
	logger.Info("starting server", map[string]any{"addr": addr, "version": version.String()})
	if err := http.ListenAndServe(addr, handler); err != nil {
		log.Fatal(err)
	}
}
