-- Initial database schema for SciFi Poll application

-- Table to store individual votes
CREATE TABLE IF NOT EXISTS votes (
    id SERIAL PRIMARY KEY,
    franchise VARCHAR(20) NOT NULL CHECK (franchise IN ('star_wars', 'star_trek')),
    voted_at TIMESTAMP DEFAULT NOW(),
    user_agent TEXT,
    ip_address INET
);

-- Table to store aggregated vote counts
CREATE TABLE IF NOT EXISTS vote_counts (
    franchise VARCHAR(20) PRIMARY KEY CHECK (franchise IN ('star_wars', 'star_trek')),
    count INTEGER DEFAULT 0 NOT NULL
);

-- Initialize vote counts
INSERT INTO vote_counts (franchise, count)
VALUES ('star_wars', 0), ('star_trek', 0)
ON CONFLICT (franchise) DO NOTHING;

-- Index for faster queries
CREATE INDEX IF NOT EXISTS idx_votes_voted_at ON votes(voted_at DESC);
CREATE INDEX IF NOT EXISTS idx_votes_franchise ON votes(franchise);

-- Function to update vote counts
CREATE OR REPLACE FUNCTION update_vote_count()
RETURNS TRIGGER AS $$
BEGIN
    UPDATE vote_counts
    SET count = count + 1
    WHERE franchise = NEW.franchise;
    RETURN NEW;
END;
$$ LANGUAGE plpgsql;

-- Trigger to automatically update counts when a vote is inserted
CREATE TRIGGER trigger_update_vote_count
    AFTER INSERT ON votes
    FOR EACH ROW
    EXECUTE FUNCTION update_vote_count();
