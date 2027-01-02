"use client";

import { useActionState } from "react";
import type { FormState } from "@/app/actions";
import { Field, FormError, SubmitButton, TextArea, ThemePicker } from "./form-controls";

type EventFormProps = {
  save: (prev: FormState, formData: FormData) => Promise<FormState>;
  submitLabel: string;
  /** L'événement à modifier, tel que ses champs l'affichent. Absent à la création. */
  event?: { id: string; values: Record<string, string>; themes: string[] };
};

export function EventForm({ save, submitLabel, event }: EventFormProps) {
  const [state, action, pending] = useActionState<FormState, FormData>(save, {});
  const f = state.fields ?? {};
  const v = state.values ?? event?.values ?? {};
  return (
    <form action={action} className="max-w-2xl space-y-5" noValidate>
      {event && <input type="hidden" name="eventId" value={event.id} />}
      <FormError message={state.error} />
      <Field label="Titre" name="title" required maxLength={120} defaultValue={v.title} error={f.title} />
      <TextArea label="Description (facultatif)" name="description" rows={6} defaultValue={v.description} error={f.description} />
      <div className="grid gap-5 sm:grid-cols-2">
        <Field
          label="Début"
          name="startsAt"
          type="datetime-local"
          required
          hint="Heure de Luxembourg."
          defaultValue={v.startsAt}
          error={f.startsAt}
        />
        <Field
          label="Fin"
          name="endsAt"
          type="datetime-local"
          required
          hint="Heure de Luxembourg."
          defaultValue={v.endsAt}
          error={f.endsAt}
        />
        <Field label="Lieu" name="venue" required defaultValue={v.venue} error={f.venue} />
        <Field label="Ville" name="city" required defaultValue={v.city} error={f.city} />
        <Field label="Nombre de places" name="capacity" type="number" min={1} step={1} required defaultValue={v.capacity} error={f.capacity} />
      </div>
      <ThemePicker
        label="Thèmes"
        name="tags"
        hint="L'agenda se filtre par thème, et les suggestions faites aux membres s'appuient dessus."
        selected={state.themes ?? event?.themes}
        extra={event?.themes}
        error={f.tags}
      />
      <SubmitButton pending={pending}>{submitLabel}</SubmitButton>
    </form>
  );
}
