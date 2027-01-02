import { TIME_ZONE } from "./format";

// Le format suédois est celui d'ISO 8601, à l'espace près : « 2026-07-03 18:30:00 ».
const localFormat = new Intl.DateTimeFormat("sv-SE", { dateStyle: "short", timeStyle: "medium", timeZone: TIME_ZONE });

/** Avance de Luxembourg sur UTC à cet instant, en millisecondes : une heure l'hiver, deux l'été. */
function offsetAt(time: number): number {
  return Date.parse(`${localFormat.format(time).replace(" ", "T")}Z`) - time;
}

/**
 * Convertit la valeur d'un champ datetime-local (« 2026-07-03T18:30 », sans fuseau) en date ISO UTC, en la
 * lisant à l'heure de Luxembourg. new Date() la lirait dans le fuseau du serveur, UTC en production.
 * Renvoie undefined si la valeur est vide ou n'est pas une date.
 *
 * La nuit du changement d'heure, une heure qui n'existe pas est avancée d'une heure, et une heure qui
 * existe deux fois est la seconde (heure d'hiver).
 */
export function localToIso(value: string): string | undefined {
  const asUtc = Date.parse(`${value}Z`);
  if (Number.isNaN(asUtc)) return undefined;
  // Le décalage dépend de l'instant cherché : on le lit à un instant voisin, puis au résultat obtenu.
  const guess = asUtc - offsetAt(asUtc);
  return new Date(asUtc - offsetAt(guess)).toISOString();
}

/** L'inverse de localToIso : une date ISO en valeur de champ datetime-local, à l'heure de Luxembourg et à la minute. */
export function isoToLocal(iso: string): string {
  return localFormat.format(new Date(iso)).slice(0, "2026-07-03 18:30".length).replace(" ", "T");
}
