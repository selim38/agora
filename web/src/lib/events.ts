import "server-only";
import { cache } from "react";
import type { Result } from "./members";

// Accès au service Go « events ». Ce module ne s'exécute que côté serveur :
// le navigateur ne parle jamais directement aux services Go (Next.js sert de BFF).

export type AgoraEvent = {
  id: string;
  title: string;
  description: string;
  startsAt: string; // ISO 8601, UTC
  endsAt: string;
  venue: string;
  city: string;
  capacity: number;
  tags: string[];
  createdAt: string;
  updatedAt: string;
};

/** Variable serveur : sans préfixe NEXT_PUBLIC_, elle n'est jamais envoyée au navigateur. */
const EVENTS_API_URL = process.env.EVENTS_API_URL ?? "http://localhost:8081";

export class ApiError extends Error {
  constructor(
    message: string,
    readonly status: number,
  ) {
    super(message);
    this.name = "ApiError";
  }
}

// Le délai (signal) désactive la déduplication automatique des fetch par Next.js :
// cache() la rétablit, un même chemin n'est appelé qu'une fois par requête.
// Repéré dans une trace Jaeger : l'accueil appelait deux fois /events?upcoming=true.
const getJSON = cache(async function getJSON<T>(path: string): Promise<T> {
  const res = await fetch(`${EVENTS_API_URL}${path}`, {
    headers: { Accept: "application/json" },
    signal: AbortSignal.timeout(5000),
  });
  if (!res.ok) {
    throw new ApiError(`Service events : ${res.status} sur ${path}`, res.status);
  }
  return (await res.json()) as T;
});

/** Événements triés par date de début. */
export async function getEvents(options: { upcoming?: boolean; tag?: string } = {}): Promise<AgoraEvent[]> {
  const params = new URLSearchParams();
  if (options.upcoming) params.set("upcoming", "true");
  if (options.tag) params.set("tag", options.tag);
  const query = params.size > 0 ? `?${params}` : "";
  return getJSON<AgoraEvent[]>(`/events${query}`);
}

/** Un événement, ou null s'il n'existe pas (ou si l'identifiant est invalide). */
export async function getEvent(id: string): Promise<AgoraEvent | null> {
  try {
    return await getJSON<AgoraEvent>(`/events/${encodeURIComponent(id)}`);
  } catch (err) {
    if (err instanceof ApiError && (err.status === 404 || err.status === 400)) {
      return null;
    }
    throw err;
  }
}

/** Plafond de `GET /events?ids=…`, fixé par le service events (MaxIDs). */
const MAX_IDS_PER_CALL = 50;

/**
 * Plusieurs événements en un appel, rangés par identifiant. Un identifiant inconnu est absent
 * de la carte. Au-delà du plafond du service, la liste est découpée en plusieurs appels.
 */
export async function getEventsByIds(ids: string[]): Promise<Map<string, AgoraEvent>> {
  const unique = [...new Set(ids)];
  const chunks: string[][] = [];
  for (let i = 0; i < unique.length; i += MAX_IDS_PER_CALL) {
    chunks.push(unique.slice(i, i + MAX_IDS_PER_CALL));
  }
  const pages = await Promise.all(
    chunks.map((chunk) => getJSON<AgoraEvent[]>(`/events?ids=${chunk.map(encodeURIComponent).join(",")}`)),
  );
  return new Map(pages.flat().map((event) => [event.id, event]));
}

/** Ce qu'un administrateur saisit. Une date absente est refusée par le service, comme tout champ obligatoire. */
export type EventInput = {
  title: string;
  description: string;
  startsAt?: string; // ISO 8601, UTC
  endsAt?: string;
  venue: string;
  city: string;
  capacity: number;
  tags: string[];
};

/**
 * Écrit dans l'agenda avec la clé d'administration de web. Le service events ne sait pas qui la présente :
 * c'est à l'appelant de vérifier d'abord le rôle du membre (requireAdmin).
 */
async function writeEvent(method: "POST" | "PUT", path: string, input: EventInput): Promise<Result<AgoraEvent>> {
  let res: Response;
  try {
    res = await fetch(`${EVENTS_API_URL}${path}`, {
      method,
      headers: {
        Accept: "application/json",
        "Content-Type": "application/json",
        "X-Admin-Key": process.env.ADMIN_API_KEY ?? "",
      },
      body: JSON.stringify(input),
      signal: AbortSignal.timeout(5000),
    });
  } catch {
    // Après un délai dépassé, l'écriture a pu aboutir quand même : recréer sans regarder ferait un doublon.
    return {
      ok: false,
      status: 503,
      error: "Le service des événements ne répond pas. Vérifiez l'agenda avant de réessayer.",
    };
  }

  const payload = await res.json().catch(() => null);
  if (res.ok) return { ok: true, data: payload as AgoraEvent };
  if (res.status === 401) {
    console.error("écriture dans l'agenda : clé refusée par events, vérifier ADMIN_API_KEY");
    return {
      ok: false,
      status: 401,
      error: "La clé d'administration du site est absente ou refusée. Votre saisie n'est pas en cause.",
    };
  }
  return { ok: false, status: res.status, error: payload?.error ?? "Une erreur est survenue.", fields: payload?.fields };
}

export const createEvent = (input: EventInput) => writeEvent("POST", "/events", input);

/** Remplace tous les champs d'un événement. */
export const updateEvent = (id: string, input: EventInput) =>
  writeEvent("PUT", `/events/${encodeURIComponent(id)}`, input);

/** Liste des tags présents, triés alphabétiquement. */
export function collectTags(events: AgoraEvent[]): string[] {
  return [...new Set(events.flatMap((e) => e.tags))].sort((a, b) => a.localeCompare(b, "fr"));
}
