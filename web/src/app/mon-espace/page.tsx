import type { Metadata } from "next";
import Link from "next/link";
import { redirect } from "next/navigation";
import { Suspense } from "react";
import { logoutAction } from "@/app/actions";
import { ACheval, Bandeau, Contenu } from "@/components/bandeau";
import { EventRow, EventRowSkeleton } from "@/components/event-row";
import { MemberBadge } from "@/components/member-badge";
import { RegistrationForm } from "@/components/registration-form";
import { getEventsByIds, type AgoraEvent } from "@/lib/events";
import { registrationLabel } from "@/lib/format";
import { getCurrentMember, getRecommendations, getRegistrations, getSeatStats, type Registration } from "@/lib/members";

export const metadata: Metadata = { title: "Mon espace" };

export default function AccountPage() {
  return (
    <Suspense fallback={<AccountFallback />}>
      <Account />
    </Suspense>
  );
}

async function Account() {
  const current = await getCurrentMember();
  if (!current) redirect("/connexion?next=/mon-espace");
  const { member, token } = current;

  // Le badge pend du bandeau, comme au cordon qu'on reçoit à l'accueil d'un événement.
  return (
    <>
      <Bandeau className="grid gap-10 lg:grid-cols-[17rem_1fr] lg:gap-16">
        <ACheval>
          <div className="relative">
            <span aria-hidden="true" className="cordon hidden lg:block" />
            <MemberBadge member={member} />
          </div>
        </ACheval>
        <div className="-order-1 lg:order-none lg:self-end">
          <h1 id="inscriptions" className="largeur-etendue text-[clamp(2.4rem,5vw,3.8rem)] font-extrabold leading-none tracking-tight">
            Mes places
          </h1>
          <p className="mt-4 max-w-xl text-lg text-brume">
            Vos réservations, votre rang en liste d&apos;attente et des événements choisis pour vous.
          </p>
          <div className="mt-6 flex gap-6 text-sm font-medium">
            {member.isAdmin && (
              <Link href="/admin" className="underline underline-offset-4">
                Administration
              </Link>
            )}
            <form action={logoutAction}>
              <button type="submit" className="underline underline-offset-4">
                Se déconnecter
              </button>
            </form>
          </div>
        </div>
      </Bandeau>

      <Contenu className="grid gap-14 lg:grid-cols-[17rem_1fr] lg:gap-16">
        <div aria-hidden="true" className="hidden lg:block" />
        <div className="min-w-0 space-y-16">
          <section aria-labelledby="inscriptions">
            <Suspense fallback={<RowsFallback />}>
              <MyRegistrations token={token} />
            </Suspense>
          </section>

          <section aria-labelledby="recommandations">
            <h2 id="recommandations" className="largeur-semi text-2xl font-bold">
              À voir aussi
            </h2>
            {/* Section séparée : un appel au LLM plus lent ne retarde pas l'affichage des inscriptions. */}
            <Suspense fallback={<RowsFallback />}>
              <MyRecommendations token={token} />
            </Suspense>
          </section>
        </div>
      </Contenu>
    </>
  );
}

type Booked = { event: AgoraEvent; registration: Registration };

async function MyRegistrations({ token }: { token: string }) {
  const unavailable = <p className="mt-6 text-brume">Vos inscriptions ne sont pas disponibles pour le moment. Rechargez la page.</p>;
  const res = await getRegistrations(token);
  if (!res.ok) return unavailable;

  // Le service members ne stocke que les identifiants : on complète avec le service events, en un
  // seul appel. S'il ne répond pas, on le dit, plutôt que d'afficher « aucune place réservée ».
  const events = await getEventsByIds(res.data.map((r) => r.eventId)).catch(() => null);
  if (!events) return unavailable;

  // Un événement supprimé depuis l'inscription n'est plus dans la réponse : sa ligne disparaît.
  const booked: Booked[] = res.data.flatMap((registration) => {
    const event = events.get(registration.eventId);
    return event ? [{ event, registration }] : [];
  });

  if (booked.length === 0) {
    return (
      <p className="mt-6 border-t border-ligne pt-6 text-brume">
        Aucune place réservée pour l&apos;instant.{" "}
        <Link href="/evenements" className="font-medium text-encre underline underline-offset-4">
          Parcourir l&apos;agenda
        </Link>
      </p>
    );
  }
  booked.sort((a, b) => a.event.startsAt.localeCompare(b.event.startsAt));
  const now = new Date();
  return (
    <div className="mt-6 border-b border-ligne">
      {booked.map(({ event, registration }) => {
        const upcoming = new Date(event.startsAt) > now;
        const waiting = registration.status === "waitlisted";
        return (
          <EventRow
            key={event.id}
            event={event}
            compact
            aside={
              <div className="space-y-2">
                <p className={`text-sm font-semibold ${waiting ? "" : "text-outremer"}`}>
                  {registrationLabel(registration)}
                </p>
                {upcoming && (
                  <div className="relative z-10">
                    <RegistrationForm
                      eventId={event.id}
                      intent="unregister"
                      label={waiting ? "Quitter la liste" : "Libérer ma place"}
                      variant="secondary"
                    />
                  </div>
                )}
              </div>
            }
          />
        );
      })}
    </div>
  );
}

async function MyRecommendations({ token }: { token: string }) {
  const unavailable = <p className="mt-4 text-brume">Les suggestions ne sont pas disponibles pour le moment.</p>;
  const res = await getRecommendations(token);
  if (!res.ok) return unavailable;
  const { source, recommendations } = res.data;
  if (recommendations.length === 0) {
    return <p className="mt-4 text-brume">Rien de nouveau à vous proposer : vous êtes déjà inscrit partout où vos thèmes mènent.</p>;
  }
  const ids = recommendations.map((r) => r.eventId);
  const [events, stats] = await Promise.all([getEventsByIds(ids).catch(() => null), getSeatStats(ids)]);
  if (!events) return unavailable;
  return (
    <>
      <p className="mt-2 text-sm text-brume">
        {source === "claude"
          ? "Sélection rédigée par une IA (Claude) à partir de votre profil et des descriptions des événements."
          : "Sélection fondée sur vos centres d'intérêt."}
      </p>
      <div className="mt-6 border-b border-ligne">
        {recommendations.map((rec) => {
          const event = events.get(rec.eventId);
          if (!event) return null;
          return (
            <div key={rec.eventId}>
              <EventRow event={event} stats={stats.get(event.id)} compact />
              <p className="-mt-2 pb-5 pl-[calc(4.5rem+1.25rem)] text-sm italic text-brume sm:pl-[calc(5.5rem+1.25rem)]">
                {rec.reason}
              </p>
            </div>
          );
        })}
      </div>
    </>
  );
}

function RowsFallback() {
  return (
    <div className="mt-6">
      <EventRowSkeleton />
      <EventRowSkeleton />
    </div>
  );
}

function AccountFallback() {
  return (
    <div aria-hidden="true">
      <Bandeau>
        <div className="h-14 w-72 max-w-full animate-pulse rounded-sm bg-ligne/30" />
        <div className="mt-6 h-6 w-96 max-w-full animate-pulse rounded-sm bg-ligne/30" />
      </Bandeau>
      <Contenu>
        <RowsFallback />
      </Contenu>
    </div>
  );
}
