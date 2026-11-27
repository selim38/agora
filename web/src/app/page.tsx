import Link from "next/link";
import { Suspense } from "react";
import { EventRow, EventRowSkeleton } from "@/components/event-row";
import { SeatMap } from "@/components/seat-map";
import { getEvents, type AgoraEvent } from "@/lib/events";
import { formatHour, formatWeekday, dateBadge, pluralize } from "@/lib/format";
import { getSeatStats } from "@/lib/members";

// Le texte de l'accueil est prérendu (statique). La salle du prochain événement et la liste
// sont chargées à chaque requête, derrière des <Suspense> : la page s'affiche tout de suite.
export default function HomePage() {
  return (
    <div className="space-y-20">
      <section className="grid items-center gap-12 lg:grid-cols-[1.3fr_1fr]">
        <div>
          <h1 className="largeur-etendue text-balance text-[clamp(2.3rem,5vw,4.1rem)] font-extrabold leading-[0.98] tracking-tight">
            Chaque rendez-vous a ses places. Prenez la vôtre.
          </h1>
          <p className="mt-6 max-w-xl text-lg leading-relaxed text-brume">
            Conférences, ateliers et afterworks réservés aux membres du réseau. Les places sont comptées à chaque
            inscription&nbsp;; quand la salle est pleine, la liste d&apos;attente prend le relais.
          </p>
          <div className="mt-8 flex flex-wrap items-center gap-5">
            <Link
              href="/evenements"
              className="rounded-sm bg-outremer px-5 py-3 font-semibold text-outremer-encre hover:bg-encre hover:text-salle"
            >
              Voir l&apos;agenda
            </Link>
            <Link href="/inscription" className="font-medium underline decoration-2 underline-offset-4 hover:text-outremer">
              Devenir membre
            </Link>
          </div>
        </div>

        <Suspense fallback={<RoomFallback />}>
          <NextRoom />
        </Suspense>
      </section>

      <section aria-labelledby="prochains">
        <div className="flex items-baseline justify-between gap-4">
          <h2 id="prochains" className="largeur-semi text-2xl font-bold">
            Prochains rendez-vous
          </h2>
          <Link href="/evenements" className="text-sm font-medium underline underline-offset-4 hover:text-outremer">
            Tout l&apos;agenda
          </Link>
        </div>
        <div className="mt-6 border-b border-ligne">
          <Suspense fallback={<RowsFallback />}>
            <NextEvents />
          </Suspense>
        </div>
      </section>
    </div>
  );
}

async function upcoming(): Promise<AgoraEvent[] | null> {
  try {
    return await getEvents({ upcoming: true });
  } catch {
    return null; // une panne du service ne doit pas masquer toute la page
  }
}

/** La salle du prochain événement, qui se remplit au chargement. */
async function NextRoom() {
  const events = await upcoming();
  const next = events?.[0];
  if (!next) return <RoomFallback message="Aucun événement à venir pour le moment." />;
  const stats = (await getSeatStats([next.id])).get(next.id);
  const taken = stats?.taken ?? 0;
  const badge = dateBadge(next.startsAt);

  return (
    <Link
      href={`/evenements/${next.id}`}
      className="group flex flex-col items-center gap-5 rounded-md bg-papier p-6 ring-1 ring-ligne hover:ring-outremer sm:p-8"
    >
      <SeatMap capacity={next.capacity} taken={taken} seed={next.id} animate size="lg" />
      <div className="w-full">
        <p className="text-sm text-brume">
          Prochain rendez-vous, {formatWeekday(next.startsAt)} {badge.day} {badge.month.replace(".", "")} à{" "}
          {formatHour(next.startsAt)}
        </p>
        <p className="largeur-semi mt-1 text-lg font-semibold leading-snug decoration-outremer decoration-2 underline-offset-4 group-hover:underline">
          {next.title}
        </p>
        <p className="chiffres mt-1 text-sm">
          {pluralize(Math.max(next.capacity - taken, 0), "place libre", "places libres")} sur {next.capacity}
        </p>
      </div>
    </Link>
  );
}

function RoomFallback({ message }: { message?: string }) {
  return (
    <div className="flex flex-col items-center gap-5 rounded-md bg-papier p-6 ring-1 ring-ligne sm:p-8">
      <SeatMap capacity={60} taken={0} seed="vide" size="lg" />
      <p className="w-full text-sm text-brume">{message ?? "Ouverture de la salle…"}</p>
    </div>
  );
}

async function NextEvents() {
  const events = await upcoming();
  if (events === null) return <p className="border-t border-ligne py-6 text-brume">L&apos;agenda ne répond pas. Rechargez la page dans un instant.</p>;
  if (events.length === 0) return <p className="border-t border-ligne py-6 text-brume">Aucun événement à venir pour le moment.</p>;
  const list = events.slice(1, 5);
  const stats = await getSeatStats(list.map((e) => e.id));
  return list.map((event) => <EventRow key={event.id} event={event} stats={stats.get(event.id)} />);
}

function RowsFallback() {
  return (
    <>
      <EventRowSkeleton />
      <EventRowSkeleton />
      <EventRowSkeleton />
    </>
  );
}
