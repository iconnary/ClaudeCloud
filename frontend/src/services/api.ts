import axios from 'axios';
import type { VoteResponse, VoteRequest, HealthResponse, Franchise } from '../types';

const API_BASE_URL = import.meta.env.VITE_API_URL || '/api';

const api = axios.create({
  baseURL: API_BASE_URL,
  headers: {
    'Content-Type': 'application/json',
  },
});

export const getVotes = async (): Promise<VoteResponse> => {
  const response = await api.get<VoteResponse>('/votes');
  return response.data;
};

export const submitVote = async (franchise: Franchise): Promise<VoteResponse> => {
  const request: VoteRequest = { franchise };
  const response = await api.post<VoteResponse>('/vote', request);
  return response.data;
};

export const checkHealth = async (): Promise<HealthResponse> => {
  const response = await api.get<HealthResponse>('/health');
  return response.data;
};

export default api;
