package main

import (
	"fmt"
	"log"
	"net/http"
	"os"

	"cashflow-go/internal/app/handlers"
	"cashflow-go/internal/app/middleware"
	"cashflow-go/internal/app/store"
)

func main() {
	// Initialize database store
	s, err := store.NewSQLStore("./db/cashflow.db")
	if err != nil {
		log.Fatalf("could not connect to database: %v", err)
	}
	defer s.Close()

	// Get port from environment or use default
	port := os.Getenv("PORT")
	if port == "" {
		port = "5000"
	}

	// Create server and wrap with logger middleware
	server := handlers.NewServer(s)
	loggedServer := middleware.Logger(server)

	addr := fmt.Sprintf(":%v", port)
	fmt.Printf("🚀 CashFlow Server running on http://localhost:%v\n", port)

	if err := http.ListenAndServe(addr, loggedServer); err != nil {
		log.Fatalf("could not listen on port %v: %v", port, err)
	}
}
// Performance optimizations
// Performance optimizations
// Optimization
// Optimization
