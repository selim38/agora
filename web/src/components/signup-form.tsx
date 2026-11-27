"use client";

import { useActionState } from "react";
import { signUpAction, type FormState } from "@/app/actions";
import { INTERESTS } from "@/lib/interests";
import { Field, FormError, SubmitButton } from "./form-controls";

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
      <fieldset>
        <legend className="font-medium">Thèmes qui vous intéressent</legend>
        <p className="mt-1 text-sm text-brume">Ils servent à vous suggérer des événements.</p>
        <div className="mt-3 flex flex-wrap gap-2">
          {INTERESTS.map((interest) => (
            <label
              key={interest}
              className="cursor-pointer rounded-sm bg-salle px-3 py-1.5 text-sm ring-1 ring-ligne hover:ring-encre has-checked:bg-encre has-checked:text-salle has-checked:ring-encre has-focus-visible:outline-2 has-focus-visible:outline-outremer"
            >
              <input type="checkbox" name="interests" value={interest} className="sr-only" />
              {interest}
            </label>
          ))}
        </div>
        {f.interests && <p className="mt-1.5 text-sm font-medium text-complet">{f.interests}</p>}
      </fieldset>
      <SubmitButton pending={pending}>Créer mon compte</SubmitButton>
    </form>
  );
}
