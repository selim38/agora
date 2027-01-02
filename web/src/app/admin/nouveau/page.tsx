import type { Metadata } from "next";
import Link from "next/link";
import { Suspense } from "react";
import { createEventAction } from "@/app/actions";
import { Bandeau, Contenu } from "@/components/bandeau";
import { EventForm } from "@/components/event-form";
import { requireAdmin } from "@/lib/admin";

export const metadata: Metadata = { title: "Créer un événement", robots: { index: false } };

export default function NewEventPage() {
  return (
    <>
      <Bandeau>
        <Link href="/admin" className="text-sm font-medium underline underline-offset-4">
          Retour à l&apos;administration
        </Link>
        <h1 className="largeur-etendue mt-8 text-[clamp(2.4rem,5vw,3.8rem)] font-extrabold leading-none tracking-tight">
          Créer un événement
        </h1>
        <p className="mt-4 max-w-xl text-lg text-brume">
          Il est publié dans l&apos;agenda et ouvert aux réservations dès sa création.
        </p>
      </Bandeau>
      <Contenu>
        <Suspense fallback={<p className="text-brume">Chargement du formulaire…</p>}>
          <AdminEventForm />
        </Suspense>
      </Contenu>
    </>
  );
}

async function AdminEventForm() {
  await requireAdmin();
  return <EventForm save={createEventAction} submitLabel="Créer l'événement" />;
}
