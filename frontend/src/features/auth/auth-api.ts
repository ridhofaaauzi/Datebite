import {
  apiRequest,
  refreshAccessToken,
  setAccessToken,
  type AuthResponse,
} from "@/lib/api-client";
import type { User } from "@/types/api";

export interface RegisterPayload {
  fullName: string;
  email: string;
  password: string;
}

export interface LoginPayload {
  email: string;
  password: string;
}

export interface UpdateProfilePayload {
  fullName: string;
  avatarUrl?: string | null;
  spiceTolerance: 0 | 1 | 2 | 3;
}

export async function registerUser(
  payload: RegisterPayload
): Promise<AuthResponse> {
  const res = await apiRequest<AuthResponse>("/auth/register", {
    method: "POST",
    body: JSON.stringify(payload),
    skipAuthRefresh: true,
  });
  setAccessToken(res.accessToken);
  return res;
}

export async function loginUser(payload: LoginPayload): Promise<AuthResponse> {
  const res = await apiRequest<AuthResponse>("/auth/login", {
    method: "POST",
    body: JSON.stringify(payload),
    skipAuthRefresh: true,
  });
  setAccessToken(res.accessToken);
  return res;
}

export async function logoutUser(): Promise<void> {
  try {
    await apiRequest<void>("/auth/logout", {
      method: "POST",
      skipAuthRefresh: true,
    });
  } finally {
    setAccessToken(null);
  }
}

export async function restoreSession(): Promise<AuthResponse | null> {
  return refreshAccessToken();
}

export async function fetchProfile(): Promise<{ user: User }> {
  return apiRequest<{ user: User }>("/profile");
}

export async function updateProfile(
  payload: UpdateProfilePayload
): Promise<{ user: User }> {
  return apiRequest<{ user: User }>("/profile", {
    method: "PUT",
    body: JSON.stringify(payload),
  });
}

export async function uploadProfileAvatar(
  file: File
): Promise<{ user: User }> {
  const form = new FormData();
  form.append("avatar", file);
  return apiRequest<{ user: User }>("/profile/avatar", {
    method: "POST",
    body: form,
  });
}

export interface ForgotPasswordResponse {
  message: string;
  devResetUrl?: string;
}

export async function forgotPassword(
  email: string
): Promise<ForgotPasswordResponse> {
  return apiRequest<ForgotPasswordResponse>("/auth/forgot-password", {
    method: "POST",
    body: JSON.stringify({ email }),
    skipAuthRefresh: true,
  });
}

export async function resetPassword(
  token: string,
  newPassword: string
): Promise<{ message: string }> {
  return apiRequest<{ message: string }>("/auth/reset-password", {
    method: "POST",
    body: JSON.stringify({ token, newPassword }),
    skipAuthRefresh: true,
  });
}
