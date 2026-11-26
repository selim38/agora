import type { Metadata } from "next";
import Link from "next/link";
import { Suspense } from "react";
import { EventCard, EventCardSkeleton } from "@/components/event-card";
import { collectTags, getEvents } from "@/lib/events";
import { groupByMonth } from "@/lib/format";

export const metadata: Metadata = { title: "Agenda" };

export default function EventsPage({ searchParams }: PageProps<"/evenements">) {
  return (
    <div>
      <h1 className="font-display text-4xl font-semibold tracking-tight">Agenda</h1>
      <p className="mt-2 text-muted">Tous les événements à venir, du plus proche au plus lointain.</p>
      {/* searchParams et les données sont lus à la requête : tout ce qui en dépend attend derrière Suspense. */}
      <Suspense fallback={<ListSkeleton />}>
        <EventsList searchParams={searchParams} />
      </Suspense>
    </div>
  );
}

async function EventsList({ searchParams }: { searchParams: PageProps<"/evenements">["searchParams"] }) {
  const { tag: rawTag } = await searchParams;
  const tag = typeof rawTag === "string" ? rawTag : undefined;

  // Deux appels en parallèle : tous les événements (pour la liste des thèmes) et la liste filtrée.
  const [all, filtered] = await Promise.all([
    getEvents({ upcoming: true }),
    tag ? getEvents({ upcoming: true, tag }) : null,
  ]);
  const events = filtered ?? all;
  const groups = groupByMonth(events);

  return (
    <>
      <TagFilter tags={collectTags(all)} active={tag} />
      {groups.length === 0 ? (
        <p className="mt-10 rounded-lg border border-dashed border-line p-8 text-center text-muted">
          {tag ? `Aucun événement à venir sur le thème « ${tag} ».` : "Aucun événement à venir pour le moment."}
        </p>
      ) : (
        groups.map((group) => (
          <section key={group.key} aria-labelledby={`mois-${group.key}`} className="mt-10">
            <h2 id={`mois-${group.key}`} className="font-display text-xl font-semibold text-muted">
              {group.label}
            </h2>
            <div className="mt-4 grid gap-4">
              {group.items.map((event) => (
                <EventCard key={event.id} event={event} />
              ))}
            </div>
          </section>
        ))
      )}
    </>
  );
}

function TagFilter({ tags, active }: { tags: string[]; active?: string }) {
  const base = "rounded-full border px-3 py-1 text-sm transition-colors";
  const on = "border-accent bg-accent text-accent-ink";
  const off = "border-line hover:border-accent";
  return (
    <nav aria-label="Filtrer par thème" className="mt-6">
      <ul className="flex flex-wrap gap-2">
        <li>
          <Link href="/evenements" className={`${base} ${!active ? on : off}`} aria-current={!active ? "page" : undefined}>
            Tous
          </Link>
        </li>
        {tags.map((t) => (
          <li key={t}>
            <Link
              href={`/evenements?tag=${encodeURIComponent(t)}`}
              className={`${base} ${active === t ? on : off}`}
              aria-current={active === t ? "page" : undefined}
            >
              {t}
            </Link>
          </li>
        ))}
      </ul>
    </nav>
  );
}

function ListSkeleton() {
  return (
    <div className="mt-10 grid gap-4">
      <EventCardSkeleton />
      <EventCardSkeleton />
      <EventCardSkeleton />
    </div>
  );
}
