export interface VoteResponse {
  star_wars: number;
  star_trek: number;
}

export interface VoteRequest {
  franchise: 'star_wars' | 'star_trek';
}

export type Franchise = 'star_wars' | 'star_trek';

export interface HealthResponse {
  status: string;
  database: string;
}
