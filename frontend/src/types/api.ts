export interface ApiErrorPayload {
  error: {
    code: string;
    message: string;
    fields?: Record<string, string>;
  };
}

export interface User {
  id: string;
  email: string;
  fullName: string;
  avatarUrl?: string;
  spiceTolerance: 0 | 1 | 2 | 3;
}

export interface PartnerMember {
  userId: string;
  fullName: string;
  role: "owner" | "member";
  joinedAt: string;
}

export interface PartnerRoom {
  id: string;
  name: string;
  inviteCode: string;
  createdBy: string;
  status: "active" | "archived";
  maxMembers: number;
  members: PartnerMember[];
  createdAt: string;
}

export interface FoodCategory {
  id: string;
  slug: string;
  name: string;
  icon?: string;
}

export interface FoodItem {
  id: string;
  categoryId: string;
  categoryName: string;
  slug: string;
  name: string;
  description?: string;
  spiceLevel: 0 | 1 | 2 | 3;
  budgetTier: 1 | 2 | 3 | 4;
  estimatedMinPrice: number;
  estimatedMaxPrice: number;
}

export type PreferenceLevel = "like" | "dislike" | "neutral";

export interface UserFoodPreference {
  foodId: string;
  preference: PreferenceLevel;
}

export interface UserPreferences {
  spiceTolerance: 0 | 1 | 2 | 3;
  items: UserFoodPreference[];
}

export interface Restaurant {
  id: string;
  name: string;
  address: string;
  latitude: number;
  longitude: number;
  budgetTier: 1 | 2 | 3 | 4;
  priceRangeLabel?: string;
  rating?: number;
  distanceKm?: number;
  googleMapsUrl?: string;
}
