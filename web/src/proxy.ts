import { NextResponse, type NextRequest } from "next/server";
import { refreshSession, type Result, type Session } from "./lib/members";
import { ACCESS_COOKIE, REFRESH_COOKIE, sessionCookies } from "./lib/session";

// Rafraîchit la session avant le rendu. C'est le seul endroit possible : une page rendue en streaming a
// déjà envoyé ses en-têtes et ne peut plus poser de cookie.

/** Durée pendant laquelle un échange réussi est réutilisé, le temps que le navigateur reçoive ses nouveaux cookies. */
const REUSE_MS = 30_000;

const exchanges = new Map<string, Promise<Result<Session>>>();

/**
 * Un jeton de rafraîchissement ne sert qu'une fois, mais un navigateur envoie plusieurs requêtes à la fois
 * (onglets, préchargement des liens) : toutes celles qui présentent le même jeton partagent un seul échange.
 */
function refreshOnce(refreshToken: string): Promise<Result<Session>> {
  const known = exchanges.get(refreshToken);
  if (known) return known;

  const exchange = refreshSession(refreshToken).then((res) => {
    if (res.ok) setTimeout(() => exchanges.delete(refreshToken), REUSE_MS);
    else exchanges.delete(refreshToken);
    return res;
  });
  exchanges.set(refreshToken, exchange);
  return exchange;
}

export async function proxy(request: NextRequest): Promise<NextResponse> {
  const refreshToken = request.cookies.get(REFRESH_COOKIE)?.value;
  // Le navigateur supprime le cookie d'accès à son expiration : son absence suffit à savoir qu'il faut rafraîchir.
  if (!refreshToken || request.cookies.has(ACCESS_COOKIE)) return NextResponse.next();

  const res = await refreshOnce(refreshToken);
  if (res.ok) {
    const renewed = sessionCookies(res.data);
    // Dans la requête, pour la page rendue maintenant ; dans la réponse, pour les suivantes.
    for (const { name, value } of renewed) request.cookies.set(name, value);
    const response = NextResponse.next({ request: { headers: request.headers } });
    for (const cookie of renewed) response.cookies.set(cookie);
    return response;
  }

  const response = NextResponse.next();
  // 401 : le jeton ne servira plus jamais. Toute autre erreur est passagère, on garde la session.
  if (res.status === 401) response.cookies.delete(REFRESH_COOKIE);
  return response;
}

export const config = {
  matcher: "/((?!_next/static|_next/image|favicon.ico).*)",
};
