package main

import (
	"log"
	"net/http"
	"os"
	"time"

	"github.com/gorilla/mux"
	"github.com/iconnary/claudecloud/backend/internal/database"
	"github.com/iconnary/claudecloud/backend/internal/handlers"
	"github.com/rs/cors"
)

func main() {
	// Get port from environment or default to 8080
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	// Initialize database connection
	db, err := database.NewDBFromEnv()
	if err != nil {
		log.Fatalf("Failed to connect to database: %v", err)
	}
	defer db.Close()

	// Initialize handlers
	h := handlers.NewHandler(db)

	// Setup router
	r := mux.NewRouter()

	// API routes
	api := r.PathPrefix("/api").Subrouter()
	api.HandleFunc("/votes", h.GetVotes).Methods("GET")
	api.HandleFunc("/vote", h.PostVote).Methods("POST")

	// Health check
	r.HandleFunc("/health", h.Health).Methods("GET")

	// CORS middleware
	c := cors.New(cors.Options{
		AllowedOrigins:   getAllowedOrigins(),
		AllowedMethods:   []string{"GET", "POST", "OPTIONS"},
		AllowedHeaders:   []string{"Content-Type", "Authorization"},
		AllowCredentials: true,
		MaxAge:           300,
	})

	handler := c.Handler(r)

	// Create server
	srv := &http.Server{
		Addr:         ":" + port,
		Handler:      handler,
		ReadTimeout:  15 * time.Second,
		WriteTimeout: 15 * time.Second,
		IdleTimeout:  60 * time.Second,
	}

	log.Printf("Server starting on port %s", port)
	if err := srv.ListenAndServe(); err != nil {
		log.Fatalf("Server failed to start: %v", err)
	}
}

func getAllowedOrigins() []string {
	// In production, specify exact origins
	origins := os.Getenv("ALLOWED_ORIGINS")
	if origins != "" {
		return []string{origins}
	}
	// For development, allow all origins
	return []string{"*"}
}
