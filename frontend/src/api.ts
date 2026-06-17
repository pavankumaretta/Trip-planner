import type { Itinerary } from './types';

const API_BASE_URL = import.meta.env.VITE_API_BASE_URL ?? 'http://localhost:8080';

export async function createItinerary(input: {
  destination: string;
  days: number;
  interests: string[];
}): Promise<Itinerary> {
  const response = await fetch(`${API_BASE_URL}/api/itineraries`, {
    method: 'POST',
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify(input)
  });
  const payload = await response.json();
  if (!response.ok) {
    throw new Error(payload.error ?? 'Unable to generate itinerary');
  }
  return payload;
}

export async function getItinerary(id: string): Promise<Itinerary> {
  const response = await fetch(`${API_BASE_URL}/api/itineraries/${encodeURIComponent(id)}`);
  const payload = await response.json();
  if (!response.ok) {
    throw new Error(payload.error ?? 'Unable to retrieve itinerary');
  }
  return payload;
}
