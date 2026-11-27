import type { CSSProperties } from "react";
import { layoutSeats } from "@/lib/seating";

type Props = {
  capacity: number;
  taken: number;
  seed: string; // identifiant de l'événement : la salle est toujours dessinée pareil
  includesMine?: boolean;
  animate?: boolean;
  size?: "md" | "lg" | "xl"; // xl : la salle en grand, sur le bandeau de l'accueil
};

/**
 * Plan de salle : une case par siège, la scène en haut, une allée au centre.
 * C'est l'élément signature d'Agora : la jauge de l'événement devient une salle qui se remplit.
 */
export function SeatMap({ capacity, taken, seed, includesMine = false, animate = false, size = "md" }: Props) {
  const { columns, rows, order } = layoutSeats({ capacity, taken, seed, includesMine });
  const half = Math.ceil(columns / 2);
  const full = taken >= capacity && capacity > 0;
  // L'animation dure au plus ~1,2 s, quelle que soit la taille de la salle.
  const step = Math.min(16, 1200 / Math.max(taken, 1));
  // Une petite salle a des sièges plus grands : le plan garde à peu près la même largeur.
  const maxRem = { 8: 1.7, 12: 1.3, 16: 1.05, 20: 0.9 }[columns] ?? 1;
  const seatWidth = {
    md: `${(maxRem * 0.6).toFixed(2)}rem`,
    lg: `clamp(0.55rem, ${(maxRem * 1.6).toFixed(2)}vw, ${maxRem}rem)`,
    xl: `clamp(0.55rem, ${(maxRem * 2).toFixed(2)}vw, ${(maxRem * 1.4).toFixed(2)}rem)`,
  }[size];

  return (
    <figure
      role="img"
      aria-label={`Plan de salle : ${Math.min(taken, capacity)} places prises sur ${capacity}${includesMine ? ", dont la vôtre" : ""}.`}
      className={`inline-flex flex-col items-center gap-3 ${full ? "salle-complete" : ""} ${animate ? "salle-anime" : ""}`}
    >
      <div aria-hidden="true" className="largeur-semi w-full rounded-sm bg-encre/90 py-1 text-center text-xs font-semibold text-salle">
        Scène
      </div>
      <div aria-hidden="true" className="flex flex-col gap-[0.3rem]">
        {rows.map((row, r) => (
          <div key={r} className="flex gap-[0.3rem]">
            {row.map((state, c) => (
              <span
                key={c}
                data-etat={state}
                className={`siege ${c === half ? "ml-[clamp(0.6rem,2vw,1.4rem)]" : ""}`}
                style={{ width: seatWidth, "--delai": `${Math.round(order[r][c] * step)}ms` } as CSSProperties}
              />
            ))}
          </div>
        ))}
      </div>
    </figure>
  );
}

/** Légende du plan, à placer sous la salle. */
export function SeatLegend({ includesMine = false, full = false }: { includesMine?: boolean; full?: boolean }) {
  const item = "inline-flex items-center gap-2";
  return (
    <ul className={`flex flex-wrap gap-x-5 gap-y-1 text-sm text-brume ${full ? "salle-complete" : ""}`}>
      <li className={item}>
        <span aria-hidden="true" className="siege w-3" data-etat="libre" />
        Libre
      </li>
      <li className={item}>
        <span aria-hidden="true" className="siege w-3" data-etat="pris" />
        Prise
      </li>
      {includesMine && (
        <li className={item}>
          <span aria-hidden="true" className="siege w-3" data-etat="vous" />
          La vôtre
        </li>
      )}
    </ul>
  );
}
