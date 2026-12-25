import { apiRequest } from "@/lib/api-client";
import type { Restaurant } from "@/types/api";

export interface RestaurantSearchParams {
  food?: string;
  budget?: number;
  lat?: number;
  lng?: number;
}

export interface RestaurantSearchResponse {
  restaurants: Array<Restaurant & { foodTags?: string[] }>;
  source: string;
  fallbackUsed: boolean;
}

export async function searchRestaurants(
  params: RestaurantSearchParams
): Promise<RestaurantSearchResponse> {
  const qs = new URLSearchParams();
  if (params.food?.trim()) qs.set("food", params.food.trim());
  if (params.budget) qs.set("budget", String(params.budget));
  if (params.lat !== undefined && params.lng !== undefined) {
    qs.set("lat", String(params.lat));
    qs.set("lng", String(params.lng));
  }
  const suffix = qs.toString() ? `?${qs.toString()}` : "";
  return apiRequest<RestaurantSearchResponse>(`/restaurants${suffix}`);
}
