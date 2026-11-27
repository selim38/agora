import { formatMonthYear } from "@/lib/format";
import type { Member } from "@/lib/members";

/** Le badge du membre, comme celui qu'on porte à l'accueil d'un événement. */
export function MemberBadge({ member }: { member: Member }) {
  return (
    <figure
      aria-label={`Badge de ${member.firstName} ${member.lastName}`}
      className="relative mx-auto w-full max-w-[17rem] -rotate-2 overflow-hidden rounded-xl bg-papier shadow-[0_18px_40px_-24px_var(--encre)] ring-1 ring-ligne"
    >
      {/* Fente du cordon */}
      <span aria-hidden="true" className="mx-auto mt-4 block h-2.5 w-12 rounded-full bg-salle ring-1 ring-ligne" />
      <div className="px-6 pb-5 pt-6">
        <p className="largeur-etendue text-3xl font-extrabold leading-none tracking-tight">{member.firstName}</p>
        <p className="largeur-etendue mt-1 text-xl font-semibold leading-tight">{member.lastName}</p>
        {member.company && <p className="mt-4 text-sm">{member.company}</p>}
        <p className="mt-1 text-sm text-brume">Membre depuis {formatMonthYear(member.createdAt)}</p>
        {member.interests.length > 0 && (
          <p className="mt-4 text-sm leading-relaxed text-brume">{member.interests.join(", ")}</p>
        )}
      </div>
      <figcaption className="largeur-semi bg-outremer px-6 py-2.5 text-sm font-semibold text-outremer-encre">Membre</figcaption>
    </figure>
  );
}
