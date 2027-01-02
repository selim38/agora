import type { Metadata } from "next";
import Link from "next/link";
import { notFound } from "next/navigation";
import { Suspense } from "react";
import { updateEventAction } from "@/app/actions";
import { Bandeau, Contenu } from "@/components/bandeau";
import { EventForm } from "@/components/event-form";
import { requireAdmin } from "@/lib/admin";
import { getEvent } from "@/lib/events";
import { isoToLocal } from "@/lib/local-time";

export const metadata: Metadata = { title: "Modifier un événement", robots: { index: false } };

export default function EditEventPage({ params }: PageProps<"/admin/evenements/[id]">) {
  return (
    <>
      <Bandeau>
        <Link href="/admin" className="text-sm font-medium underline underline-offset-4">
          Retour à l&apos;administration
        </Link>
        <h1 className="largeur-etendue mt-8 text-[clamp(2.4rem,5vw,3.8rem)] font-extrabold leading-none tracking-tight">
          Modifier un événement
        </h1>
        <p className="mt-4 max-w-xl text-lg text-brume">
          Les membres inscrits gardent leur place. Ils ne sont pas prévenus d&apos;un changement de date ou de lieu.
        </p>
      </Bandeau>
      <Contenu>
        <Suspense fallback={<p className="text-brume">Chargement du formulaire…</p>}>
          <EditForm params={params} />
        </Suspense>
      </Contenu>
    </>
  );
}

async function EditForm({ params }: { params: PageProps<"/admin/evenements/[id]">["params"] }) {
  await requireAdmin();
  const event = await getEvent((await params).id);
  if (!event) notFound();
  const values = {
    title: event.title,
    description: event.description,
    startsAt: isoToLocal(event.startsAt),
    endsAt: isoToLocal(event.endsAt),
    venue: event.venue,
    city: event.city,
    capacity: String(event.capacity),
  };
  return (
    <EventForm save={updateEventAction} submitLabel="Enregistrer" event={{ id: event.id, values, themes: event.tags }} />
  );
}
