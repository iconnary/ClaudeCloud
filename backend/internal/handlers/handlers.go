package handlers

import (
	"encoding/json"
	"log"
	"net/http"

	"github.com/iconnary/claudecloud/backend/internal/database"
	"github.com/iconnary/claudecloud/backend/internal/models"
)

// Handler holds dependencies for HTTP handlers
type Handler struct {
	DB *database.DB
}

// NewHandler creates a new handler with dependencies
func NewHandler(db *database.DB) *Handler {
	return &Handler{DB: db}
}

// GetVotes handles GET /api/votes
func (h *Handler) GetVotes(w http.ResponseWriter, r *http.Request) {
	votes, err := h.DB.GetVoteCounts()
	if err != nil {
		log.Printf("Error getting votes: %v", err)
		http.Error(w, "Internal server error", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(votes)
}

// PostVote handles POST /api/vote
func (h *Handler) PostVote(w http.ResponseWriter, r *http.Request) {
	var req models.VoteRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	// Validate franchise
	if req.Franchise != "star_wars" && req.Franchise != "star_trek" {
		http.Error(w, "Invalid franchise: must be 'star_wars' or 'star_trek'", http.StatusBadRequest)
		return
	}

	// Extract user agent and IP address
	userAgent := r.Header.Get("User-Agent")
	ipAddress := r.RemoteAddr

	// Record the vote
	if err := h.DB.RecordVote(req.Franchise, userAgent, ipAddress); err != nil {
		log.Printf("Error recording vote: %v", err)
		http.Error(w, "Internal server error", http.StatusInternalServerError)
		return
	}

	// Return updated counts
	votes, err := h.DB.GetVoteCounts()
	if err != nil {
		log.Printf("Error getting updated votes: %v", err)
		http.Error(w, "Internal server error", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(votes)
}

// Health handles GET /health
func (h *Handler) Health(w http.ResponseWriter, r *http.Request) {
	response := models.HealthResponse{
		Status:   "healthy",
		Database: "connected",
	}

	// Check database connection
	if err := h.DB.HealthCheck(); err != nil {
		log.Printf("Database health check failed: %v", err)
		response.Database = "disconnected"
		w.WriteHeader(http.StatusServiceUnavailable)
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(response)
}
