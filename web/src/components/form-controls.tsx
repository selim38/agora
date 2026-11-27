import type { InputHTMLAttributes, ReactNode } from "react";

type FieldProps = InputHTMLAttributes<HTMLInputElement> & {
  label: string;
  name: string;
  error?: string;
  hint?: string;
};

/** Champ de formulaire accessible : libellé associé, aide et erreur reliées au champ. */
export function Field({ label, name, error, hint, ...input }: FieldProps) {
  const describedBy = [hint && `${name}-aide`, error && `${name}-erreur`].filter(Boolean).join(" ") || undefined;
  return (
    <div>
      <label htmlFor={name} className="block font-medium">
        {label}
      </label>
      <input
        id={name}
        name={name}
        aria-invalid={error ? true : undefined}
        aria-describedby={describedBy}
        className="mt-1.5 block w-full rounded-sm border-b-2 border-ligne bg-salle px-3 py-2.5 focus:border-outremer focus:outline-none aria-invalid:border-complet"
        {...input}
      />
      {hint && (
        <p id={`${name}-aide`} className="mt-1.5 text-sm text-brume">
          {hint}
        </p>
      )}
      {error && (
        <p id={`${name}-erreur`} className="mt-1.5 text-sm font-medium text-complet">
          {error}
        </p>
      )}
    </div>
  );
}

export function FormError({ message }: { message?: string }) {
  if (!message) return null;
  return (
    <p role="alert" className="border-l-4 border-complet bg-salle px-4 py-3 text-sm font-medium">
      {message}
    </p>
  );
}

export function SubmitButton({ pending, children }: { pending: boolean; children: ReactNode }) {
  return (
    <button
      type="submit"
      disabled={pending}
      className="w-full rounded-sm bg-outremer px-4 py-3 font-semibold text-outremer-encre hover:bg-encre hover:text-salle disabled:opacity-60"
    >
      {pending ? "Un instant…" : children}
    </button>
  );
}
