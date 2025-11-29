package main

import (
    "log"
    "go-worker/internal/delivery/http"
)

func main() {
    srv := http.NewServer(":8080")
    log.Println("Starting server on :8080")
    if err := srv.ListenAndServe(); err != nil {
        log.Fatalf("server error: %v", err)
    }
}