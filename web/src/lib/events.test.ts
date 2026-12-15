import { afterEach, describe, expect, it, vi } from "vitest";

// events.ts importe « server-only », qu'on neutralise ; le service events est remplacé par un faux fetch.
vi.mock("server-only", () => ({}));

const { getEventsByIds } = await import("./events");

/** Faux service events : répond à chaque appel par les événements dont l'identifiant est demandé. */
function stubEventsService(known: string[]) {
  const fetchMock = vi.fn(async (url: string) => {
    const asked = new URL(url).searchParams.get("ids")?.split(",") ?? [];
    return Response.json(asked.filter((id) => known.includes(id)).map((id) => ({ id })));
  });
  vi.stubGlobal("fetch", fetchMock);
  return fetchMock;
}

afterEach(() => vi.unstubAllGlobals());

describe("getEventsByIds", () => {
  it("lit tous les événements en un seul appel", async () => {
    const fetchMock = stubEventsService(["a", "b", "c"]);

    const events = await getEventsByIds(["a", "b", "c"]);

    expect(fetchMock).toHaveBeenCalledTimes(1);
    expect(fetchMock.mock.calls[0][0]).toMatch(/\/events\?ids=a,b,c$/);
    expect([...events.keys()]).toEqual(["a", "b", "c"]);
  });

  it("laisse hors de la carte un identifiant inconnu du service", async () => {
    stubEventsService(["a"]);

    const events = await getEventsByIds(["a", "supprime"]);

    expect(events.has("a")).toBe(true);
    expect(events.has("supprime")).toBe(false);
  });

  it("ne demande un identifiant répété qu'une fois", async () => {
    const fetchMock = stubEventsService(["a"]);

    await getEventsByIds(["a", "a"]);

    expect(fetchMock.mock.calls[0][0]).toMatch(/\/events\?ids=a$/);
  });

  it("n'appelle pas le service sans identifiant", async () => {
    const fetchMock = stubEventsService([]);

    expect((await getEventsByIds([])).size).toBe(0);
    expect(fetchMock).not.toHaveBeenCalled();
  });

  it("découpe au-delà du plafond de 50 identifiants par appel", async () => {
    const ids = Array.from({ length: 120 }, (_, i) => `e${i}`);
    const fetchMock = stubEventsService(ids);

    const events = await getEventsByIds(ids);

    expect(fetchMock).toHaveBeenCalledTimes(3);
    expect(events.size).toBe(120);
  });
});
