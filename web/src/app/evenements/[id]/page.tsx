import type { Metadata } from "next";
import Link from "next/link";
import { notFound } from "next/navigation";
import { Suspense } from "react";
import { RegistrationPanel } from "@/components/registration-panel";
import { SeatMap } from "@/components/seat-map";
import { getEvent } from "@/lib/events";
import { formatFullDate, formatTimeRange, pluralize } from "@/lib/format";

// Le titre de l'onglet reprend celui de l'événement. getEvent est dédupliqué :
// la page et les métadonnées ne font qu'un appel au service events.
export async function generateMetadata({ params }: PageProps<"/evenements/[id]">): Promise<Metadata> {
  const event = await getEvent((await params).id);
  return event ? { title: event.title, description: event.description } : { title: "Événement introuvable" };
}

export default function EventPage({ params }: PageProps<"/evenements/[id]">) {
  return (
    <div>
      <Link href="/evenements" className="text-sm font-medium underline underline-offset-4 hover:text-outremer">
        Retour à l&apos;agenda
      </Link>
      <Suspense fallback={<DetailFallback />}>
        <EventDetail params={params} />
      </Suspense>
    </div>
  );
}

async function EventDetail({ params }: { params: PageProps<"/evenements/[id]">["params"] }) {
  const { id } = await params;
  const event = await getEvent(id);
  if (!event) notFound();

  return (
    <article className="mt-8 grid gap-12 lg:grid-cols-[1fr_auto] lg:gap-16">
      <div className="max-w-2xl">
        <h1 className="largeur-etendue text-[clamp(2rem,4.5vw,3.4rem)] font-extrabold leading-[1.02] tracking-tight">
          {event.title}
        </h1>
        <dl className="mt-8 grid grid-cols-[auto_1fr] gap-x-6 gap-y-2 text-base">
          <dt className="text-brume">Date</dt>
          <dd className="first-letter:uppercase">
            <time dateTime={event.startsAt}>{formatFullDate(event.startsAt)}</time>
          </dd>
          <dt className="text-brume">Horaires</dt>
          <dd>{formatTimeRange(event.startsAt, event.endsAt)}</dd>
          <dt className="text-brume">Lieu</dt>
          <dd>
            {event.venue}, {event.city}
          </dd>
          <dt className="text-brume">Salle</dt>
          <dd>{pluralize(event.capacity, "place")}</dd>
          {event.tags.length > 0 && (
            <>
              <dt className="text-brume">Thèmes</dt>
              <dd>
                {event.tags.map((t, i) => (
                  <span key={t}>
                    {i > 0 && ", "}
                    <Link href={`/evenements?theme=${encodeURIComponent(t)}`} className="underline underline-offset-4 hover:text-outremer">
                      {t}
                    </Link>
                  </span>
                ))}
              </dd>
            </>
          )}
        </dl>
        <p className="mt-10 whitespace-pre-line text-lg leading-relaxed">{event.description}</p>
        <a
          href={`/evenements/${event.id}/agenda.ics`}
          className="mt-8 inline-block text-sm font-medium underline underline-offset-4 hover:text-outremer"
        >
          Ajouter à mon agenda (.ics)
        </a>
      </div>

      <aside aria-label="Places et inscription" className="lg:w-[26rem]">
        <Suspense fallback={<RoomFallback capacity={event.capacity} seed={event.id} />}>
          <RegistrationPanel event={event} />
        </Suspense>
      </aside>
    </article>
  );
}

function RoomFallback({ capacity, seed }: { capacity: number; seed: string }) {
  return (
    <div className="rounded-md bg-papier p-6 ring-1 ring-ligne">
      <SeatMap capacity={capacity} taken={0} seed={seed} size="lg" />
    </div>
  );
}

function DetailFallback() {
  return (
    <div className="mt-8 space-y-4" aria-hidden="true">
      <div className="h-12 w-3/4 animate-pulse rounded-sm bg-ligne/60" />
      <div className="h-24 w-full max-w-2xl animate-pulse rounded-sm bg-ligne/60" />
    </div>
  );
}
