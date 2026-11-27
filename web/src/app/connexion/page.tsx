import type { Metadata } from "next";
import Link from "next/link";
import { Suspense } from "react";
import { ACheval, Bandeau, Contenu } from "@/components/bandeau";
import { LoginForm } from "@/components/login-form";

export const metadata: Metadata = { title: "Connexion" };

export default function LoginPage({ searchParams }: PageProps<"/connexion">) {
  return (
    <>
      <Bandeau className="grid gap-10 lg:grid-cols-[1fr_26rem] lg:gap-16">
        <div className="lg:pb-10">
          <h1 className="largeur-etendue text-[clamp(2.4rem,5vw,3.8rem)] font-extrabold leading-none tracking-tight">Connexion</h1>
          <p className="mt-4 max-w-md text-lg text-brume">
            Retrouvez vos places réservées, votre rang en liste d&apos;attente et vos suggestions.
          </p>
          <p className="mt-8 text-sm text-brume">
            Pour tester : <span className="font-medium text-encre">demo@agora.test</span>, mot de passe{" "}
            <span className="font-medium text-encre">agora-demo-2026</span>
          </p>
        </div>
        <ACheval>
          <div className="rounded-md bg-papier p-6 ring-1 ring-ligne sm:p-8">
            <Suspense fallback={<LoginForm />}>
              <LoginFormWithNext searchParams={searchParams} />
            </Suspense>
          </div>
        </ACheval>
      </Bandeau>
      <Contenu>
        <p className="text-sm text-brume">
          Pas encore membre ?{" "}
          <Link href="/inscription" className="font-medium text-encre underline underline-offset-4">
            Créer un compte
          </Link>
        </p>
      </Contenu>
    </>
  );
}

async function LoginFormWithNext({ searchParams }: { searchParams: PageProps<"/connexion">["searchParams"] }) {
  const { next } = await searchParams;
  return <LoginForm next={typeof next === "string" ? next : undefined} />;
}
