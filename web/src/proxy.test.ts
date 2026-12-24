import { NextRequest } from "next/server";
import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";

vi.mock("server-only", () => ({}));

const { proxy } = await import("./proxy");

const session = {
  token: "acces-2",
  expiresAt: "2026-12-24T10:15:00Z",
  refreshToken: "rafraichissement-2",
  refreshExpiresAt: "2027-01-23T10:00:00Z",
};

const fetchMock = vi.fn<typeof fetch>();
const request = (cookie: string) => new NextRequest("http://agora.test/mon-espace", { headers: { cookie } });
const answer = (status: number, body: unknown) => async () => Response.json(body, { status });

/** En-tête Cookie que recevra la page, si le proxy l'a réécrit. */
const forwarded = (res: Response) => res.headers.get("x-middleware-request-cookie");

beforeEach(() => {
  vi.useFakeTimers({ now: new Date("2026-12-24T10:00:00Z") });
  vi.stubGlobal("fetch", fetchMock);
});

afterEach(() => {
  vi.runAllTimers(); // oublie les échanges du test précédent
  vi.useRealTimers();
  vi.unstubAllGlobals();
  fetchMock.mockReset();
});

describe("proxy", () => {
  it.each([
    ["sans session", ""],
    ["avec un jeton d'accès encore valide", "agora_session=acces-1; agora_refresh=rafraichissement-1"],
  ])("n'appelle pas members %s", async (_, cookie) => {
    const res = await proxy(request(cookie));
    expect(fetchMock).not.toHaveBeenCalled();
    expect(res.cookies.getAll()).toEqual([]);
  });

  it("donne la nouvelle session à la page et au navigateur", async () => {
    fetchMock.mockImplementation(answer(200, session));
    const res = await proxy(request("agora_refresh=rafraichissement-1"));

    const [url, init] = fetchMock.mock.calls[0];
    expect(url).toMatch(/\/auth\/refresh$/);
    expect(init?.body).toBe('{"refreshToken":"rafraichissement-1"}');
    expect(forwarded(res)).toBe("agora_refresh=rafraichissement-2; agora_session=acces-2");
    expect(res.cookies.get("agora_session")).toMatchObject({
      value: "acces-2",
      httpOnly: true,
      expires: new Date("2026-12-24T10:14:30Z"), // 30 s avant le jeton
    });
    expect(res.cookies.get("agora_refresh")).toMatchObject({ value: "rafraichissement-2", httpOnly: true });
  });

  it("n'échange le jeton qu'une fois pour des requêtes simultanées ou rapprochées", async () => {
    fetchMock.mockImplementation(answer(200, session));
    const cookie = "agora_refresh=rafraichissement-1";
    const together = await Promise.all([proxy(request(cookie)), proxy(request(cookie))]);
    const later = await proxy(request(cookie));

    expect(fetchMock).toHaveBeenCalledTimes(1);
    for (const res of [...together, later]) {
      expect(res.cookies.get("agora_session")?.value).toBe("acces-2");
    }
  });

  it("efface la session quand le jeton de rafraîchissement est refusé", async () => {
    fetchMock.mockImplementation(answer(401, { error: "session expirée : reconnectez-vous" }));
    const res = await proxy(request("agora_refresh=perime"));
    expect(res.cookies.get("agora_refresh")).toMatchObject({ value: "", expires: new Date(0) });
  });

  it("garde la session quand members ne répond pas, et réessaie à la requête suivante", async () => {
    fetchMock.mockRejectedValueOnce(new Error("connexion refusée"));
    const down = await proxy(request("agora_refresh=rafraichissement-1"));
    expect(down.cookies.getAll()).toEqual([]);

    fetchMock.mockImplementation(answer(200, session));
    const back = await proxy(request("agora_refresh=rafraichissement-1"));
    expect(back.cookies.get("agora_session")?.value).toBe("acces-2");
  });
});
