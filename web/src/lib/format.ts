// Fonctions pures de mise en forme : aucune dépendance à Next.js, donc faciles à tester.

/** Fuseau d'affichage : les dates sont stockées en UTC par l'API et affichées à l'heure locale des événements. */
export const TIME_ZONE = "Europe/Luxembourg";

const dayFormat = new Intl.DateTimeFormat("fr-FR", {
  weekday: "long",
  day: "numeric",
  month: "long",
  timeZone: TIME_ZONE,
});
const fullFormat = new Intl.DateTimeFormat("fr-FR", {
  weekday: "long",
  day: "numeric",
  month: "long",
  year: "numeric",
  timeZone: TIME_ZONE,
});
const timeFormat = new Intl.DateTimeFormat("fr-FR", {
  hour: "numeric",
  minute: "2-digit",
  hourCycle: "h23",
  timeZone: TIME_ZONE,
});
const monthFormat = new Intl.DateTimeFormat("fr-FR", {
  month: "long",
  year: "numeric",
  timeZone: TIME_ZONE,
});
const badgeFormat = new Intl.DateTimeFormat("fr-FR", {
  day: "numeric",
  month: "short",
  timeZone: TIME_ZONE,
});
const keyFormat = new Intl.DateTimeFormat("en-CA", {
  year: "numeric",
  month: "2-digit",
  day: "2-digit",
  timeZone: TIME_ZONE,
});

function capitalize(s: string): string {
  return s.charAt(0).toUpperCase() + s.slice(1);
}

/** « jeudi 3 décembre » */
export function formatDay(iso: string): string {
  return dayFormat.format(new Date(iso));
}

/** « jeudi 3 décembre 2026 » */
export function formatFullDate(iso: string): string {
  return fullFormat.format(new Date(iso));
}

/** Heure à la française : « 9 h », « 18 h 30 » (espace insécable avant et après le h). */
export function formatHour(iso: string): string {
  const parts = timeFormat.formatToParts(new Date(iso));
  const hour = Number(parts.find((p) => p.type === "hour")?.value ?? 0);
  const minute = parts.find((p) => p.type === "minute")?.value ?? "00";
  return minute === "00" ? `${hour}\u00a0h` : `${hour}\u00a0h\u00a0${minute}`;
}

/** « 9 h – 11 h 30 », ou les deux dates si l'événement dure plusieurs jours. */
export function formatTimeRange(startIso: string, endIso: string): string {
  const start = new Date(startIso);
  const end = new Date(endIso);
  if (keyFormat.format(start) !== keyFormat.format(end)) {
    return `du ${dayFormat.format(start)}, ${formatHour(startIso)}, au ${dayFormat.format(end)}, ${formatHour(endIso)}`;
  }
  return `${formatHour(startIso)} – ${formatHour(endIso)}`;
}

/** Jour de la semaine seul : « lundi ». */
export function formatWeekday(iso: string): string {
  return new Intl.DateTimeFormat("fr-FR", { weekday: "long", timeZone: TIME_ZONE }).format(new Date(iso));
}

/** Pastille de date : { day: "3", month: "déc." } */
export function dateBadge(iso: string): { day: string; month: string } {
  const parts = badgeFormat.formatToParts(new Date(iso));
  return {
    day: parts.find((p) => p.type === "day")?.value ?? "",
    month: parts.find((p) => p.type === "month")?.value ?? "",
  };
}

/** Regroupe des éléments datés par mois, dans l'ordre reçu (l'API les trie déjà par date). */
export function groupByMonth<T extends { startsAt: string }>(
  items: T[],
): { key: string; label: string; items: T[] }[] {
  const groups: { key: string; label: string; items: T[] }[] = [];
  for (const item of items) {
    const date = new Date(item.startsAt);
    const key = keyFormat.format(date).slice(0, 7); // AAAA-MM
    let group = groups.at(-1);
    if (!group || group.key !== key) {
      group = { key, label: capitalize(monthFormat.format(date)), items: [] };
      groups.push(group);
    }
    group.items.push(item);
  }
  return groups;
}

/** « membre depuis novembre 2026 » */
export function formatMonthYear(iso: string): string {
  return monthFormat.format(new Date(iso));
}

/** « 1 place », « 60 places » */
export function pluralize(count: number, singular: string, plural = `${singular}s`): string {
  return `${count} ${count > 1 ? plural : singular}`;
}

/** État d'une inscription dans « Mon espace » : réservée, attribuée depuis la liste d'attente, ou en attente. */
export function registrationLabel(r: { status: "confirmed" | "waitlisted"; position?: number; promotedAt?: string }): string {
  if (r.status === "waitlisted") return `Liste d'attente, rang ${r.position}`;
  if (r.promotedAt) return `Place attribuée le ${formatDay(r.promotedAt)}, depuis la liste d'attente`;
  return "Place réservée";
}
