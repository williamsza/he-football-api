package main

import (
    "log"
    "net/http"
    "github.com/gorilla/mux"
    "football-api/internal/adapters/transport/http/router"
    "football-api/internal/config"
)

func main() {
    // Load configuration
    cfg, err := config.LoadConfig()
    if err != nil {
        log.Fatalf("could not load config: %v", err)
    }

    // Initialize router
    r := mux.NewRouter()
    router.SetupRoutes(r)

    // Start HTTP server
    log.Printf("Starting server on port %s", cfg.ServerPort)
    if err := http.ListenAndServe(":"+cfg.ServerPort, r); err != nil {
        log.Fatalf("could not start server: %v", err)
    }
}