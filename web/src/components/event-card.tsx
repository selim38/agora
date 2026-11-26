import Link from "next/link";
import type { AgoraEvent } from "@/lib/events";
import { dateBadge, formatDay, formatTimeRange } from "@/lib/format";
import { TagList } from "./tag-list";

/** Carte d'un événement dans une liste. Toute la carte est cliquable via le lien du titre. */
export function EventCard({ event }: { event: AgoraEvent }) {
  const badge = dateBadge(event.startsAt);
  return (
    <article className="relative flex gap-5 rounded-lg border border-line bg-surface p-5 transition-colors hover:border-accent">
      <time
        dateTime={event.startsAt}
        className="flex h-16 w-14 shrink-0 flex-col items-center justify-center rounded-md bg-accent-soft text-accent"
      >
        <span className="font-display text-2xl font-semibold leading-none">{badge.day}</span>
        <span className="text-xs uppercase tracking-wide">{badge.month}</span>
      </time>
      <div className="min-w-0 flex-1">
        <h3 className="font-display text-lg font-semibold leading-snug">
          <Link href={`/evenements/${event.id}`} className="after:absolute after:inset-0">
            {event.title}
          </Link>
        </h3>
        <p className="mt-1 text-sm text-muted">
          <span className="first-letter:uppercase">{formatDay(event.startsAt)}</span>
          {" · "}
          {formatTimeRange(event.startsAt, event.endsAt)}
          {" · "}
          {event.venue}, {event.city}
        </p>
        <TagList tags={event.tags} className="mt-3" />
      </div>
    </article>
  );
}

export function EventCardSkeleton() {
  return (
    <div className="flex gap-5 rounded-lg border border-line bg-surface p-5" aria-hidden="true">
      <div className="h-16 w-14 shrink-0 animate-pulse rounded-md bg-line" />
      <div className="flex-1 space-y-3">
        <div className="h-5 w-2/3 animate-pulse rounded bg-line" />
        <div className="h-4 w-1/2 animate-pulse rounded bg-line" />
      </div>
    </div>
  );
}
