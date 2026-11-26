"use client";

import { useActionState } from "react";
import { loginAction, type FormState } from "@/app/actions";
import { Field, FormError, SubmitButton } from "./form-controls";

export function LoginForm({ next }: { next?: string }) {
  const [state, action, pending] = useActionState<FormState, FormData>(loginAction, {});
  return (
    <form action={action} className="space-y-5" noValidate>
      <FormError message={state.error} />
      <input type="hidden" name="next" value={next ?? ""} />
      <Field label="Adresse e-mail" name="email" type="email" autoComplete="email" required defaultValue={state.values?.email} />
      <Field label="Mot de passe" name="password" type="password" autoComplete="current-password" required />
      <SubmitButton pending={pending}>Se connecter</SubmitButton>
    </form>
  );
}
