import type { Metadata } from "next";
import Link from "next/link";
import { Suspense } from "react";
import { EventRow, EventRowSkeleton } from "@/components/event-row";
import { getEvents, type AgoraEvent } from "@/lib/events";
import { groupByMonth } from "@/lib/format";
import { getSeatStats } from "@/lib/members";

export const metadata: Metadata = { title: "Agenda" };

export default function EventsPage({ searchParams }: PageProps<"/evenements">) {
  return (
    <div>
      <h1 className="largeur-etendue text-[clamp(2.4rem,5vw,3.8rem)] font-extrabold leading-none tracking-tight">Agenda</h1>
      <p className="mt-4 max-w-xl text-lg text-brume">Tous les événements à venir, du plus proche au plus lointain.</p>
      {/* searchParams et les données sont lus à la requête : tout ce qui en dépend attend derrière Suspense. */}
      <Suspense fallback={<ListFallback />}>
        <EventsList searchParams={searchParams} />
      </Suspense>
    </div>
  );
}

async function EventsList({ searchParams }: { searchParams: PageProps<"/evenements">["searchParams"] }) {
  const { theme: raw } = await searchParams;
  const theme = typeof raw === "string" ? raw : undefined;

  // Deux appels en parallèle au service events : tout l'agenda (pour les thèmes) et la liste filtrée.
  const [all, filtered] = await Promise.all([
    getEvents({ upcoming: true }),
    theme ? getEvents({ upcoming: true, tag: theme }) : null,
  ]);
  const events = filtered ?? all;
  // Une seule requête au service members pour les places de toute la page (pas une par événement).
  const stats = await getSeatStats(events.map((e) => e.id));
  const groups = groupByMonth(events);

  return (
    <>
      <ThemeFilter events={all} active={theme} />
      {groups.length === 0 ? (
        <p className="mt-12 border-t border-ligne pt-6 text-brume">
          Aucun événement à venir sur ce thème.{" "}
          <Link href="/evenements" className="font-medium text-encre underline underline-offset-4">
            Voir tout l&apos;agenda
          </Link>
        </p>
      ) : (
        groups.map((group) => (
          <section key={group.key} aria-labelledby={`mois-${group.key}`} className="mt-14">
            <h2 id={`mois-${group.key}`} className="largeur-semi mb-2 text-xl font-bold">
              {group.label}
            </h2>
            <div className="border-b border-ligne">
              {group.items.map((event) => (
                <EventRow key={event.id} event={event} stats={stats.get(event.id)} />
              ))}
            </div>
          </section>
        ))
      )}
    </>
  );
}

/** Filtre par thème, avec le nombre d'événements de chaque thème. */
function ThemeFilter({ events, active }: { events: AgoraEvent[]; active?: string }) {
  const counts = new Map<string, number>();
  for (const e of events) for (const t of e.tags) counts.set(t, (counts.get(t) ?? 0) + 1);
  const themes = [...counts.entries()].sort((a, b) => a[0].localeCompare(b[0], "fr"));
  const base = "inline-flex items-baseline gap-1.5 rounded-sm px-3 py-1.5 text-sm ring-1";
  const on = "bg-encre text-salle ring-encre";
  const off = "bg-papier ring-ligne hover:ring-encre";

  return (
    <nav aria-label="Filtrer par thème" className="-mx-4 mt-8 sm:mx-0">
      {/* Sur mobile, une rangée qui défile horizontalement plutôt qu'un bloc de cinq lignes. */}
      <ul className="flex gap-2 overflow-x-auto px-4 pb-2 sm:flex-wrap sm:overflow-visible sm:px-0 sm:pb-0 [&>li]:shrink-0">
        <li>
          <Link href="/evenements" className={`${base} ${!active ? on : off}`} aria-current={!active ? "page" : undefined}>
            Tous <span className="chiffres opacity-60">{events.length}</span>
          </Link>
        </li>
        {themes.map(([t, n]) => (
          <li key={t}>
            <Link
              href={`/evenements?theme=${encodeURIComponent(t)}`}
              className={`${base} ${active === t ? on : off}`}
              aria-current={active === t ? "page" : undefined}
            >
              {t} <span className="chiffres opacity-60">{n}</span>
            </Link>
          </li>
        ))}
      </ul>
    </nav>
  );
}

function ListFallback() {
  return (
    <div className="mt-14">
      <EventRowSkeleton />
      <EventRowSkeleton />
      <EventRowSkeleton />
    </div>
  );
}
