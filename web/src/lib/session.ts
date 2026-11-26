import "server-only";
import { cookies } from "next/headers";

// La session est le JWT émis par le service members, rangé dans un cookie httpOnly :
// le JavaScript du navigateur ne peut pas le lire, ce qui le protège d'une faille XSS.

const COOKIE_NAME = "agora_session";

/** Secure par défaut en production ; COOKIE_SECURE=false permet de tester en HTTP local (Docker Compose). */
function secureCookie(): boolean {
  if (process.env.COOKIE_SECURE === "false") return false;
  return process.env.NODE_ENV === "production";
}

export async function setSession(token: string, expiresAt: string): Promise<void> {
  const store = await cookies();
  store.set(COOKIE_NAME, token, {
    httpOnly: true,
    secure: secureCookie(),
    sameSite: "lax", // le cookie n'accompagne pas les requêtes POST venues d'un autre site
    path: "/",
    expires: new Date(expiresAt),
  });
}

export async function getToken(): Promise<string | undefined> {
  return (await cookies()).get(COOKIE_NAME)?.value;
}

export async function clearSession(): Promise<void> {
  (await cookies()).delete(COOKIE_NAME);
}

/** Destination de redirection après connexion : seulement un chemin interne, jamais une autre origine. */
export function safeNextPath(raw: FormDataEntryValue | string | null | undefined, fallback = "/mon-espace"): string {
  if (typeof raw !== "string" || !raw.startsWith("/") || raw.startsWith("//") || raw.startsWith("/\\")) {
    return fallback;
  }
  return raw;
}
