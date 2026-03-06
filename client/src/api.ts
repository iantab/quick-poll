export class ApiError extends Error {
  status: number;
  constructor(message: string, status: number) {
    super(message);
    this.status = status;
  }
}

export interface OptionResponse {
  id: number;
  text: string;
  position: number;
}

export interface PollResponse {
  slug: string;
  question: string;
  options: OptionResponse[];
  created_at: string;
}

export interface OptionResultResponse {
  id: number;
  text: string;
  vote_count: number;
  position: number;
}

export interface ResultsResponse {
  slug: string;
  question: string;
  options: OptionResultResponse[];
  total_votes: number;
}

async function request<T>(url: string, init?: RequestInit): Promise<T> {
  const res = await fetch(url, init);
  if (!res.ok) {
    const body = await res.json().catch(() => ({ error: res.statusText }));
    throw new ApiError(body.error ?? res.statusText, res.status);
  }
  return res.json() as Promise<T>;
}

export function createPoll(question: string, options: string[]) {
  return request<PollResponse>("/api/polls", {
    method: "POST",
    headers: { "Content-Type": "application/json" },
    body: JSON.stringify({ question, options }),
  });
}

export function getPoll(slug: string) {
  return request<PollResponse>(`/api/polls/${slug}`);
}

export function castVote(slug: string, optionId: number) {
  return request<{ status: string }>(`/api/polls/${slug}/vote`, {
    method: "POST",
    headers: { "Content-Type": "application/json" },
    body: JSON.stringify({ option_id: optionId }),
  });
}

export function getResults(slug: string) {
  return request<ResultsResponse>(`/api/polls/${slug}/results`);
}
