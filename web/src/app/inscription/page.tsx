import type { Metadata } from "next";
import Link from "next/link";
import { ACheval, Bandeau, Contenu } from "@/components/bandeau";
import { SignUpForm } from "@/components/signup-form";

export const metadata: Metadata = { title: "Créer un compte" };

export default function SignUpPage() {
  return (
    <>
      <Bandeau className="grid gap-10 lg:grid-cols-[1fr_32rem] lg:gap-16">
        <div className="lg:self-start">
          <h1 className="largeur-etendue text-[clamp(2.4rem,5vw,3.8rem)] font-extrabold leading-none tracking-tight">
            Devenir membre
          </h1>
          <p className="mt-4 max-w-md text-lg text-brume">
            Un compte suffit pour réserver une place, rejoindre une liste d&apos;attente et recevoir des suggestions selon
            vos thèmes. L&apos;adhésion est gratuite dans cette démonstration.
          </p>
        </div>
        <ACheval>
          <div className="rounded-md bg-papier p-6 ring-1 ring-ligne sm:p-8">
            <SignUpForm />
          </div>
        </ACheval>
      </Bandeau>
      <Contenu>
        <p className="text-sm text-brume">
          Déjà membre ?{" "}
          <Link href="/connexion" className="font-medium text-encre underline underline-offset-4">
            Se connecter
          </Link>
        </p>
      </Contenu>
    </>
  );
}
