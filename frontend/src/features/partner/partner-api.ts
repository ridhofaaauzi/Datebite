import { apiRequest } from "@/lib/api-client";
import type { PartnerRoom } from "@/types/api";

export async function fetchCurrentRoom(): Promise<PartnerRoom | null> {
  const res = await apiRequest<{ room: PartnerRoom | null }>(
    "/partner-rooms/current"
  );
  return res.room;
}

export async function createPartnerRoom(name: string): Promise<PartnerRoom> {
  const res = await apiRequest<{ room: PartnerRoom }>("/partner-rooms", {
    method: "POST",
    body: JSON.stringify({ name }),
  });
  return res.room;
}

export async function joinPartnerRoom(
  inviteCode: string
): Promise<PartnerRoom> {
  const res = await apiRequest<{ room: PartnerRoom }>("/partner-rooms/join", {
    method: "POST",
    body: JSON.stringify({ inviteCode }),
  });
  return res.room;
}

export async function leavePartnerRoom(roomID: string): Promise<void> {
  await apiRequest<void>(`/partner-rooms/${roomID}/leave`, {
    method: "POST",
  });
}
