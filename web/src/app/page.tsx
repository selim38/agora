import Link from "next/link";
import { Suspense } from "react";
import { EventCard, EventCardSkeleton } from "@/components/event-card";
import { getEvents } from "@/lib/events";

// Le haut de page est statique (prérendu) ; seule la liste des prochains événements
// est chargée à chaque requête, derrière un <Suspense>.
export default function HomePage() {
  return (
    <div className="space-y-14">
      <section className="max-w-2xl pt-4">
        <p className="text-sm font-medium uppercase tracking-widest text-accent">Réseau de membres</p>
        <h1 className="mt-3 font-display text-4xl font-semibold leading-tight tracking-tight sm:text-5xl">
          Les rendez-vous qui font avancer vos affaires.
        </h1>
        <p className="mt-5 text-lg text-muted">
          Conférences, ateliers et afterworks réservés aux membres : consultez l&apos;agenda, inscrivez-vous en un
          clic et retrouvez vos événements dans votre espace.
        </p>
        <Link
          href="/evenements"
          className="mt-8 inline-block rounded-md bg-accent px-5 py-3 font-medium text-accent-ink hover:opacity-90"
        >
          Voir l&apos;agenda
        </Link>
      </section>

      <section aria-labelledby="prochains">
        <h2 id="prochains" className="font-display text-2xl font-semibold">
          Prochains rendez-vous
        </h2>
        <div className="mt-5 grid gap-4">
          <Suspense fallback={<NextEventsSkeleton />}>
            <NextEvents />
          </Suspense>
        </div>
      </section>
    </div>
  );
}

async function NextEvents() {
  let events;
  try {
    events = await getEvents({ upcoming: true });
  } catch {
    // Sur l'accueil, une panne du service ne doit pas masquer toute la page.
    return <p className="text-muted">L&apos;agenda est momentanément indisponible.</p>;
  }
  if (events.length === 0) {
    return <p className="text-muted">Aucun événement à venir pour le moment.</p>;
  }
  return events.slice(0, 3).map((event) => <EventCard key={event.id} event={event} />);
}

function NextEventsSkeleton() {
  return (
    <>
      <EventCardSkeleton />
      <EventCardSkeleton />
      <EventCardSkeleton />
    </>
  );
}
