import React, { useState, useEffect } from 'react';
import VoteButton from './components/VoteButton';
import VoteResults from './components/VoteResults';
import { getVotes, submitVote } from './services/api';
import type { VoteResponse, Franchise } from './types';
import './App.css';

const App: React.FC = () => {
  const [votes, setVotes] = useState<VoteResponse>({ star_wars: 0, star_trek: 0 });
  const [loading, setLoading] = useState(false);
  const [error, setError] = useState<string | null>(null);
  const [hasVoted, setHasVoted] = useState(false);

  useEffect(() => {
    loadVotes();
    // Poll for updates every 5 seconds
    const interval = setInterval(loadVotes, 5000);
    return () => clearInterval(interval);
  }, []);

  const loadVotes = async () => {
    try {
      const data = await getVotes();
      setVotes(data);
      setError(null);
    } catch (err) {
      console.error('Error loading votes:', err);
      setError('Failed to load votes');
    }
  };

  const handleVote = async (franchise: Franchise) => {
    setLoading(true);
    setError(null);

    try {
      const data = await submitVote(franchise);
      setVotes(data);
      setHasVoted(true);
      setTimeout(() => setHasVoted(false), 3000);
    } catch (err) {
      console.error('Error submitting vote:', err);
      setError('Failed to submit vote');
    } finally {
      setLoading(false);
    }
  };

  return (
    <div className="app">
      <header className="app-header">
        <h1>SciFi Movie Franchise Poll</h1>
        <p>Which is the better franchise?</p>
      </header>

      <main className="app-main">
        {error && <div className="error-message">{error}</div>}

        {hasVoted && (
          <div className="success-message">
            Thank you for voting! 🎉
          </div>
        )}

        <div className="vote-buttons">
          <VoteButton
            franchise="star_wars"
            onVote={handleVote}
            disabled={loading}
          />
          <VoteButton
            franchise="star_trek"
            onVote={handleVote}
            disabled={loading}
          />
        </div>

        <VoteResults votes={votes} />
      </main>

      <footer className="app-footer">
        <p>Powered by Cloud Run • React • Go • PostgreSQL</p>
      </footer>
    </div>
  );
};

export default App;
