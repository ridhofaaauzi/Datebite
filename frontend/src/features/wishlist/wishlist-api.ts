import { apiRequest } from "@/lib/api-client";

export interface WishlistItem {
  id: string;
  userId: string;
  addedByName: string;
  roomId?: string;
  isShared: boolean;
  restaurantId: string;
  restaurantName: string;
  address: string;
  priceRangeLabel?: string;
  rating?: number;
  googleMapsUrl: string;
  notes?: string;
  createdAt: string;
}

export async function fetchWishlists(
  scope: "all" | "personal" | "shared" = "all"
): Promise<WishlistItem[]> {
  const res = await apiRequest<{ wishlists: WishlistItem[] }>(
    `/wishlists?scope=${scope}`
  );
  return res.wishlists;
}

export async function addToWishlist(payload: {
  restaurantId: string;
  shared: boolean;
  notes?: string;
}): Promise<WishlistItem> {
  const res = await apiRequest<{ wishlist: WishlistItem }>("/wishlists", {
    method: "POST",
    body: JSON.stringify(payload),
  });
  return res.wishlist;
}

export async function removeWishlist(wishlistId: string): Promise<void> {
  await apiRequest<void>(`/wishlists/${wishlistId}`, {
    method: "DELETE",
  });
}
