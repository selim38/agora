import "server-only";
import { notFound, redirect } from "next/navigation";
import { getCurrentMember, type Member } from "./members";

/**
 * Garde des pages d'administration : sans session, on passe par la connexion ; un membre qui n'est
 * pas administrateur reçoit un 404, qui ne lui apprend même pas que la page existe.
 * Le rôle est relu à chaque requête par GET /me, et non tiré du JWT : un rôle retiré en base
 * prend effet tout de suite, sans attendre l'expiration du jeton.
 */
export async function requireAdmin(): Promise<{ member: Member; token: string }> {
  const current = await getCurrentMember();
  if (!current) redirect("/connexion?next=/admin");
  if (!current.member.isAdmin) notFound();
  return current;
}
