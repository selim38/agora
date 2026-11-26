import Link from "next/link";
import type { AgoraEvent } from "@/lib/events";
import { pluralize } from "@/lib/format";
import { getCurrentMember, getRegistrations, getSeatsTaken } from "@/lib/members";
import { RegistrationForm } from "./registration-form";

/** Bloc d'inscription de la page événement : places restantes et bouton adapté à la situation du visiteur. */
export async function RegistrationPanel({ event }: { event: AgoraEvent }) {
  const [taken, current] = await Promise.all([getSeatsTaken(event.id), getCurrentMember()]);
  const remaining = taken === null ? null : Math.max(event.capacity - taken, 0);
  const started = new Date(event.startsAt) <= new Date();

  let registered = false;
  if (current) {
    const regs = await getRegistrations(current.token);
    registered = regs.ok && regs.data.some((r) => r.eventId === event.id);
  }

  return (
    <div className="space-y-3 border-t border-line pt-4">
      {remaining !== null && !started && (
        <p className="text-sm">
          {remaining === 0 ? (
            <span className="font-medium text-danger">Complet</span>
          ) : (
            <>
              <span className="font-medium">{pluralize(remaining, "place restante", "places restantes")}</span>
              <span className="text-muted"> sur {event.capacity}</span>
            </>
          )}
        </p>
      )}
      {started ? (
        <p className="text-sm text-muted">Les inscriptions sont closes.</p>
      ) : !current ? (
        <Link
          href={`/connexion?next=${encodeURIComponent(`/evenements/${event.id}`)}`}
          className="block rounded-md bg-accent px-4 py-2 text-center text-sm font-medium text-accent-ink hover:opacity-90"
        >
          Se connecter pour s&apos;inscrire
        </Link>
      ) : registered ? (
        <>
          <p className="rounded-md bg-accent-soft px-3 py-2 text-sm font-medium text-accent">Vous êtes inscrit.</p>
          <RegistrationForm eventId={event.id} intent="unregister" label="Se désinscrire" variant="secondary" />
        </>
      ) : remaining === 0 ? null : (
        <RegistrationForm eventId={event.id} intent="register" label="S'inscrire" />
      )}
    </div>
  );
}

export function RegistrationPanelSkeleton() {
  return <div className="h-20 animate-pulse rounded bg-line" aria-hidden="true" />;
}
