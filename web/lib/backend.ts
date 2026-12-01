"use client";

/**
 * Thin browser client for the Go API. The Next app and the API are separate
 * origins in development (3000 -> 8080), so the API must allow CORS; it does.
 *
 * Tokens live in localStorage for this demo. Production should move them to
 * httpOnly cookies via a server-side proxy.
 */

const API = (process.env.NEXT_PUBLIC_ELIRA_API || "http://localhost:8080/v1").replace(/\/$/, "");

const DEVICE_KEY = "elira.device";
const ACCESS_KEY = "elira.access";
const REFRESH_KEY = "elira.refresh";
const USER_KEY = "elira.user";

export type ApiUser = {
  id: string;
  email: string;
  is_verified: boolean;
  verification_tier: string;
  status: string;
};

export type ApiTokens = {
  access_token: string;
  refresh_token: string;
  access_expires_at?: string;
  refresh_expires_at?: string;
};

export class BackendError extends Error {
  code: string;
  status: number;
  constructor(message: string, code = "error", status = 0) {
    super(message);
    this.name = "BackendError";
    this.code = code;
    this.status = status;
  }
}

export function deviceId(): string {
  if (typeof window === "undefined") return "server";
  let id = window.localStorage.getItem(DEVICE_KEY);
  if (!id) {
    id = crypto.randomUUID ? crypto.randomUUID() : `dev-${Date.now()}-${Math.random().toString(16).slice(2)}`;
    window.localStorage.setItem(DEVICE_KEY, id);
  }
  return id;
}

export function getAccessToken(): string | null {
  if (typeof window === "undefined") return null;
  return window.localStorage.getItem(ACCESS_KEY);
}

export function getRefreshToken(): string | null {
  if (typeof window === "undefined") return null;
  return window.localStorage.getItem(REFRESH_KEY);
}

export function setTokens(tokens: ApiTokens) {
  if (typeof window === "undefined") return;
  if (tokens.access_token) window.localStorage.setItem(ACCESS_KEY, tokens.access_token);
  if (tokens.refresh_token) window.localStorage.setItem(REFRESH_KEY, tokens.refresh_token);
}

export function clearSessionStorage() {
  if (typeof window === "undefined") return;
  window.localStorage.removeItem(ACCESS_KEY);
  window.localStorage.removeItem(REFRESH_KEY);
  window.localStorage.removeItem(USER_KEY);
}

export function storeUser(user: ApiUser) {
  if (typeof window === "undefined") return;
  window.localStorage.setItem(USER_KEY, JSON.stringify(user));
}

export function loadStoredUser(): ApiUser | null {
  if (typeof window === "undefined") return null;
  try {
    const raw = window.localStorage.getItem(USER_KEY);
    return raw ? (JSON.parse(raw) as ApiUser) : null;
  } catch {
    return null;
  }
}

async function refreshAccess(): Promise<boolean> {
  const refresh = getRefreshToken();
  if (!refresh) return false;
  try {
    const res = await fetch(`${API}/auth/refresh`, {
      method: "POST",
      headers: { "Content-Type": "application/json", "X-Device-ID": deviceId() },
      body: JSON.stringify({ refresh_token: refresh }),
    });
    if (!res.ok) return false;
    const data = await res.json();
    if (!data?.tokens?.access_token) return false;
    setTokens(data.tokens as ApiTokens);
    return true;
  } catch {
    return false;
  }
}

type Options = {
  method?: "GET" | "POST" | "PUT" | "PATCH" | "DELETE";
  body?: unknown;
  auth?: boolean;
  retry?: boolean;
};

export async function api<T>(path: string, options: Options = {}): Promise<T> {
  const { method = "GET", body, auth = true, retry = true } = options;
  const headers: Record<string, string> = { "X-Device-ID": deviceId() };
  if (body !== undefined) headers["Content-Type"] = "application/json";
  if (auth) {
    const token = getAccessToken();
    if (token) headers.Authorization = `Bearer ${token}`;
  }

  let res: Response;
  try {
    res = await fetch(`${API}${path}`, {
      method,
      headers,
      body: body !== undefined ? JSON.stringify(body) : undefined,
    });
  } catch {
    throw new BackendError("You appear to be offline. Check the API is running.", "offline");
  }

  if (res.status === 401 && auth && retry) {
    const refreshed = await refreshAccess();
    if (refreshed) {
      return api<T>(path, { ...options, retry: false });
    }
    clearSessionStorage();
  }

  const text = await res.text();
  let data: unknown = null;
  try {
    data = text ? JSON.parse(text) : null;
  } catch {
    data = text;
  }

  if (!res.ok) {
    const envelope =
      data && typeof data === "object" && "error" in data
        ? (data as { error?: { code?: string; message?: string } }).error
        : undefined;
    throw new BackendError(
      envelope?.message || "Request failed. Please try again.",
      envelope?.code || "error",
      res.status,
    );
  }
  return data as T;
}

export async function login(email: string, password: string): Promise<{ user: ApiUser; tokens: ApiTokens }> {
  const data = await api<{ user: ApiUser; tokens: ApiTokens }>("/auth/login", {
    method: "POST",
    body: { email, password },
    auth: false,
  });
  setTokens(data.tokens);
  storeUser(data.user);
  return data;
}

export async function logoutRemote() {
  const refresh = getRefreshToken();
  if (refresh) {
    try {
      await api("/auth/logout", { method: "POST", body: { refresh_token: refresh } });
    } catch {
      /* local sign-out must succeed */
    }
  }
  clearSessionStorage();
}

export type DiscoveryCard = {
  user_id: string;
  display_name: string;
  age: number;
  city: string;
  intent: string;
  bio: string;
  distance_km: number;
  verified: boolean;
  online: boolean;
  interests: string[];
  photo_urls: string[];
};

export async function discovery(params: { radiusKm?: number; limit?: number } = {}) {
  const query = new URLSearchParams({
    radius_km: String(params.radiusKm ?? 50),
    min_age: "18",
    max_age: "60",
    limit: String(params.limit ?? 7),
  });
  return api<{ data: DiscoveryCard[]; next_cursor: string }>(`/discovery?${query.toString()}`);
}

export type BeelineItem = {
  user_id: string;
  display_name: string;
  photo_url: string;
  city: string;
  intent: string;
  note?: string;
  age: number;
  verified: boolean;
  super_like: boolean;
  liked_at: string;
};

export async function beeline() {
  return api<{ data: BeelineItem[]; count: number }>("/beeline");
}

export type ConversationItem = {
  id: string;
  other_user_id: string;
  display_name: string;
  photo_url: string;
  unread_count: number;
  last_message: string;
  last_message_at?: string;
  expires_at?: string;
  status?: string;
  last_seq?: number;
};

export type ChatMessage = {
  id: string;
  conversation_id: string;
  sender_id: string;
  client_msg_id: string;
  seq: number;
  content_type: string;
  body: string;
  media_url?: string;
  media_duration_sec?: number;
  delivered_at?: string;
  read_at?: string;
  created_at: string;
  pending?: boolean;
  failed?: boolean;
};

export type MatchItem = {
  id: string;
  other_user_id: string;
  display_name: string;
  photo_url: string;
  matched_at: string;
  expires_at: string;
  status: string;
  conversation_id: string;
};

export async function matches() {
  return api<{ data: MatchItem[] }>("/matches");
}
export async function conversations() {
  return api<{ data: ConversationItem[] }>("/conversations");
}

export type InteractionResult = {
  interaction_id: string;
  status: string;
  matched: boolean;
  match_id?: string;
  conversation_id?: string;
};

export async function interact(
  targetId: string,
  action: "like" | "pass" | "super_like",
  note?: string,
  idempotencyKey?: string,
) {
  return api<InteractionResult>("/interactions", {
    method: "POST",
    body: {
      target_id: targetId,
      action,
      ...(note ? { note } : {}),
      idempotency_key: idempotencyKey || (crypto.randomUUID ? crypto.randomUUID() : String(Date.now())),
    },
  });
}

export function isUuid(value: string) {
  return /^[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}$/i.test(value);
}

export const DEMO_EMAIL = "demo.viewer@elira.dev";
export const DEMO_PASSWORD = "demo-password-123";

export async function history(conversationId: string, beforeSeq = 0, limit = 50) {
  const query = new URLSearchParams({ limit: String(limit) });
  if (beforeSeq > 0) query.set("before_seq", String(beforeSeq));
  return api<{ data: ChatMessage[]; next_cursor: string }>(
    `/conversations/${conversationId}/messages?${query.toString()}`,
  );
}

export async function sendMessage(conversationId: string, clientMsgId: string, body: string) {
  return api<{ message: ChatMessage }>(`/conversations/${conversationId}/messages`, {
    method: "POST",
    body: { client_msg_id: clientMsgId, content_type: "text", body },
  });
}

export async function syncMessages(conversationId: string, afterSeq: number) {
  return api<{ messages: ChatMessage[]; last_seq: number }>(
    `/messages/sync?conversation_id=${encodeURIComponent(conversationId)}&after_seq=${afterSeq}`,
  );
}

export async function markRead(conversationId: string, upToSeq: number) {
  return api<void>(`/conversations/${conversationId}/read`, {
    method: "POST",
    body: { up_to_seq: upToSeq },
  });
}

export function wsUrl(): string | null {
  const token = getAccessToken();
  if (!token) return null;
  const root = API.replace(/\/v1\/?$/, "").replace(/^http/, "ws");
  return `${root}/v1/ws?token=${encodeURIComponent(token)}`;
}