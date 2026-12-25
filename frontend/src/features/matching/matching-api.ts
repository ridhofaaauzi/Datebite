import { apiRequest, getAccessToken } from "@/lib/api-client";

const API_BASE_URL =
  import.meta.env.VITE_API_BASE_URL ?? "http://localhost:8080/api/v1";

export interface MatchingResultItem {
  foodId: string;
  foodName: string;
  categoryName: string;
  description?: string;
  spiceLevel: number;
  budgetTier: number;
  estimatedMinPrice: number;
  estimatedMaxPrice: number;
  score: number;
  rank: number;
  matchedBoth: boolean;
  isFallback: boolean;
  isSelected: boolean;
}

export interface MatchingSession {
  id: string;
  roomId: string;
  initiatedBy: string;
  mode: "matching" | "terserah";
  budgetTier?: number;
  categoryId?: string;
  status: "in_progress" | "completed" | "cancelled";
  selectedFoodId?: string;
  message?: string;
  results: MatchingResultItem[];
  createdAt: string;
}

export interface TerserahResponse {
  sessionId: string;
  primary: MatchingResultItem | null;
  alternatives: MatchingResultItem[];
  message: string;
}

export interface AIRecommendResponse {
  prompt: string;
  aiEngine?: "gemini" | "local";
  interpretedConstraints: string[];
  summary: string;
  recommendations: MatchingResultItem[];
}

export interface VoteResult {
  matched: boolean;
  votesCount: number;
  needed: number;
  session: MatchingSession;
}

export async function startMatchingSession(payload: {
  budgetTier?: number;
  categoryId?: string;
}): Promise<MatchingSession> {
  const res = await apiRequest<{ session: MatchingSession }>(
    "/matching/sessions",
    {
      method: "POST",
      body: JSON.stringify(payload),
    }
  );
  return res.session;
}

export async function getMatchingSession(
  sessionId: string
): Promise<MatchingSession> {
  const res = await apiRequest<{ session: MatchingSession }>(
    `/matching/sessions/${sessionId}`
  );
  return res.session;
}

export async function selectMatchingFood(
  sessionId: string,
  foodId: string
): Promise<MatchingSession> {
  const res = await apiRequest<{ session: MatchingSession }>(
    `/matching/sessions/${sessionId}/select`,
    {
      method: "POST",
      body: JSON.stringify({ foodId }),
    }
  );
  return res.session;
}

export async function castCollaborativeVote(
  sessionId: string,
  foodId: string
): Promise<VoteResult> {
  return apiRequest<VoteResult>(`/matching/sessions/${sessionId}/vote`, {
    method: "POST",
    body: JSON.stringify({ foodId }),
  });
}

export async function runTerserahMode(payload: {
  budgetTier?: number;
  categoryId?: string;
  excludeFoodIds?: string[];
}): Promise<TerserahResponse> {
  return apiRequest<TerserahResponse>("/matching/terserah", {
    method: "POST",
    body: JSON.stringify(payload),
  });
}

export async function requestAIRecommendation(
  prompt: string
): Promise<AIRecommendResponse> {
  return apiRequest<AIRecommendResponse>("/matching/ai-recommend", {
    method: "POST",
    body: JSON.stringify({ prompt }),
  });
}

export function getRoomEventsUrl(): string | null {
  const token = getAccessToken();
  if (!token) return null;
  return `${API_BASE_URL}/matching/rooms/events?token=${encodeURIComponent(token)}`;
}
