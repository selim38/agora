import { pluralize } from "@/lib/format";
import { gaugeCells } from "@/lib/seating";
import type { SeatStats } from "@/lib/members";

const CELLS = 20;

/** Jauge compacte d'une ligne d'agenda : une rangée de sièges et le nombre de places libres. */
export function SeatGauge({ capacity, stats }: { capacity: number; stats?: SeatStats }) {
  if (!stats) {
    return <p className="text-sm text-brume">{pluralize(capacity, "place")}</p>;
  }
  const filled = gaugeCells(capacity, stats.taken, CELLS);
  const free = Math.max(capacity - stats.taken, 0);
  const full = free === 0;
  return (
    <div className={full ? "salle-complete" : ""}>
      <div aria-hidden="true" className="flex gap-0.5">
        {Array.from({ length: CELLS }, (_, i) => (
          <span key={i} className="siege w-[0.42rem] border" data-etat={i < filled ? "pris" : "libre"} />
        ))}
      </div>
      <p className={`chiffres mt-1.5 text-sm ${full ? "font-semibold text-complet" : "text-brume"}`}>
        {full
          ? stats.waitlist > 0
            ? `Complet, ${stats.waitlist} en attente`
            : "Complet"
          : `${pluralize(free, "place libre", "places libres")} sur ${capacity}`}
      </p>
    </div>
  );
}
