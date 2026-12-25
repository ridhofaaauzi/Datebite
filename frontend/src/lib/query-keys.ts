export const queryKeys = {
  profile: ["profile"] as const,
  partnerRoom: ["partner-room", "current"] as const,
  foods: ["foods"] as const,
  preferences: ["preferences"] as const,
  matchingSession: (id: string) => ["matching", "session", id] as const,
  restaurants: (params: Record<string, string | number | undefined>) =>
    ["restaurants", params] as const,
  wishlists: ["wishlists"] as const,
  history: ["history"] as const,
};
