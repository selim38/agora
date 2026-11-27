// Calcul du plan de salle : fonctions pures, testées avec Vitest.
//
// Le service ne numérote pas les sièges : il compte les places prises. Le plan est donc une
// visualisation de la jauge. Pour qu'elle ressemble à une vraie salle, les places prises sont
// réparties de façon déterministe, en remplissant d'abord le devant et le centre.

export type SeatState = "libre" | "pris" | "vous";

export type SeatLayout = {
  columns: number; // sièges par rang (allée centrale comprise dans le rendu, pas dans ce nombre)
  rows: SeatState[][];
  order: number[][]; // ordre d'occupation de chaque siège, pour l'animation
};

/** Nombre de sièges par rang selon la taille de la salle. */
export function columnsFor(capacity: number): number {
  if (capacity <= 24) return 8;
  if (capacity <= 60) return 12;
  if (capacity <= 120) return 16;
  return 20;
}

/** Petit hachage déterministe (FNV-1a) : une même salle est toujours dessinée de la même façon. */
export function hash(text: string): number {
  let h = 0x811c9dc5;
  for (let i = 0; i < text.length; i++) {
    h ^= text.charCodeAt(i);
    h = Math.imul(h, 0x01000193);
  }
  return h >>> 0;
}

export function layoutSeats(options: {
  capacity: number;
  taken: number;
  seed: string;
  includesMine?: boolean;
  columns?: number;
}): SeatLayout {
  const capacity = Math.max(0, Math.floor(options.capacity));
  const taken = Math.min(Math.max(0, Math.floor(options.taken)), capacity);
  const columns = options.columns ?? columnsFor(capacity);
  const rowsCount = Math.ceil(capacity / columns);
  const center = (columns - 1) / 2;

  // Score de chaque siège : plus il est bas, plus il est pris tôt (devant, au centre, avec un peu de hasard).
  const seats: { index: number; score: number }[] = [];
  for (let i = 0; i < capacity; i++) {
    const row = Math.floor(i / columns);
    const col = i % columns;
    const noise = (hash(`${options.seed}:${i}`) % 1000) / 1000;
    seats.push({ index: i, score: row * 1.1 + Math.abs(col - center) * 0.45 + noise * 2.2 });
  }
  const byScore = [...seats].sort((a, b) => a.score - b.score || a.index - b.index);
  const rank = new Map(byScore.map((s, position) => [s.index, position]));

  const rows: SeatState[][] = [];
  const order: number[][] = [];
  for (let r = 0; r < rowsCount; r++) {
    const states: SeatState[] = [];
    const orders: number[] = [];
    for (let c = 0; c < columns && r * columns + c < capacity; c++) {
      const position = rank.get(r * columns + c) ?? 0;
      let state: SeatState = position < taken ? "pris" : "libre";
      // « Votre place » : la dernière occupée, puisque c'est la plus récente inscription.
      if (options.includesMine && taken > 0 && position === taken - 1) state = "vous";
      states.push(state);
      orders.push(position);
    }
    rows.push(states);
    order.push(orders);
  }
  return { columns, rows, order };
}

/** Jauge compacte : nombre de cases pleines sur `cells`, au moins une dès qu'une place est prise. */
export function gaugeCells(capacity: number, taken: number, cells = 20): number {
  if (capacity <= 0 || taken <= 0) return 0;
  if (taken >= capacity) return cells;
  return Math.min(cells - 1, Math.max(1, Math.round((taken / capacity) * cells)));
}
