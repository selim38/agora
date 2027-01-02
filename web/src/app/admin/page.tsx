import type { Metadata } from "next";
import Link from "next/link";
import { Suspense } from "react";
import { Bandeau, Contenu } from "@/components/bandeau";
import { requireAdmin } from "@/lib/admin";
import { getEvents } from "@/lib/events";
import { formatFullDate, formatHour } from "@/lib/format";
import { getSeatStats } from "@/lib/members";

export const metadata: Metadata = { title: "Administration", robots: { index: false } };

export default function AdminPage() {
  return (
    <>
      <Bandeau>
        <h1 className="largeur-etendue text-[clamp(2.4rem,5vw,3.8rem)] font-extrabold leading-none tracking-tight">
          Administration
        </h1>
        <p className="mt-4 max-w-xl text-lg text-brume">
          Tout l&apos;agenda, événements passés compris, avec l&apos;occupation de chaque salle.
        </p>
        <Link
          href="/admin/nouveau"
          className="mt-6 inline-block rounded-sm bg-outremer px-4 py-3 font-semibold text-outremer-encre hover:bg-encre hover:text-salle"
        >
          Créer un événement
        </Link>
      </Bandeau>
      <Contenu>
        <Suspense fallback={<p className="text-brume">Chargement de l&apos;agenda…</p>}>
          <AdminEvents />
        </Suspense>
      </Contenu>
    </>
  );
}

async function AdminEvents() {
  await requireAdmin();
  const events = await getEvents();
  // Une seule requête au service members pour l'occupation de tout l'agenda.
  const stats = await getSeatStats(events.map((e) => e.id));
  const now = new Date();

  if (events.length === 0) return <p className="text-brume">L&apos;agenda est vide.</p>;
  return (
    <div className="overflow-x-auto">
      <table className="w-full text-left text-sm">
        <caption className="sr-only">Événements de l&apos;agenda</caption>
        <thead className="border-b border-ligne text-brume">
          <tr>
            <th scope="col" className="py-2 pr-4 font-medium">Date</th>
            <th scope="col" className="py-2 pr-4 font-medium">Événement</th>
            <th scope="col" className="py-2 pr-4 font-medium">Ville</th>
            <th scope="col" className="py-2 pr-4 text-right font-medium">Places prises</th>
            <th scope="col" className="py-2 pr-4 text-right font-medium">En attente</th>
            <th scope="col" className="py-2"><span className="sr-only">Actions</span></th>
          </tr>
        </thead>
        <tbody>
          {events.map((event) => {
            const s = stats.get(event.id);
            const past = new Date(event.startsAt) < now;
            return (
              <tr key={event.id} className={`border-b border-ligne ${past ? "text-brume" : ""}`}>
                <td className="chiffres py-3 pr-4 whitespace-nowrap">
                  {formatFullDate(event.startsAt)}, {formatHour(event.startsAt)}
                  {past && <span className="ml-2 text-xs uppercase tracking-wide">passé</span>}
                </td>
                <td className="py-3 pr-4">
                  <Link href={`/evenements/${event.id}`} className="font-medium underline-offset-4 hover:underline">
                    {event.title}
                  </Link>
                </td>
                <td className="py-3 pr-4">{event.city}</td>
                {/* Sans réponse du service members, on affiche « ? » plutôt qu'un zéro trompeur. */}
                <td className="chiffres py-3 pr-4 text-right">
                  {s ? s.taken : "?"} / {event.capacity}
                </td>
                <td className="chiffres py-3 pr-4 text-right">{s ? s.waitlist : "?"}</td>
                <td className="py-3 text-right">
                  <Link
                    href={`/admin/evenements/${event.id}`}
                    aria-label={`Modifier ${event.title}`}
                    className="font-medium underline underline-offset-4"
                  >
                    Modifier
                  </Link>
                </td>
              </tr>
            );
          })}
        </tbody>
      </table>
    </div>
  );
}
