export type Suggestion = {
  text: string;
  score: number;
  frequency: number;
  last_seen: string;
  url: string;
};

export type SuggestResponse = {
  query: string;
  count: number;
  suggestions: Suggestion[];
};

const API_BASE_URL = import.meta.env.VITE_API_BASE_URL ?? 'http://localhost:8080';

export async function fetchSuggestions(query: string, signal?: AbortSignal): Promise<Suggestion[]> {
  const url = new URL('/api/suggest', API_BASE_URL);
  url.searchParams.set('q', query);
  url.searchParams.set('limit', '8');

  const response = await fetch(url.toString(), { signal });
  if (!response.ok) {
    throw new Error(`request failed: ${response.status}`);
  }

  const payload = (await response.json()) as SuggestResponse;
  return payload.suggestions;
}
