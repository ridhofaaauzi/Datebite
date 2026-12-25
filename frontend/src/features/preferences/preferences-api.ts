import { apiRequest } from "@/lib/api-client";
import type {
  FoodCategory,
  FoodItem,
  UserFoodPreference,
  UserPreferences,
} from "@/types/api";

export interface FoodCatalogResponse {
  categories: FoodCategory[];
  foods: FoodItem[];
}

export async function fetchFoodCatalog(): Promise<FoodCatalogResponse> {
  return apiRequest<FoodCatalogResponse>("/foods");
}

export async function fetchUserPreferences(): Promise<UserPreferences> {
  return apiRequest<UserPreferences>("/preferences");
}

export async function saveUserPreferences(payload: {
  spiceTolerance: 0 | 1 | 2 | 3;
  items: UserFoodPreference[];
}): Promise<UserPreferences> {
  return apiRequest<UserPreferences>("/preferences", {
    method: "PUT",
    body: JSON.stringify(payload),
  });
}
