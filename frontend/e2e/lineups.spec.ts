import { expect, test } from "@playwright/test";
import { registerViaApi } from "./support";

const lineup = {
  map: "nuke",
  throwLayer: "default",
  targetLayer: "lower",
  title: "Vent smoke",
  description: "Jump throw.",
  grenadeType: "smoke",
  side: "t",
  technique: "jump",
  strength: "left_click",
  throw: { x: 1, y: 2, z: 3 },
  target: { x: 4, y: 5, z: -600 },
  pitch: -12.5,
  yaw: 90,
  tags: ["B-Site", "retake"],
};

test("a user manages their lineups and nobody else can change them", async ({
  request,
  playwright,
  baseURL,
}) => {
  await registerViaApi(request);

  const created = await request.post("/api/lineups", { data: lineup });
  expect(created.status()).toBe(201);
  const { id, tags } = await created.json();
  expect(tags).toEqual(["b-site", "retake"]);

  const listed = await (await request.get("/api/lineups?mine=true")).json();
  expect(listed.items.map((l: { id: string }) => l.id)).toEqual([id]);

  const changed = await request.put(`/api/lineups/${id}`, {
    data: { ...lineup, title: "Vent smoke v2" },
  });
  expect(changed.status()).toBe(200);
  expect((await changed.json()).title).toBe("Vent smoke v2");

  const invalid = await request.put(`/api/lineups/${id}`, {
    data: { ...lineup, pitch: 120 },
  });
  expect(invalid.status()).toBe(400);
  expect((await invalid.json()).code).toBe("invalid_input");

  // A second user can read the lineup, but not change it.
  const other = await playwright.request.newContext({ baseURL });
  await registerViaApi(other);
  const read = await other.get(`/api/lineups/${id}`);
  expect(read.status()).toBe(200);
  expect((await read.json()).owner).toBeDefined();
  expect(
    (await other.put(`/api/lineups/${id}`, { data: lineup })).status(),
  ).toBe(404);
  expect((await other.delete(`/api/lineups/${id}`)).status()).toBe(404);
  expect(await (await other.get("/api/lineups?mine=true")).json()).toEqual({
    items: [],
    hasMore: false,
  });
  await other.dispose();

  // The owner's lineup is untouched and can be deleted.
  const again = await (await request.get(`/api/lineups/${id}`)).json();
  expect(again.title).toBe("Vent smoke v2");
  expect((await request.delete(`/api/lineups/${id}`)).status()).toBe(204);
  expect((await request.get(`/api/lineups/${id}`)).status()).toBe(404);
});

test("lineups need a login", async ({ request }) => {
  expect((await request.get("/api/lineups")).status()).toBe(401);
  expect((await request.post("/api/lineups", { data: lineup })).status()).toBe(
    401,
  );
});
