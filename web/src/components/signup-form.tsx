"use client";

import { useActionState } from "react";
import { signUpAction, type FormState } from "@/app/actions";
import { Field, FormError, SubmitButton, ThemePicker } from "./form-controls";

export function SignUpForm() {
  const [state, action, pending] = useActionState<FormState, FormData>(signUpAction, {});
  const f = state.fields ?? {};
  const v = state.values ?? {};
  return (
    <form action={action} className="space-y-5" noValidate>
      <FormError message={state.error} />
      <div className="grid gap-5 sm:grid-cols-2">
        <Field label="Prénom" name="firstName" autoComplete="given-name" required defaultValue={v.firstName} error={f.firstName} />
        <Field label="Nom" name="lastName" autoComplete="family-name" required defaultValue={v.lastName} error={f.lastName} />
      </div>
      <Field label="Entreprise (facultatif)" name="company" autoComplete="organization" defaultValue={v.company} error={f.company} />
      <Field label="Adresse e-mail" name="email" type="email" autoComplete="email" required defaultValue={v.email} error={f.email} />
      <Field
        label="Mot de passe"
        name="password"
        type="password"
        autoComplete="new-password"
        required
        minLength={10}
        hint="10 caractères minimum."
        error={f.password}
      />
      <ThemePicker
        label="Thèmes qui vous intéressent"
        name="interests"
        hint="Ils servent à vous suggérer des événements."
        selected={state.themes}
        error={f.interests}
      />
      <SubmitButton pending={pending}>Créer mon compte</SubmitButton>
    </form>
  );
}
