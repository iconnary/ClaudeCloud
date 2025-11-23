import React from 'react';
import type { VoteResponse } from '../types';

interface VoteResultsProps {
  votes: VoteResponse;
}

const VoteResults: React.FC<VoteResultsProps> = ({ votes }) => {
  const total = votes.star_wars + votes.star_trek;
  const starWarsPercentage = total > 0 ? (votes.star_wars / total) * 100 : 50;
  const starTrekPercentage = total > 0 ? (votes.star_trek / total) * 100 : 50;

  return (
    <div className="vote-results">
      <h2>Current Results</h2>
      <div className="result-item">
        <div className="result-header">
          <span className="franchise-name">Star Wars</span>
          <span className="vote-count">{votes.star_wars} votes ({starWarsPercentage.toFixed(1)}%)</span>
        </div>
        <div className="progress-bar">
          <div
            className="progress-fill star-wars"
            style={{ width: `${starWarsPercentage}%` }}
          />
        </div>
      </div>
      <div className="result-item">
        <div className="result-header">
          <span className="franchise-name">Star Trek</span>
          <span className="vote-count">{votes.star_trek} votes ({starTrekPercentage.toFixed(1)}%)</span>
        </div>
        <div className="progress-bar">
          <div
            className="progress-fill star-trek"
            style={{ width: `${starTrekPercentage}%` }}
          />
        </div>
      </div>
      <div className="total-votes">
        Total Votes: {total}
      </div>
    </div>
  );
};

export default VoteResults;
