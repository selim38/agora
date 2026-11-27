import type { Metadata } from "next";
import Link from "next/link";
import { notFound } from "next/navigation";
import { Suspense } from "react";
import { ACheval, Bandeau, Contenu } from "@/components/bandeau";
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
    <Suspense fallback={<DetailFallback />}>
      <EventDetail params={params} />
    </Suspense>
  );
}

function BackLink() {
  return (
    <Link href="/evenements" className="text-sm font-medium underline underline-offset-4">
      Retour à l&apos;agenda
    </Link>
  );
}

async function EventDetail({ params }: { params: PageProps<"/evenements/[id]">["params"] }) {
  const { id } = await params;
  const event = await getEvent(id);
  if (!event) notFound();

  // Le bandeau porte ce qu'on lit sur une affiche (titre, date, lieu) ; le panneau de réservation
  // est posé à cheval, le détail vient dessous.
  return (
    <article>
      <Bandeau className="grid gap-10 lg:grid-cols-[1fr_26rem] lg:gap-16">
        <div className="max-w-2xl">
          <BackLink />
          <h1 className="largeur-etendue mt-8 text-[clamp(2rem,4.5vw,3.4rem)] font-extrabold leading-[1.02] tracking-tight">
            {event.title}
          </h1>
          <p className="largeur-semi mt-8 text-xl font-semibold first-letter:uppercase">
            <time dateTime={event.startsAt}>{formatFullDate(event.startsAt)}</time>,{" "}
            <span className="whitespace-nowrap">{formatTimeRange(event.startsAt, event.endsAt)}</span>
          </p>
          <p className="mt-1 text-lg text-brume">
            {event.venue}, {event.city}
          </p>
        </div>
        <ACheval>
          <aside aria-label="Places et inscription">
            <Suspense fallback={<RoomFallback capacity={event.capacity} seed={event.id} />}>
              <RegistrationPanel event={event} />
            </Suspense>
          </aside>
        </ACheval>
      </Bandeau>

      <Contenu className="grid gap-12 lg:grid-cols-[1fr_26rem] lg:gap-16">
        <div className="max-w-2xl">
          <dl className="grid grid-cols-[auto_1fr] gap-x-6 gap-y-2 text-base">
            <dt className="text-brume">Salle</dt>
            <dd>{pluralize(event.capacity, "place")}</dd>
            {event.tags.length > 0 && (
              <>
                <dt className="text-brume">Thèmes</dt>
                <dd>
                  {event.tags.map((t, i) => (
                    <span key={t}>
                      {i > 0 && ", "}
                      <Link
                        href={`/evenements?theme=${encodeURIComponent(t)}`}
                        className="underline underline-offset-4 hover:text-outremer"
                      >
                        {t}
                      </Link>
                    </span>
                  ))}
                </dd>
              </>
            )}
          </dl>
          <p className="mt-8 whitespace-pre-line text-lg leading-relaxed">{event.description}</p>
          <a
            href={`/evenements/${event.id}/agenda.ics`}
            className="mt-8 inline-block text-sm font-medium underline underline-offset-4 hover:text-outremer"
          >
            Ajouter à mon agenda (.ics)
          </a>
        </div>
      </Contenu>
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
    <Bandeau>
      <BackLink />
      <div className="mt-8 space-y-4" aria-hidden="true">
        <div className="h-12 w-3/4 max-w-2xl animate-pulse rounded-sm bg-ligne/30" />
        <div className="h-12 w-1/2 max-w-xl animate-pulse rounded-sm bg-ligne/30" />
      </div>
    </Bandeau>
  );
}
