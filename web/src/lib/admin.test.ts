import { beforeEach, describe, expect, it, vi } from "vitest";

// redirect et notFound de Next.js interrompent le rendu en levant une erreur : on les imite.
vi.mock("server-only", () => ({}));
vi.mock("next/navigation", () => ({
  redirect: (url: string) => {
    throw new Error(`redirect:${url}`);
  },
  notFound: () => {
    throw new Error("notFound");
  },
}));
const getCurrentMember = vi.fn();
vi.mock("./members", () => ({ getCurrentMember }));

const { requireAdmin } = await import("./admin");

const session = (isAdmin: boolean) => ({ member: { id: "m1", isAdmin }, token: "jeton" });

beforeEach(() => getCurrentMember.mockReset());

describe("requireAdmin", () => {
  it.each([
    { name: "sans session, renvoie vers la connexion", current: null, error: "redirect:/connexion?next=/admin" },
    { name: "un membre ordinaire reçoit un 404", current: session(false), error: "notFound" },
  ])("$name", async ({ current, error }) => {
    getCurrentMember.mockResolvedValue(current);
    await expect(requireAdmin()).rejects.toThrow(error);
  });

  it("laisse passer un administrateur", async () => {
    getCurrentMember.mockResolvedValue(session(true));
    await expect(requireAdmin()).resolves.toEqual(session(true));
  });
});
