import { describe, expect, it } from "vitest";
import {
  dateBadge,
  formatDay,
  formatFullDate,
  formatHour,
  formatMonthYear,
  formatTimeRange,
  formatWeekday,
  groupByMonth,
  pluralize,
  registrationLabel,
} from "./format";

describe("dates", () => {
  // 3 décembre 2026, 08:30 UTC = 09:30 à Luxembourg (UTC+1 en hiver)
  const start = "2026-12-03T08:30:00Z";

  it("affiche le jour en français, à l'heure de Luxembourg", () => {
    expect(formatDay(start)).toBe("jeudi 3 décembre");
    expect(formatFullDate(start)).toBe("jeudi 3 décembre 2026");
  });

  it("écrit les heures à la française", () => {
    expect(formatHour("2026-12-03T08:00:00Z")).toBe("9\u00a0h");
    expect(formatHour(start)).toBe("9\u00a0h\u00a030");
    expect(formatHour("2026-12-03T17:05:00Z")).toBe("18\u00a0h\u00a005");
  });

  it("affiche une plage horaire sur une même journée", () => {
    expect(formatTimeRange(start, "2026-12-03T10:00:00Z")).toBe("9\u00a0h\u00a030 – 11\u00a0h");
  });

  it("affiche les deux dates si l'événement dure plusieurs jours", () => {
    expect(formatTimeRange(start, "2026-12-05T17:00:00Z")).toBe(
      "du jeudi 3 décembre, 9\u00a0h\u00a030, au samedi 5 décembre, 18\u00a0h",
    );
  });

  it("donne le jour de la semaine et le mois", () => {
    expect(formatWeekday(start)).toBe("jeudi");
    expect(formatMonthYear(start)).toBe("décembre 2026");
  });

  it("prépare la pastille de date", () => {
    expect(dateBadge(start)).toEqual({ day: "3", month: "déc." });
  });

  it("tient compte du fuseau : 23:30 UTC le 31 est déjà le 1er à Luxembourg", () => {
    expect(dateBadge("2026-12-31T23:30:00Z")).toEqual({ day: "1", month: "janv." });
  });
});

describe("groupByMonth", () => {
  it("regroupe par mois en gardant l'ordre", () => {
    const groups = groupByMonth([
      { id: "a", startsAt: "2026-12-03T08:00:00Z" },
      { id: "b", startsAt: "2026-12-20T08:00:00Z" },
      { id: "c", startsAt: "2027-01-10T08:00:00Z" },
    ]);
    expect(groups.map((g) => g.label)).toEqual(["Décembre 2026", "Janvier 2027"]);
    expect(groups[0].items.map((e) => e.id)).toEqual(["a", "b"]);
  });

  it("renvoie une liste vide pour une entrée vide", () => {
    expect(groupByMonth([])).toEqual([]);
  });
});

describe("pluralize", () => {
  it("accorde au singulier et au pluriel", () => {
    expect(pluralize(1, "place")).toBe("1 place");
    expect(pluralize(60, "place")).toBe("60 places");
    expect(pluralize(0, "place")).toBe("0 place");
  });
});

describe("registrationLabel", () => {
  it.each([
    [{ status: "confirmed" as const }, "Place réservée"],
    [{ status: "waitlisted" as const, position: 2 }, "Liste d'attente, rang 2"],
    [
      { status: "confirmed" as const, promotedAt: "2026-12-03T08:30:00Z" },
      "Place attribuée le jeudi 3 décembre, depuis la liste d'attente",
    ],
  ])("%o → %s", (registration, want) => {
    expect(registrationLabel(registration)).toBe(want);
  });
});
