import Link from "next/link";
import { notFound } from "next/navigation";
import { Suspense } from "react";
import { RegistrationPanel, RegistrationPanelSkeleton } from "@/components/registration-panel";
import { TagList } from "@/components/tag-list";
import { getEvent } from "@/lib/events";
import { formatFullDate, formatTimeRange, pluralize } from "@/lib/format";

export default function EventPage({ params }: PageProps<"/evenements/[id]">) {
  return (
    <div>
      <Link href="/evenements" className="text-sm text-muted hover:text-accent">
        ← Retour à l&apos;agenda
      </Link>
      <Suspense fallback={<DetailSkeleton />}>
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
    <article className="mt-6 grid gap-10 md:grid-cols-[1fr_18rem]">
      <div>
        <TagList tags={event.tags} />
        <h1 className="mt-4 font-display text-4xl font-semibold leading-tight tracking-tight">{event.title}</h1>
        <p className="mt-6 whitespace-pre-line text-lg leading-relaxed">{event.description}</p>
      </div>
      <aside className="h-fit rounded-lg border border-line bg-surface p-5">
        <dl className="space-y-4 text-sm">
          <div>
            <dt className="text-muted">Date</dt>
            <dd className="mt-0.5 font-medium first-letter:uppercase">
              <time dateTime={event.startsAt}>{formatFullDate(event.startsAt)}</time>
            </dd>
          </div>
          <div>
            <dt className="text-muted">Horaires</dt>
            <dd className="mt-0.5 font-medium">{formatTimeRange(event.startsAt, event.endsAt)}</dd>
          </div>
          <div>
            <dt className="text-muted">Lieu</dt>
            <dd className="mt-0.5 font-medium">
              {event.venue}, {event.city}
            </dd>
          </div>
          <div>
            <dt className="text-muted">Capacité</dt>
            <dd className="mt-0.5 font-medium">{pluralize(event.capacity, "place")}</dd>
          </div>
        </dl>
        <div className="mt-5">
          <Suspense fallback={<RegistrationPanelSkeleton />}>
            <RegistrationPanel event={event} />
          </Suspense>
        </div>
      </aside>
    </article>
  );
}

function DetailSkeleton() {
  return (
    <div className="mt-6 space-y-4" aria-hidden="true">
      <div className="h-6 w-32 animate-pulse rounded bg-line" />
      <div className="h-10 w-3/4 animate-pulse rounded bg-line" />
      <div className="h-24 w-full animate-pulse rounded bg-line" />
    </div>
  );
}
