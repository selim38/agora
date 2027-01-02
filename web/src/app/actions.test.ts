import { beforeEach, describe, expect, it, vi } from "vitest";

// redirect et notFound de Next.js interrompent l'action en levant une erreur : on les imite.
vi.mock("server-only", () => ({}));
vi.mock("next/cache", () => ({ refresh: vi.fn() }));
vi.mock("next/navigation", () => ({
  redirect: (url: string) => {
    throw new Error(`redirect:${url}`);
  },
  notFound: () => {
    throw new Error("notFound");
  },
}));
const getCurrentMember = vi.fn();
const getSeatStats = vi.fn();
vi.mock("@/lib/members", () => ({ getCurrentMember, getSeatStats }));
vi.mock("@/lib/session", () => ({}));

const { createEventAction, updateEventAction } = await import("./actions");

const fetchMock = vi.fn();

const filled: Record<string, string> = {
  title: "Matinée réseau",
  description: "Rencontres",
  startsAt: "2027-07-03T18:30",
  endsAt: "2027-07-03T20:00",
  venue: "Salle Europe",
  city: "Luxembourg",
  capacity: "40",
};

function submit(changes: Record<string, string> = {}, action = createEventAction) {
  const formData = new FormData();
  for (const [name, value] of Object.entries({ ...filled, ...changes })) formData.set(name, value);
  formData.append("tags", "ia");
  formData.append("tags", "tech");
  return action({}, formData);
}

const sentBody = () => JSON.parse(fetchMock.mock.calls[0][1].body);

beforeEach(() => {
  vi.stubGlobal("fetch", fetchMock.mockReset());
  vi.stubEnv("ADMIN_API_KEY", "cle-de-test");
  vi.spyOn(console, "error").mockImplementation(() => {});
  getCurrentMember.mockReset().mockResolvedValue({ member: { id: "m1", isAdmin: true }, token: "jeton" });
});

describe("createEventAction", () => {
  it.each([
    { name: "sans session", current: null, error: "redirect:/connexion?next=/admin" },
    { name: "un membre ordinaire", current: { member: { id: "m2", isAdmin: false }, token: "jeton" }, error: "notFound" },
  ])("$name ne crée rien, même en appelant l'action sans la page", async ({ current, error }) => {
    getCurrentMember.mockResolvedValue(current);

    await expect(submit()).rejects.toThrow(error);
    expect(fetchMock).not.toHaveBeenCalled();
  });

  it("crée l'événement avec la clé, à l'heure de Luxembourg, puis ouvre sa page", async () => {
    fetchMock.mockResolvedValue(Response.json({ id: "e1" }, { status: 201 }));

    await expect(submit()).rejects.toThrow("redirect:/evenements/e1");

    expect(fetchMock.mock.calls[0][1].headers["X-Admin-Key"]).toBe("cle-de-test");
    expect(sentBody()).toEqual({
      ...filled,
      startsAt: "2027-07-03T16:30:00.000Z",
      endsAt: "2027-07-03T18:00:00.000Z",
      capacity: 40,
      tags: ["ia", "tech"],
    });
  });

  it("rend les erreurs du service sous les champs, avec la saisie", async () => {
    const fields = { title: "obligatoire" };
    fetchMock.mockResolvedValue(Response.json({ error: "données invalides", fields }, { status: 400 }));

    await expect(submit({ title: "" })).resolves.toEqual({
      error: "Vérifiez les champs signalés.",
      fields,
      values: { ...filled, title: "" },
      themes: ["ia", "tech"],
    });
  });

  it.each(["", "12.5", "-3", "beaucoup"])("un nombre de places « %s » est envoyé comme 0, que le service refuse", async (capacity) => {
    fetchMock.mockResolvedValue(Response.json({ error: "données invalides" }, { status: 400 }));

    await submit({ capacity });

    expect(sentBody().capacity).toBe(0);
  });

  it("une clé refusée est annoncée comme un défaut de configuration", async () => {
    fetchMock.mockResolvedValue(Response.json({ error: "clé invalide" }, { status: 401 }));

    expect((await submit()).error).toMatch(/clé d'administration du site/);
  });

  it("une panne garde la saisie et invite à vérifier l'agenda", async () => {
    fetchMock.mockRejectedValue(new Error("délai dépassé"));

    const state = await submit();

    expect(state.error).toMatch(/Vérifiez l'agenda/);
    expect(state.values).toEqual(filled);
  });
});

describe("updateEventAction", () => {
  const save = (changes: Record<string, string> = {}) => submit({ eventId: "e1", ...changes }, updateEventAction);
  const occupancy = (taken: number, waitlist: number) =>
    getSeatStats.mockReset().mockResolvedValue(new Map([["e1", { eventId: "e1", taken, waitlist }]]));

  beforeEach(() => {
    occupancy(12, 0);
    fetchMock.mockImplementation(async () => Response.json({ id: "e1" }));
  });

  it("un membre ordinaire ne modifie rien, même en appelant l'action sans la page", async () => {
    getCurrentMember.mockResolvedValue({ member: { id: "m2", isAdmin: false }, token: "jeton" });

    await expect(save()).rejects.toThrow("notFound");
    expect(fetchMock).not.toHaveBeenCalled();
  });

  it("remplace l'événement désigné, puis ouvre sa page", async () => {
    await expect(save()).rejects.toThrow("redirect:/evenements/e1");

    const [url, init] = fetchMock.mock.calls[0];
    expect(url).toMatch(/\/events\/e1$/);
    expect(init.method).toBe("PUT");
    expect(init.headers["X-Admin-Key"]).toBe("cle-de-test");
    expect(sentBody()).toMatchObject({ title: filled.title, startsAt: "2027-07-03T16:30:00.000Z", capacity: 40 });
  });

  it.each([
    { name: "autant de places que de réservations", taken: 40, waitlist: 0 },
    { name: "une salle complète, sans y toucher, malgré l'attente", taken: 40, waitlist: 3 },
    { name: "une salle agrandie que personne n'attend", taken: 12, waitlist: 0 },
  ])("accepte $name", async ({ taken, waitlist }) => {
    occupancy(taken, waitlist);

    await expect(save()).rejects.toThrow("redirect:");
    expect(fetchMock).toHaveBeenCalledOnce();
  });

  it.each([
    { name: "moins de places que de réservations", taken: 41, waitlist: 0, error: /déjà réservées \(41\)/ },
    { name: "des places ajoutées devant la liste d'attente", taken: 39, waitlist: 1, error: /rester à 39 : 1 membre en attente/ },
  ])("refuse $name, sous le champ et avec la saisie", async ({ taken, waitlist, error }) => {
    occupancy(taken, waitlist);

    const state = await save({ title: "Nouveau titre" });

    expect(state.fields?.capacity).toMatch(error);
    expect(state.values?.title).toBe("Nouveau titre");
    expect(fetchMock).not.toHaveBeenCalled();
  });

  it("ne modifie rien quand l'occupation est inconnue", async () => {
    getSeatStats.mockReset().mockResolvedValue(new Map());

    expect((await save()).error).toMatch(/inconnues/);
    expect(fetchMock).not.toHaveBeenCalled();
  });
});
