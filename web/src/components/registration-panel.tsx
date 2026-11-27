import Link from "next/link";
import type { AgoraEvent } from "@/lib/events";
import { pluralize } from "@/lib/format";
import { getCurrentMember, getRegistrations, getSeatStats, type Registration } from "@/lib/members";
import { RegistrationForm } from "./registration-form";
import { SeatLegend, SeatMap } from "./seat-map";

/** Plan de salle de l'événement et action adaptée à la situation du visiteur. */
export async function RegistrationPanel({ event }: { event: AgoraEvent }) {
  const [statsMap, current] = await Promise.all([getSeatStats([event.id]), getCurrentMember()]);
  const stats = statsMap.get(event.id);
  const taken = stats?.taken ?? 0;
  const free = Math.max(event.capacity - taken, 0);
  const started = new Date(event.startsAt) <= new Date();

  let mine: Registration | undefined;
  if (current) {
    const regs = await getRegistrations(current.token);
    mine = regs.ok ? regs.data.find((r) => r.eventId === event.id) : undefined;
  }
  const confirmed = mine?.status === "confirmed";

  return (
    <div className="rounded-md bg-papier p-6 ring-1 ring-ligne">
      <div className="flex justify-center">
        <SeatMap capacity={event.capacity} taken={taken} seed={event.id} includesMine={confirmed} animate size="lg" />
      </div>
      <div className="mt-5">
        <SeatLegend includesMine={confirmed} full={free === 0} />
      </div>

      <div className="mt-6 border-t border-ligne pt-5">
        {stats && !started && (
          <p className="chiffres largeur-semi text-xl font-bold">
            {free === 0 ? (
              <span className="text-complet">Complet</span>
            ) : (
              <>{pluralize(free, "place libre", "places libres")}</>
            )}
            <span className="ml-2 text-base font-normal text-brume">sur {event.capacity}</span>
          </p>
        )}
        {stats && stats.waitlist > 0 && !started && (
          <p className="mt-1 text-sm text-brume">{pluralize(stats.waitlist, "personne", "personnes")} en liste d&apos;attente</p>
        )}

        <div className="mt-5">
          {started ? (
            <p className="text-brume">Les inscriptions sont closes : l&apos;événement a commencé.</p>
          ) : !current ? (
            <Link
              href={`/connexion?next=${encodeURIComponent(`/evenements/${event.id}`)}`}
              className="block rounded-sm bg-outremer px-4 py-3 text-center font-semibold text-outremer-encre hover:bg-encre hover:text-salle"
            >
              Se connecter pour s&apos;inscrire
            </Link>
          ) : confirmed ? (
            <div className="space-y-3">
              <p className="font-medium">Votre place est réservée.</p>
              <RegistrationForm eventId={event.id} intent="unregister" label="Libérer ma place" variant="secondary" />
            </div>
          ) : mine?.status === "waitlisted" ? (
            <div className="space-y-3">
              <p className="font-medium">
                Vous êtes en liste d&apos;attente, au rang {mine.position}. Vous serez inscrit automatiquement si une place se
                libère.
              </p>
              <RegistrationForm eventId={event.id} intent="unregister" label="Quitter la liste d'attente" variant="secondary" />
            </div>
          ) : free === 0 ? (
            <RegistrationForm eventId={event.id} intent="waitlist" label="Rejoindre la liste d'attente" />
          ) : (
            <RegistrationForm eventId={event.id} intent="register" label="Réserver ma place" />
          )}
        </div>
      </div>
    </div>
  );
}
