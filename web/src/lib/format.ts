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
  hour: "2-digit",
  minute: "2-digit",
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

/** « 09:00 – 11:00 », ou les deux dates complètes si l'événement dure plusieurs jours. */
export function formatTimeRange(startIso: string, endIso: string): string {
  const start = new Date(startIso);
  const end = new Date(endIso);
  if (keyFormat.format(start) !== keyFormat.format(end)) {
    return `du ${dayFormat.format(start)} ${timeFormat.format(start)} au ${dayFormat.format(end)} ${timeFormat.format(end)}`;
  }
  return `${timeFormat.format(start)} – ${timeFormat.format(end)}`;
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

/** « 1 place », « 60 places » */
export function pluralize(count: number, singular: string, plural = `${singular}s`): string {
  return `${count} ${count > 1 ? plural : singular}`;
}
