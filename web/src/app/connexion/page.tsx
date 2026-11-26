import type { Metadata } from "next";
import Link from "next/link";
import { Suspense } from "react";
import { LoginForm } from "@/components/login-form";

export const metadata: Metadata = { title: "Connexion" };

export default function LoginPage({ searchParams }: PageProps<"/connexion">) {
  return (
    <div className="mx-auto max-w-md">
      <h1 className="font-display text-3xl font-semibold tracking-tight">Connexion</h1>
      <p className="mt-2 text-muted">Retrouvez vos inscriptions et vos recommandations.</p>
      <div className="mt-8 rounded-lg border border-line bg-surface p-6">
        <Suspense fallback={<LoginForm />}>
          <LoginFormWithNext searchParams={searchParams} />
        </Suspense>
      </div>
      <p className="mt-6 text-sm text-muted">
        Pas encore membre ?{" "}
        <Link href="/inscription" className="text-accent underline underline-offset-4">
          Créer un compte
        </Link>
      </p>
      <p className="mt-2 text-sm text-muted">
        Pour tester : <code>demo@agora.test</code> / <code>agora-demo-2026</code>
      </p>
    </div>
  );
}

async function LoginFormWithNext({ searchParams }: { searchParams: PageProps<"/connexion">["searchParams"] }) {
  const { next } = await searchParams;
  return <LoginForm next={typeof next === "string" ? next : undefined} />;
}
