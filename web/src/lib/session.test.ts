import { describe, expect, it, vi } from "vitest";

// session.ts importe « server-only » et next/headers, qu'on neutralise : on ne teste ici que la fonction pure.
vi.mock("server-only", () => ({}));
vi.mock("next/headers", () => ({ cookies: vi.fn() }));

const { safeNextPath } = await import("./session");

describe("safeNextPath", () => {
  it("accepte un chemin interne, avec ses paramètres", () => {
    expect(safeNextPath("/evenements/abc")).toBe("/evenements/abc");
    expect(safeNextPath("/evenements?tag=finance")).toBe("/evenements?tag=finance");
  });

  it.each([
    ["URL absolue", "https://site-malveillant.test"],
    ["URL relative au protocole", "//site-malveillant.test"],
    ["barre oblique inversée", "/\\site-malveillant.test"],
    ["tabulation", "/\t/site-malveillant.test"],
    ["retour à la ligne", "/\n/site-malveillant.test"],
    ["chemin relatif", "evenements"],
    ["valeur absente", null],
  ])("refuse %s", (_, value) => {
    expect(safeNextPath(value)).toBe("/mon-espace");
  });
});
