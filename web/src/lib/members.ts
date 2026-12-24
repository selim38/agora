import "server-only";
import { cache } from "react";
import { getToken, type SessionTokens } from "./session";

// Accès au service Go « members », uniquement côté serveur.

export type Member = {
  id: string;
  email: string;
  firstName: string;
  lastName: string;
  company: string;
  interests: string[];
  createdAt: string;
  isAdmin: boolean; // ouvre /admin ; aucune route ne permet de se l'attribuer
};

export type Session = SessionTokens & { member: Member };
export type Registration = {
  memberId: string;
  eventId: string;
  registeredAt: string;
  status: "confirmed" | "waitlisted";
  position?: number; // rang en liste d'attente
  promotedAt?: string; // présent si la place a été attribuée depuis la liste d'attente
};
export type SeatStats = { eventId: string; taken: number; waitlist: number };
export type Recommendations = {
  source: "claude" | "local";
  recommendations: { eventId: string; reason: string }[];
};

/** Résultat d'un appel qui peut échouer de façon attendue (validation, conflit…). */
export type Result<T> =
  | { ok: true; data: T }
  | { ok: false; status: number; error: string; fields?: Record<string, string> };

const MEMBERS_API_URL = process.env.MEMBERS_API_URL ?? "http://localhost:8082";

async function call<T>(
  method: string,
  path: string,
  options: { token?: string; body?: unknown; timeoutMs?: number } = {},
): Promise<Result<T>> {
  let res: Response;
  try {
    res = await fetch(`${MEMBERS_API_URL}${path}`, {
      method,
      headers: {
        Accept: "application/json",
        ...(options.body !== undefined && { "Content-Type": "application/json" }),
        ...(options.token && { Authorization: `Bearer ${options.token}` }),
      },
      body: options.body !== undefined ? JSON.stringify(options.body) : undefined,
      signal: AbortSignal.timeout(options.timeoutMs ?? 5000),
    });
  } catch {
    return { ok: false, status: 503, error: "Le service des membres ne répond pas. Réessayez dans un instant." };
  }

  if (res.status === 204) return { ok: true, data: undefined as T };
  const payload = await res.json().catch(() => null);
  if (!res.ok) {
    return {
      ok: false,
      status: res.status,
      error: payload?.error ?? "Une erreur est survenue.",
      fields: payload?.fields,
    };
  }
  return { ok: true, data: payload as T };
}

/** Lectures dédupliquées par requête (même raison que dans events.ts). */
const get = cache(<T,>(path: string, token?: string, timeoutMs?: number) =>
  call<T>("GET", path, { token, timeoutMs }),
);

export type SignUpInput = {
  email: string;
  password: string;
  firstName: string;
  lastName: string;
  company: string;
  interests: string[];
};

export const signUp = (input: SignUpInput) => call<Session>("POST", "/members", { body: input });

export const login = (email: string, password: string) =>
  call<Session>("POST", "/auth/login", { body: { email, password } });

/** Échange un jeton de rafraîchissement contre une nouvelle session. Il ne sert qu'une fois : voir proxy.ts. */
export const refreshSession = (refreshToken: string) =>
  call<Session>("POST", "/auth/refresh", { body: { refreshToken } });

/** Révoque un jeton de rafraîchissement. */
export const revokeSession = (refreshToken: string) =>
  call<void>("POST", "/auth/logout", { body: { refreshToken } });

/** Le membre connecté, ou null (pas de cookie, jeton expiré, service indisponible). */
export async function getCurrentMember(): Promise<{ member: Member; token: string } | null> {
  const token = await getToken();
  if (!token) return null;
  const res = await get<Member>("/me", token);
  return res.ok ? { member: res.data, token } : null;
}

export const getRegistrations = (token: string) => get<Registration[]>("/me/registrations", token);

/** Inscription ; avec waitlist, un événement complet place le membre en liste d'attente. */
export const registerToEvent = (token: string, eventId: string, waitlist = false) =>
  call<Registration>("POST", "/me/registrations", { token, body: { eventId, waitlist } });

export const unregisterFromEvent = (token: string, eventId: string) =>
  call<void>("DELETE", `/me/registrations/${encodeURIComponent(eventId)}`, { token });

/** Les recommandations peuvent passer par un LLM : délai plus long. */
export const getRecommendations = (token: string) =>
  get<Recommendations>("/me/recommendations", token, 25000);

/** Occupation de plusieurs événements en une requête ; carte vide si le service ne répond pas. */
export async function getSeatStats(eventIds: string[]): Promise<Map<string, SeatStats>> {
  if (eventIds.length === 0) return new Map();
  const res = await get<SeatStats[]>(`/seats?eventIds=${eventIds.map(encodeURIComponent).join(",")}`);
  return new Map(res.ok ? res.data.map((s) => [s.eventId, s]) : []);
}
