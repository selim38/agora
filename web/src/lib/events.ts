import "server-only";
import { cache } from "react";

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

/** Liste des tags présents, triés alphabétiquement. */
export function collectTags(events: AgoraEvent[]): string[] {
  return [...new Set(events.flatMap((e) => e.tags))].sort((a, b) => a.localeCompare(b, "fr"));
}
