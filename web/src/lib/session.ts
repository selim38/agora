import "server-only";
import { cookies } from "next/headers";

// La session tient dans deux cookies httpOnly, que le JavaScript du navigateur ne peut pas lire (ce qui
// les protège d'une faille XSS) : le jeton d'accès (JWT court) et le jeton de rafraîchissement, qui permet
// à proxy.ts d'en obtenir un nouveau.

export const ACCESS_COOKIE = "agora_session";
export const REFRESH_COOKIE = "agora_refresh";

/** Le cookie disparaît un peu avant le jeton d'accès, pour qu'il n'expire pas pendant une requête. */
const EXPIRY_MARGIN_MS = 30_000;

export type SessionTokens = { token: string; expiresAt: string; refreshToken: string; refreshExpiresAt: string };

/** Secure par défaut en production ; COOKIE_SECURE=false permet de tester en HTTP local (Docker Compose). */
function secureCookie(): boolean {
  if (process.env.COOKIE_SECURE === "false") return false;
  return process.env.NODE_ENV === "production";
}

/** Les deux cookies d'une session, tels que les posent la connexion et proxy.ts. */
export function sessionCookies(session: SessionTokens) {
  const options = {
    httpOnly: true,
    secure: secureCookie(),
    sameSite: "lax" as const, // le cookie n'accompagne pas les requêtes POST venues d'un autre site
    path: "/",
  };
  return [
    {
      ...options,
      name: ACCESS_COOKIE,
      value: session.token,
      expires: new Date(Date.parse(session.expiresAt) - EXPIRY_MARGIN_MS),
    },
    { ...options, name: REFRESH_COOKIE, value: session.refreshToken, expires: new Date(session.refreshExpiresAt) },
  ];
}

export async function setSession(session: SessionTokens): Promise<void> {
  const store = await cookies();
  for (const cookie of sessionCookies(session)) store.set(cookie);
}

export async function getToken(): Promise<string | undefined> {
  return (await cookies()).get(ACCESS_COOKIE)?.value;
}

export async function getRefreshToken(): Promise<string | undefined> {
  return (await cookies()).get(REFRESH_COOKIE)?.value;
}

export async function clearSession(): Promise<void> {
  const store = await cookies();
  store.delete(ACCESS_COOKIE);
  store.delete(REFRESH_COOKIE);
}

/** Destination de redirection après connexion : seulement un chemin interne, jamais une autre origine. */
export function safeNextPath(raw: FormDataEntryValue | string | null | undefined, fallback = "/mon-espace"): string {
  if (typeof raw !== "string" || !raw.startsWith("/")) return fallback;
  // Les navigateurs ignorent tabulations et retours à la ligne dans une URL : « /\t/site.test » deviendrait
  // « //site.test ». On résout donc le chemin comme le ferait le navigateur, puis on vérifie l'origine.
  const base = "http://agora.invalid";
  let url: URL;
  try {
    url = new URL(raw, base);
  } catch {
    return fallback;
  }
  if (url.origin !== base) return fallback;
  return `${url.pathname}${url.search}${url.hash}`;
}
