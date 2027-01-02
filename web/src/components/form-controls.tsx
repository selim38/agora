import type { InputHTMLAttributes, ReactNode, TextareaHTMLAttributes } from "react";
import { INTERESTS } from "@/lib/interests";

type LabelProps = {
  label: string;
  name: string;
  error?: string;
  hint?: string;
};

/** Attributs communs à tous les champs : l'aide et l'erreur leur sont reliées. */
function controlProps({ name, error, hint }: LabelProps) {
  return {
    id: name,
    name,
    "aria-invalid": error ? true : undefined,
    "aria-describedby": [hint && `${name}-aide`, error && `${name}-erreur`].filter(Boolean).join(" ") || undefined,
    className:
      "mt-1.5 block w-full rounded-sm border-b-2 border-ligne bg-salle px-3 py-2.5 focus:border-outremer focus:outline-none aria-invalid:border-complet",
  };
}

function Labelled({ label, name, error, hint, children }: LabelProps & { children: ReactNode }) {
  return (
    <div>
      <label htmlFor={name} className="block font-medium">
        {label}
      </label>
      {children}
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

/** Champ de formulaire accessible : libellé associé, aide et erreur reliées au champ. */
export function Field({ label, name, error, hint, ...input }: LabelProps & InputHTMLAttributes<HTMLInputElement>) {
  const field = { label, name, error, hint };
  return (
    <Labelled {...field}>
      <input {...controlProps(field)} {...input} />
    </Labelled>
  );
}

/** Le même champ, sur plusieurs lignes. */
export function TextArea({ label, name, error, hint, ...area }: LabelProps & TextareaHTMLAttributes<HTMLTextAreaElement>) {
  const field = { label, name, error, hint };
  return (
    <Labelled {...field}>
      <textarea {...controlProps(field)} {...area} />
    </Labelled>
  );
}

type ThemePickerProps = LabelProps & {
  selected?: string[];
  /** Thèmes à proposer en plus : ceux d'un événement créé par l'API peuvent sortir de la liste. */
  extra?: string[];
};

/** Thèmes à cocher : les intérêts d'un membre et les tags d'un événement viennent de la même liste. */
export function ThemePicker({ label, name, error, hint, selected = [], extra = [] }: ThemePickerProps) {
  return (
    <fieldset>
      <legend className="font-medium">{label}</legend>
      {hint && <p className="mt-1 text-sm text-brume">{hint}</p>}
      <div className="mt-3 flex flex-wrap gap-2">
        {[...new Set([...INTERESTS, ...extra])].map((theme) => (
          <label
            key={theme}
            className="cursor-pointer rounded-sm bg-salle px-3 py-1.5 text-sm ring-1 ring-ligne hover:ring-encre has-checked:bg-encre has-checked:text-salle has-checked:ring-encre has-focus-visible:outline-2 has-focus-visible:outline-outremer"
          >
            <input type="checkbox" name={name} value={theme} defaultChecked={selected.includes(theme)} className="sr-only" />
            {theme}
          </label>
        ))}
      </div>
      {error && <p className="mt-1.5 text-sm font-medium text-complet">{error}</p>}
    </fieldset>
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
