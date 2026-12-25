import { apiRequest } from "@/lib/api-client";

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
