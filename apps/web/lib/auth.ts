import { z } from "zod";

export const OTP_LENGTH = 6;
export const RESEND_COOLDOWN_SECONDS = 30;

export const emailSchema = z.object({
  email: z.email("Enter a valid email address."),
});

export const otpSchema = z.object({
  code: z.string().length(OTP_LENGTH, "Enter the complete code."),
});

export const nameSchema = z.object({
  name: z.string().trim().min(1, "Give me something to call you.").max(80, "That's a little long."),
});

export type EmailValues = z.infer<typeof emailSchema>;
export type OtpValues = z.infer<typeof otpSchema>;
export type NameValues = z.infer<typeof nameSchema>;

export function apiUrl(path: string): string {
  const base = process.env.NEXT_PUBLIC_API_URL;
  if (!base) {
    throw new Error("NEXT_PUBLIC_API_URL is not set.");
  }
  return `${base.replace(/\/$/, "")}${path}`;
}

type ApiResponse<T> = { success: boolean; message?: string; data?: T };

async function request<T>(path: string, body: unknown, fallback: string): Promise<T | undefined> {
  let payload: ApiResponse<T> | null = null;

  try {
    const response = await fetch(apiUrl(path), {
      method: "POST",
      headers: { "Content-Type": "application/json" },
      body: JSON.stringify(body),
    });
    payload = (await response.json().catch(() => null)) as ApiResponse<T> | null;
    if (!response.ok || !payload?.success) {
      throw new Error(payload?.message || fallback);
    }
  } catch (error) {
    throw new Error(error instanceof Error && error.message ? error.message : fallback);
  }

  return payload.data;
}

export async function sendOtp(email: string): Promise<void> {
  await request("/auth/otp", { email }, "Could not send your code.");
}

export async function verifyOtp(email: string, code: string): Promise<string> {
  const data = await request<{ token: string }>("/auth/otp/verify", { email, code }, "Could not check that code.");
  if (!data?.token) {
    throw new Error("Could not check that code.");
  }
  return data.token;
}

export async function saveName(name: string): Promise<void> {
  const response = await fetch("/api/profile", {
    method: "PATCH",
    headers: { "Content-Type": "application/json" },
    body: JSON.stringify({ name }),
  });

  if (!response.ok) {
    throw new Error("Could not save your name.");
  }
}

export function signInWithGoogle(): void {
  window.location.assign(apiUrl("/auth/google"));
}

export async function signOut(): Promise<void> {
  const response = await fetch("/api/session", { method: "DELETE" });
  if (!response.ok) {
    throw new Error("Could not sign you out.");
  }
}

export async function createSession(token: string): Promise<void> {
  const response = await fetch("/api/session", {
    method: "POST",
    headers: { "Content-Type": "application/json" },
    body: JSON.stringify({ token }),
  });

  if (!response.ok) {
    throw new Error("Could not start your session.");
  }
}
