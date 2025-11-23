import React from 'react';
import type { Franchise } from '../types';

interface VoteButtonProps {
  franchise: Franchise;
  onVote: (franchise: Franchise) => void;
  disabled: boolean;
}

const franchiseNames: Record<Franchise, string> = {
  star_wars: 'Star Wars',
  star_trek: 'Star Trek',
};

const VoteButton: React.FC<VoteButtonProps> = ({ franchise, onVote, disabled }) => {
  const handleClick = () => {
    onVote(franchise);
  };

  return (
    <button
      onClick={handleClick}
      disabled={disabled}
      className={`vote-button ${franchise}`}
    >
      Vote for {franchiseNames[franchise]}
    </button>
  );
};

export default VoteButton;
