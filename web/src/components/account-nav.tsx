import Link from "next/link";
import { getToken } from "@/lib/session";

/**
 * Liens du compte dans l'en-tête. Vérification « optimiste » : on regarde seulement si le cookie existe.
 * La vraie vérification du jeton se fait côté service members, à chaque appel protégé.
 */
export async function AccountNav() {
  const token = await getToken();
  const button =
    "rounded-sm bg-outremer px-3.5 py-2 font-semibold text-outremer-encre hover:bg-encre hover:text-salle";
  if (token) {
    return (
      <Link href="/mon-espace" className={button}>
        Mon espace
      </Link>
    );
  }
  return (
    <>
      <Link href="/connexion" className="decoration-2 underline-offset-4 hover:underline">
        Connexion
      </Link>
      <Link href="/inscription" className={button}>
        Devenir membre
      </Link>
    </>
  );
}
