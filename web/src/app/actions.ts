"use server";

import { refresh } from "next/cache";
import { redirect } from "next/navigation";
import { requireAdmin } from "@/lib/admin";
import { createEvent, updateEvent } from "@/lib/events";
import { pluralize } from "@/lib/format";
import { localToIso } from "@/lib/local-time";
import { getSeatStats, login, registerToEvent, revokeSession, signUp, unregisterFromEvent, type SeatStats } from "@/lib/members";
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

/** Lit le formulaire d'un événement : la saisie telle quelle, pour la réafficher, et ce qu'attend le service. */
function readEventForm(formData: FormData) {
  const values = {
    title: text(formData, "title"),
    description: text(formData, "description"),
    startsAt: text(formData, "startsAt"),
    endsAt: text(formData, "endsAt"),
    venue: text(formData, "venue"),
    city: text(formData, "city"),
    capacity: text(formData, "capacity"),
  };
  const themes = formData.getAll("tags").map(String);
  const input = {
    ...values,
    startsAt: localToIso(values.startsAt),
    endsAt: localToIso(values.endsAt),
    // Une saisie qui n'est pas un nombre entier devient 0, que le service refuse sous le champ.
    capacity: /^\d+$/.test(values.capacity) ? Number(values.capacity) : 0,
    tags: themes,
  };
  return { values, themes, input };
}

/** Création d'un événement par un administrateur. Les règles de validation sont celles du service events. */
export async function createEventAction(_prev: FormState, formData: FormData): Promise<FormState> {
  // Une action s'appelle par un simple POST, sans passer par la page : elle vérifie le rôle elle-même.
  await requireAdmin();

  const { values, themes, input } = readEventForm(formData);
  const res = await createEvent(input);
  if (!res.ok) return { error: formError(res.error), fields: res.fields, values, themes };
  redirect(`/evenements/${res.data.id}`);
}

/** Modification d'un événement par un administrateur. */
export async function updateEventAction(_prev: FormState, formData: FormData): Promise<FormState> {
  await requireAdmin();

  const id = text(formData, "eventId");
  const { values, themes, input } = readEventForm(formData);

  // Le service events ignore les inscriptions : c'est ici que les deux se rejoignent.
  const seats = (await getSeatStats([id])).get(id);
  if (!seats) {
    return { error: "Les places déjà réservées sont inconnues pour le moment. Réessayez dans un instant.", values, themes };
  }
  const refused = capacityError(input.capacity, seats);
  if (refused) return { error: formError("données invalides"), fields: { capacity: refused }, values, themes };

  const res = await updateEvent(id, input);
  if (!res.ok) return { error: formError(res.error), fields: res.fields, values, themes };
  redirect(`/evenements/${id}`);
}

/** Ce qui empêche de donner cette capacité à une salle déjà occupée, s'il y a lieu. */
function capacityError(capacity: number, { taken, waitlist }: SeatStats): string | undefined {
  if (capacity < taken) return `ne peut pas descendre sous les places déjà réservées (${taken})`;
  // Le service members n'attribue une place à la liste d'attente que lorsqu'un membre libère la sienne :
  // une place ajoutée irait au premier venu, devant ceux qui attendent.
  if (waitlist > 0 && capacity > taken) {
    return `doit rester à ${taken} : ${pluralize(waitlist, "membre en attente", "membres en attente")}, à qui les places ajoutées échapperaient`;
  }
}
