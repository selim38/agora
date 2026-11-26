import type { Metadata } from "next";
import Link from "next/link";
import { redirect } from "next/navigation";
import { Suspense } from "react";
import { logoutAction } from "@/app/actions";
import { EventCard, EventCardSkeleton } from "@/components/event-card";
import { RegistrationForm } from "@/components/registration-form";
import { getEvent, type AgoraEvent } from "@/lib/events";
import { getCurrentMember, getRecommendations, getRegistrations } from "@/lib/members";

export const metadata: Metadata = { title: "Mon espace" };

export default function AccountPage() {
  return (
    <Suspense fallback={<AccountSkeleton />}>
      <Account />
    </Suspense>
  );
}

async function Account() {
  const current = await getCurrentMember();
  if (!current) redirect("/connexion?next=/mon-espace");
  const { member, token } = current;

  return (
    <div className="space-y-12">
      <div className="flex flex-wrap items-end justify-between gap-4">
        <div>
          <h1 className="font-display text-4xl font-semibold tracking-tight">Bonjour {member.firstName}</h1>
          <p className="mt-2 text-muted">
            {member.company ? `${member.company} · ` : ""}
            {member.email}
          </p>
        </div>
        <form action={logoutAction}>
          <button type="submit" className="text-sm text-muted underline underline-offset-4 hover:text-ink">
            Se déconnecter
          </button>
        </form>
      </div>

      <section aria-labelledby="inscriptions">
        <h2 id="inscriptions" className="font-display text-2xl font-semibold">
          Mes inscriptions
        </h2>
        <Suspense fallback={<ListSkeleton />}>
          <MyRegistrations token={token} />
        </Suspense>
      </section>

      <section aria-labelledby="recommandations">
        <h2 id="recommandations" className="font-display text-2xl font-semibold">
          Recommandé pour vous
        </h2>
        {/* Section séparée : un appel au LLM plus lent ne retarde pas l'affichage des inscriptions. */}
        <Suspense fallback={<ListSkeleton />}>
          <MyRecommendations token={token} />
        </Suspense>
      </section>
    </div>
  );
}

async function MyRegistrations({ token }: { token: string }) {
  const res = await getRegistrations(token);
  if (!res.ok) return <p className="mt-4 text-muted">Vos inscriptions sont momentanément indisponibles.</p>;

  // Le service members ne stocke que les identifiants : on complète avec le service events.
  const events = (await Promise.all(res.data.map((r) => getEvent(r.eventId).catch(() => null)))).filter(
    (e): e is AgoraEvent => e !== null,
  );
  if (events.length === 0) {
    return (
      <p className="mt-4 rounded-lg border border-dashed border-line p-6 text-muted">
        Vous n&apos;êtes inscrit à aucun événement.{" "}
        <Link href="/evenements" className="text-accent underline underline-offset-4">
          Parcourir l&apos;agenda
        </Link>
      </p>
    );
  }
  events.sort((a, b) => a.startsAt.localeCompare(b.startsAt));
  return (
    <ul className="mt-4 grid gap-4">
      {events.map((event) => (
        <li key={event.id} className="space-y-2">
          <EventCard event={event} />
          {new Date(event.startsAt) > new Date() && (
            <div className="flex justify-end">
              <RegistrationForm eventId={event.id} intent="unregister" label="Se désinscrire" variant="secondary" />
            </div>
          )}
        </li>
      ))}
    </ul>
  );
}

async function MyRecommendations({ token }: { token: string }) {
  const res = await getRecommendations(token);
  if (!res.ok) return <p className="mt-4 text-muted">Les recommandations sont momentanément indisponibles.</p>;
  const { source, recommendations } = res.data;
  if (recommendations.length === 0) {
    return <p className="mt-4 text-muted">Rien de nouveau à vous proposer pour le moment.</p>;
  }
  const events = await Promise.all(recommendations.map((r) => getEvent(r.eventId).catch(() => null)));
  return (
    <>
      <p className="mt-1 text-sm text-muted">
        {source === "claude"
          ? "Sélection rédigée par une IA (Claude) à partir de votre profil et des descriptions des événements."
          : "Sélection fondée sur vos centres d'intérêt."}
      </p>
      <ul className="mt-4 grid gap-4">
        {recommendations.map((rec, i) => {
          const event = events[i];
          if (!event) return null;
          return (
            <li key={rec.eventId} className="space-y-2">
              <EventCard event={event} />
              <p className="border-l-2 border-accent pl-3 text-sm text-muted">{rec.reason}</p>
            </li>
          );
        })}
      </ul>
    </>
  );
}

function ListSkeleton() {
  return (
    <div className="mt-4 grid gap-4">
      <EventCardSkeleton />
      <EventCardSkeleton />
    </div>
  );
}

function AccountSkeleton() {
  return (
    <div className="space-y-6" aria-hidden="true">
      <div className="h-10 w-64 animate-pulse rounded bg-line" />
      <ListSkeleton />
    </div>
  );
}
