import { describe, expect, it } from "vitest";
import { isoToLocal, localToIso } from "./local-time";

describe("localToIso", () => {
  it.each([
    { name: "l'hiver, une heure d'avance", value: "2026-01-15T18:30", want: "2026-01-15T17:30:00.000Z" },
    { name: "l'été, deux heures d'avance", value: "2026-07-03T18:30", want: "2026-07-03T16:30:00.000Z" },
    { name: "minuit passe à la veille en UTC", value: "2027-01-01T00:15", want: "2026-12-31T23:15:00.000Z" },
    { name: "juste avant le passage à l'heure d'été", value: "2026-03-29T01:59", want: "2026-03-29T00:59:00.000Z" },
    { name: "juste après le passage à l'heure d'été", value: "2026-03-29T03:00", want: "2026-03-29T01:00:00.000Z" },
    { name: "une heure sautée est avancée d'une heure", value: "2026-03-29T02:30", want: "2026-03-29T01:30:00.000Z" },
    { name: "juste avant le passage à l'heure d'hiver", value: "2026-10-25T01:59", want: "2026-10-24T23:59:00.000Z" },
    { name: "une heure doublée est la seconde", value: "2026-10-25T02:30", want: "2026-10-25T01:30:00.000Z" },
    { name: "vide", value: "", want: undefined },
    { name: "pas une date", value: "demain", want: undefined },
  ])("$name", ({ value, want }) => {
    expect(localToIso(value)).toBe(want);
  });
});

describe("isoToLocal", () => {
  it.each([
    { name: "l'hiver", iso: "2026-01-15T17:30:00Z", want: "2026-01-15T18:30" },
    { name: "l'été", iso: "2026-07-03T16:30:00Z", want: "2026-07-03T18:30" },
    { name: "minuit s'écrit 00, au jour suivant", iso: "2026-12-31T23:00:00Z", want: "2027-01-01T00:00" },
  ])("$name, et localToIso revient au même instant", ({ iso, want }) => {
    expect(isoToLocal(iso)).toBe(want);
    expect(localToIso(want)).toBe(new Date(iso).toISOString());
  });
});
