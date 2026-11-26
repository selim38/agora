import Link from "next/link";
import { getToken } from "@/lib/session";

/**
 * Liens du compte dans l'en-tête. Vérification « optimiste » : on regarde seulement si le cookie existe.
 * La vraie vérification du jeton se fait côté service members, à chaque appel protégé.
 */
export async function AccountNav() {
  const token = await getToken();
  if (token) {
    return (
      <Link href="/mon-espace" className="rounded-md bg-accent px-3 py-1.5 font-medium text-accent-ink hover:opacity-90">
        Mon espace
      </Link>
    );
  }
  return (
    <>
      <Link href="/connexion" className="hover:text-accent">
        Connexion
      </Link>
      <Link href="/inscription" className="rounded-md bg-accent px-3 py-1.5 font-medium text-accent-ink hover:opacity-90">
        Devenir membre
      </Link>
    </>
  );
}
