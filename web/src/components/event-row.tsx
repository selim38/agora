import Link from "next/link";
import type { ReactNode } from "react";
import type { AgoraEvent } from "@/lib/events";
import { dateBadge, formatTimeRange, formatWeekday } from "@/lib/format";
import type { SeatStats } from "@/lib/members";
import { SeatGauge } from "./seat-gauge";

/**
 * Ligne d'agenda : la date en grands chiffres condensés, comme sur un programme de salle,
 * puis le titre, le lieu et la jauge. Toute la ligne est cliquable grâce au lien du titre.
 */
export function EventRow({
  event,
  stats,
  aside,
  compact = false,
}: {
  event: AgoraEvent;
  stats?: SeatStats;
  aside?: ReactNode;
  compact?: boolean; // sans colonne « lieu », pour les colonnes étroites
}) {
  const badge = dateBadge(event.startsAt);
  const columns = compact
    ? "sm:grid-cols-[5.5rem_1fr_11rem]"
    : "sm:grid-cols-[5.5rem_1fr_11rem] md:grid-cols-[5.5rem_1fr_13rem_11rem]";
  return (
    <article className={`group relative grid grid-cols-[4.5rem_1fr] gap-x-5 gap-y-3 border-t border-ligne py-5 ${columns}`}>
      <time dateTime={event.startsAt} className="row-span-2 flex flex-col leading-none sm:row-span-1">
        <span className="largeur-condensee chiffres text-5xl font-bold tracking-tight sm:text-6xl">{badge.day}</span>
        <span className="mt-1 text-sm text-brume">{badge.month.replace(".", "")}</span>
      </time>

      <div className="min-w-0">
        <h3 className="largeur-semi text-lg font-semibold leading-snug sm:text-xl">
          <Link
            href={`/evenements/${event.id}`}
            className="decoration-outremer decoration-2 underline-offset-4 after:absolute after:inset-0 group-hover:underline"
          >
            {event.title}
          </Link>
        </h3>
        <p className="mt-1 text-sm text-brume first-letter:uppercase">
          {formatWeekday(event.startsAt)}, {formatTimeRange(event.startsAt, event.endsAt)}
        </p>
        <p className={`mt-0.5 text-sm text-brume ${compact ? "" : "md:hidden"}`}>
          {event.venue}, {event.city}
        </p>
      </div>

      <p className={`hidden text-sm ${compact ? "" : "md:block"}`}>
        {event.venue}
        <br />
        <span className="text-brume">{event.city}</span>
      </p>

      <div className="col-start-2 sm:col-start-auto">{aside ?? <SeatGauge capacity={event.capacity} stats={stats} />}</div>
    </article>
  );
}

export function EventRowSkeleton() {
  return (
    <div aria-hidden="true" className="grid grid-cols-[4.5rem_1fr] gap-5 border-t border-ligne py-5 sm:grid-cols-[5.5rem_1fr]">
      <div className="h-14 w-12 animate-pulse rounded-sm bg-ligne/60" />
      <div className="space-y-2">
        <div className="h-5 w-2/3 animate-pulse rounded-sm bg-ligne/60" />
        <div className="h-4 w-1/3 animate-pulse rounded-sm bg-ligne/60" />
      </div>
    </div>
  );
}
