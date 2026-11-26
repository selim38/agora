import type { Metadata } from "next";
import Link from "next/link";
import { SignUpForm } from "@/components/signup-form";

export const metadata: Metadata = { title: "Créer un compte" };

export default function SignUpPage() {
  return (
    <div className="mx-auto max-w-lg">
      <h1 className="font-display text-3xl font-semibold tracking-tight">Créer un compte</h1>
      <p className="mt-2 text-muted">L&apos;adhésion est gratuite dans cette démonstration.</p>
      <div className="mt-8 rounded-lg border border-line bg-surface p-6">
        <SignUpForm />
      </div>
      <p className="mt-6 text-sm text-muted">
        Déjà membre ?{" "}
        <Link href="/connexion" className="text-accent underline underline-offset-4">
          Se connecter
        </Link>
      </p>
    </div>
  );
}
