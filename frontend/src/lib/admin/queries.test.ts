import { describe, expect, it, vi } from "vitest";

vi.mock("next/headers", () => ({
  cookies: async () => ({ get: () => ({ value: "secret-token" }) }),
}));
vi.mock("next/navigation", () => ({
  notFound: () => {
    throw new Error("NEXT_NOT_FOUND");
  },
  redirect: (url: string) => {
    throw new Error(`NEXT_REDIRECT ${url}`);
  },
}));

import {
  getAccounts,
  getAllDemos,
  getAllTags,
  getInvitations,
  getMapPool,
  getStorage,
} from "./queries";

const answer = (body: unknown, status: number) =>
  vi.fn<typeof fetch>(async () => Response.json(body, { status }));

describe.each([
  ["/admin/users", getAccounts],
  ["/admin/invitations", getInvitations],
  ["/admin/demos", getAllDemos],
  ["/admin/storage", getStorage],
  ["/admin/maps", getMapPool],
  ["/admin/tags", getAllTags],
])("reading %s", (path, read) => {
  it("sends the session along", async () => {
    const fetchMock = answer([{ id: "1" }], 200);

    await expect(read(fetchMock)).resolves.toEqual([{ id: "1" }]);

    const request = fetchMock.mock.calls[0][0] as Request;
    expect(request.url).toBe(`http://localhost:8080${path}`);
    expect(request.headers.get("cookie")).toBe("granata_session=secret-token");
  });

  it("does not exist for users who are no admins", async () => {
    await expect(read(answer({}, 403))).rejects.toThrow("NEXT_NOT_FOUND");
  });

  it("sends visitors with an invalid session to the login page", async () => {
    await expect(read(answer({}, 401))).rejects.toThrow("NEXT_REDIRECT /login");
  });
});
