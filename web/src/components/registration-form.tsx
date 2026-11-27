"use client";

import { useActionState } from "react";
import { registrationAction, type RegistrationState } from "@/app/actions";

/** Bouton de réservation, de liste d'attente ou d'annulation pour un événement. */
export function RegistrationForm({
  eventId,
  intent,
  label,
  variant = "primary",
}: {
  eventId: string;
  intent: "register" | "waitlist" | "unregister";
  label: string;
  variant?: "primary" | "secondary";
}) {
  const [state, action, pending] = useActionState<RegistrationState, FormData>(registrationAction, {});
  const style =
    variant === "primary"
      ? "w-full bg-outremer py-3 text-outremer-encre hover:bg-encre hover:text-salle"
      : "py-2 ring-1 ring-ligne hover:ring-complet hover:text-complet";
  return (
    <form action={action}>
      <input type="hidden" name="eventId" value={eventId} />
      <input type="hidden" name="intent" value={intent} />
      <button type="submit" disabled={pending} className={`rounded-sm px-4 font-semibold disabled:opacity-60 ${style}`}>
        {pending ? "Un instant…" : label}
      </button>
      {state.error && (
        <p role="alert" className="mt-2 text-sm text-complet">
          {state.error}
        </p>
      )}
    </form>
  );
}
