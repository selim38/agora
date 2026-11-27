import { getEvent } from "@/lib/events";
import { buildIcs } from "@/lib/ics";

// Route Handler : GET /evenements/{id}/agenda.ics renvoie un fichier iCalendar à importer dans
// Google Agenda, Outlook ou Calendrier. Le navigateur ne parle toujours qu'à Next.js (BFF).
export async function GET(request: Request, { params }: RouteContext<"/evenements/[id]/agenda.ics">) {
  const { id } = await params;
  const event = await getEvent(id);
  if (!event) {
    return new Response("Événement introuvable", { status: 404 });
  }
  const url = new URL(`/evenements/${event.id}`, request.url).toString();
  const body = buildIcs({
    id: event.id,
    title: event.title,
    description: `${event.description}\n\n${url}`,
    startsAt: event.startsAt,
    endsAt: event.endsAt,
    location: `${event.venue}, ${event.city}`,
    url,
  });
  return new Response(body, {
    headers: {
      "Content-Type": "text/calendar; charset=utf-8",
      "Content-Disposition": `attachment; filename="agora-${event.id}.ics"`,
    },
  });
}
