import { describe, expect, it } from "vitest";
import { columnsFor, gaugeCells, hash, layoutSeats } from "./seating";

const count = (rows: string[][], state: string) => rows.flat().filter((s) => s === state).length;

describe("layoutSeats", () => {
  it("dessine exactement la capacité, avec le bon nombre de places prises", () => {
    const { rows, columns } = layoutSeats({ capacity: 60, taken: 18, seed: "evt-1" });
    expect(columns).toBe(12);
    expect(rows.flat()).toHaveLength(60);
    expect(count(rows, "pris")).toBe(18);
  });

  it("gère un dernier rang incomplet", () => {
    const { rows } = layoutSeats({ capacity: 25, taken: 0, seed: "x" });
    expect(rows.flat()).toHaveLength(25);
    expect(rows.at(-1)).toHaveLength(25 - 12 * 2);
  });

  it("borne les places prises entre 0 et la capacité", () => {
    expect(count(layoutSeats({ capacity: 10, taken: 99, seed: "x" }).rows, "pris")).toBe(10);
    expect(count(layoutSeats({ capacity: 10, taken: -3, seed: "x" }).rows, "pris")).toBe(0);
  });

  it("marque une seule place comme la vôtre, parmi les places prises", () => {
    const { rows } = layoutSeats({ capacity: 40, taken: 7, seed: "x", includesMine: true });
    expect(count(rows, "vous")).toBe(1);
    expect(count(rows, "pris")).toBe(6);
  });

  it("remplit d'abord le devant de la salle", () => {
    const { rows } = layoutSeats({ capacity: 120, taken: 30, seed: "evt-2" });
    expect(count([rows[0]], "pris")).toBeGreaterThan(count([rows.at(-1)!], "pris"));
  });

  it("est déterministe pour une même salle", () => {
    const a = layoutSeats({ capacity: 50, taken: 20, seed: "même" });
    const b = layoutSeats({ capacity: 50, taken: 20, seed: "même" });
    expect(a).toEqual(b);
    expect(hash("a")).not.toBe(hash("b"));
  });

  it("donne à chaque siège un rang d'occupation unique", () => {
    const { order } = layoutSeats({ capacity: 30, taken: 10, seed: "x" });
    expect(new Set(order.flat()).size).toBe(30);
  });
});

describe("columnsFor", () => {
  it("adapte la largeur des rangs à la salle", () => {
    expect(columnsFor(18)).toBe(8);
    expect(columnsFor(60)).toBe(12);
    expect(columnsFor(100)).toBe(16);
    expect(columnsFor(200)).toBe(20);
  });
});

describe("gaugeCells", () => {
  it("reste proportionnelle et lisible aux extrêmes", () => {
    expect(gaugeCells(60, 0)).toBe(0);
    expect(gaugeCells(200, 1)).toBe(1); // une place prise reste visible
    expect(gaugeCells(60, 30)).toBe(10);
    expect(gaugeCells(60, 59)).toBe(19); // presque plein n'est pas complet
    expect(gaugeCells(60, 60)).toBe(20);
    expect(gaugeCells(0, 0)).toBe(0);
  });
});
