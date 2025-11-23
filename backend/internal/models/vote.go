package models

import "time"

// Vote represents a single vote record
type Vote struct {
	ID        int       `json:"id"`
	Franchise string    `json:"franchise"`
	VotedAt   time.Time `json:"voted_at"`
	UserAgent string    `json:"user_agent,omitempty"`
	IPAddress string    `json:"ip_address,omitempty"`
}

// VoteCount represents aggregated vote counts
type VoteCount struct {
	Franchise string `json:"franchise"`
	Count     int    `json:"count"`
}

// VoteRequest represents the incoming vote request
type VoteRequest struct {
	Franchise string `json:"franchise"`
}

// VoteResponse represents the vote counts response
type VoteResponse struct {
	StarWars  int `json:"star_wars"`
	StarTrek  int `json:"star_trek"`
}

// HealthResponse represents the health check response
type HealthResponse struct {
	Status   string `json:"status"`
	Database string `json:"database"`
}
