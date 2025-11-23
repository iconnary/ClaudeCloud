package database

import (
	"context"
	"fmt"
	"time"

	"github.com/iconnary/claudecloud/backend/internal/models"
)

// GetVoteCounts retrieves current vote counts for all franchises
func (db *DB) GetVoteCounts() (*models.VoteResponse, error) {
	ctx, cancel := newContext(5 * time.Second)
	defer cancel()

	query := `
		SELECT franchise, count
		FROM vote_counts
		ORDER BY franchise
	`

	rows, err := db.QueryContext(ctx, query)
	if err != nil {
		return nil, fmt.Errorf("error querying vote counts: %w", err)
	}
	defer rows.Close()

	response := &models.VoteResponse{}
	for rows.Next() {
		var franchise string
		var count int
		if err := rows.Scan(&franchise, &count); err != nil {
			return nil, fmt.Errorf("error scanning row: %w", err)
		}

		switch franchise {
		case "star_wars":
			response.StarWars = count
		case "star_trek":
			response.StarTrek = count
		}
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("error iterating rows: %w", err)
	}

	return response, nil
}

// RecordVote inserts a new vote into the database
func (db *DB) RecordVote(franchise, userAgent, ipAddress string) error {
	// Validate franchise
	if franchise != "star_wars" && franchise != "star_trek" {
		return fmt.Errorf("invalid franchise: must be 'star_wars' or 'star_trek'")
	}

	ctx, cancel := newContext(5 * time.Second)
	defer cancel()

	query := `
		INSERT INTO votes (franchise, user_agent, ip_address)
		VALUES ($1, $2, $3)
	`

	_, err := db.ExecContext(ctx, query, franchise, userAgent, ipAddress)
	if err != nil {
		return fmt.Errorf("error recording vote: %w", err)
	}

	return nil
}

// GetRecentVotes retrieves the most recent votes
func (db *DB) GetRecentVotes(limit int) ([]models.Vote, error) {
	ctx, cancel := newContext(5 * time.Second)
	defer cancel()

	query := `
		SELECT id, franchise, voted_at
		FROM votes
		ORDER BY voted_at DESC
		LIMIT $1
	`

	rows, err := db.QueryContext(ctx, query, limit)
	if err != nil {
		return nil, fmt.Errorf("error querying recent votes: %w", err)
	}
	defer rows.Close()

	var votes []models.Vote
	for rows.Next() {
		var vote models.Vote
		if err := rows.Scan(&vote.ID, &vote.Franchise, &vote.VotedAt); err != nil {
			return nil, fmt.Errorf("error scanning vote: %w", err)
		}
		votes = append(votes, vote)
	}

	return votes, nil
}

func newContext(timeout time.Duration) (context.Context, context.CancelFunc) {
	return context.WithTimeout(context.Background(), timeout)
}
