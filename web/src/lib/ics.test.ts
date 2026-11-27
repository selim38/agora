import { describe, expect, it } from "vitest";
import { buildIcs, icsDate, icsEscape, icsFold } from "./ics";

describe("iCalendar", () => {
  it("formate les dates en UTC", () => {
    expect(icsDate("2026-12-03T08:30:00.000Z")).toBe("20261203T083000Z");
  });

  it("échappe les caractères spéciaux", () => {
    expect(icsEscape("Halle, Luxembourg; 2e étage\nentrée B \\ côté")).toBe(
      "Halle\\, Luxembourg\\; 2e étage\\nentrée B \\\\ côté",
    );
  });

  it("replie les lignes longues à 75 octets sans couper un caractère accentué", () => {
    const folded = icsFold("DESCRIPTION:" + "é".repeat(60));
    const lines = folded.split("\r\n");
    expect(lines.length).toBeGreaterThan(1);
    for (const line of lines) expect(new TextEncoder().encode(line).length).toBeLessThanOrEqual(75);
    expect(lines.slice(1).every((l) => l.startsWith(" "))).toBe(true);
    expect(folded.replace(/\r\n /g, "")).toBe("DESCRIPTION:" + "é".repeat(60));
  });

  it("produit un VEVENT complet avec des fins de ligne CRLF", () => {
    const ics = buildIcs(
      {
        id: "abc",
        title: "Atelier : l'IA, sans équipe technique",
        description: "Cas pratiques.",
        startsAt: "2026-12-03T14:00:00Z",
        endsAt: "2026-12-03T17:00:00Z",
        location: "Espace Cardinal, Esch-sur-Alzette",
        url: "https://agora.example/evenements/abc",
      },
      new Date("2026-11-27T10:00:00Z"),
    );
    expect(ics).toContain("UID:abc@agora\r\n");
    expect(ics).toContain("DTSTART:20261203T140000Z\r\n");
    expect(ics).toContain("SUMMARY:Atelier : l'IA\\, sans équipe technique\r\n");
    expect(ics.startsWith("BEGIN:VCALENDAR\r\n")).toBe(true);
    expect(ics.endsWith("END:VCALENDAR\r\n")).toBe(true);
    expect(ics.replace(/\r\n/g, "")).not.toMatch(/\n/);
  });
});
