"use server";

import { refresh } from "next/cache";
import { redirect } from "next/navigation";
import { login, registerToEvent, revokeSession, signUp, unregisterFromEvent } from "@/lib/members";
import { clearSession, getRefreshToken, getToken, safeNextPath, setSession } from "@/lib/session";

// Server Actions : exécutées sur le serveur Next.js, appelées par les formulaires.
// Les erreurs attendues sont renvoyées comme valeurs (affichées par useActionState), pas levées.

export type FormState = {
  error?: string;
  fields?: Record<string, string>;
  values?: Record<string, string>;
  themes?: string[]; // cases cochées
};

const text = (formData: FormData, key: string) => String(formData.get(key) ?? "").trim();

/** Le service nomme chaque champ refusé ; le message général renvoie alors vers eux. */
const formError = (error: string) => (error === "données invalides" ? "Vérifiez les champs signalés." : error);

export async function loginAction(_prev: FormState, formData: FormData): Promise<FormState> {
  const email = text(formData, "email");
  const res = await login(email, String(formData.get("password") ?? ""));
  if (!res.ok) {
    return { error: res.error, values: { email } };
  }
  await setSession(res.data);
  redirect(safeNextPath(formData.get("next")));
}

export async function signUpAction(_prev: FormState, formData: FormData): Promise<FormState> {
  const values = {
    email: text(formData, "email"),
    firstName: text(formData, "firstName"),
    lastName: text(formData, "lastName"),
    company: text(formData, "company"),
  };
  const interests = formData.getAll("interests").map(String);
  const res = await signUp({
    ...values,
    password: String(formData.get("password") ?? ""),
    interests,
  });
  if (!res.ok) {
    return { error: formError(res.error), fields: res.fields, values, themes: interests };
  }
  await setSession(res.data);
  redirect("/mon-espace");
}

export async function logoutAction(): Promise<void> {
  const refreshToken = await getRefreshToken();
  if (refreshToken) {
    // Un échec n'empêche pas de se déconnecter de ce navigateur, mais le jeton reste valide : on le signale.
    const res = await revokeSession(refreshToken);
    if (!res.ok) console.error(`déconnexion : jeton de rafraîchissement non révoqué (${res.status})`);
  }
  await clearSession();
  redirect("/");
}

export type RegistrationState = { error?: string };

/** Réservation, liste d'attente ou annulation, selon le champ « intent » du formulaire. */
export async function registrationAction(_prev: RegistrationState, formData: FormData): Promise<RegistrationState> {
  const eventId = text(formData, "eventId");
  const token = await getToken();
  if (!token) {
    redirect(`/connexion?next=${encodeURIComponent(`/evenements/${eventId}`)}`);
  }

  const intent = formData.get("intent");
  const res =
    intent === "unregister"
      ? await unregisterFromEvent(token, eventId)
      : await registerToEvent(token, eventId, intent === "waitlist");

  if (!res.ok) {
    if (res.status === 401) {
      await clearSession();
      redirect(`/connexion?next=${encodeURIComponent(`/evenements/${eventId}`)}`);
    }
    return { error: res.error };
  }
  // Les pages sont rendues à la requête : refresh() renvoie la page à jour dans la même réponse.
  refresh();
  return {};
}
