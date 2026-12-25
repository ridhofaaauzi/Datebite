import { apiRequest } from "@/lib/api-client";

export interface VisitHistory {
  id: string;
  roomId: string;
  restaurantId?: string;
  restaurantName?: string;
  address?: string;
  foodId?: string;
  foodName?: string;
  notes?: string;
  visitedAt: string;
}

export interface SessionHistory {
  id: string;
  mode: "matching" | "terserah";
  status: string;
  selectedFoodName?: string;
  categoryName?: string;
  createdAt: string;
}

export interface CategoryStat {
  categoryName: string;
  count: number;
}

export interface HistoryOverview {
  visits: VisitHistory[];
  sessions: SessionHistory[];
  topCategories: CategoryStat[];
}

export async function fetchHistoryOverview(): Promise<HistoryOverview> {
  return apiRequest<HistoryOverview>("/history");
}

export async function recordVisit(payload: {
  restaurantId?: string;
  foodId?: string;
  sessionId?: string;
  notes?: string;
}): Promise<VisitHistory> {
  const res = await apiRequest<{ visit: VisitHistory }>("/history", {
    method: "POST",
    body: JSON.stringify(payload),
  });
  return res.visit;
}
