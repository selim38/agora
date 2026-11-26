"use client";

import { useActionState } from "react";
import { registrationAction, type RegistrationState } from "@/app/actions";

/** Bouton d'inscription ou de désinscription à un événement. */
export function RegistrationForm({
  eventId,
  intent,
  label,
  variant = "primary",
}: {
  eventId: string;
  intent: "register" | "unregister";
  label: string;
  variant?: "primary" | "secondary";
}) {
  const [state, action, pending] = useActionState<RegistrationState, FormData>(registrationAction, {});
  const style =
    variant === "primary"
      ? "w-full bg-accent text-accent-ink hover:opacity-90"
      : "border border-line hover:border-danger hover:text-danger";
  return (
    <form action={action}>
      <input type="hidden" name="eventId" value={eventId} />
      <input type="hidden" name="intent" value={intent} />
      <button type="submit" disabled={pending} className={`rounded-md px-4 py-2 text-sm font-medium disabled:opacity-60 ${style}`}>
        {pending ? "Un instant…" : label}
      </button>
      {state.error && (
        <p role="alert" className="mt-2 text-sm text-danger">
          {state.error}
        </p>
      )}
    </form>
  );
}
