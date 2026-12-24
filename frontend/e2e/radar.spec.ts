import { expect, test } from "@playwright/test";
import { createInvitationCode, PASSWORD, uniqueUsername } from "./support";

interface MapsAnswer {
  slug: string;
  layers: { slug: string; radar?: { imagePath: string } }[];
}

test("every radar image named by the API is served", async ({ request }) => {
  const registered = await request.post("/api/auth/register", {
    data: {
      username: uniqueUsername(),
      password: PASSWORD,
      invitationCode: createInvitationCode(),
    },
  });
  expect(registered.ok()).toBe(true);

  const answer = await request.get("/api/maps");
  expect(answer.ok()).toBe(true);
  const maps = (await answer.json()) as MapsAnswer[];
  expect(maps).toHaveLength(8);

  const images = maps.flatMap((map) =>
    map.layers.map((layer) => layer.radar?.imagePath),
  );
  expect(images).toHaveLength(10);

  for (const path of images) {
    expect(path, "every layer has a radar").toBeDefined();
    const image = await request.get(path as string);
    expect(image.ok(), `${path} is served`).toBe(true);
    expect(image.headers()["content-type"]).toBe("image/png");
    expect((await image.body()).length).toBeGreaterThan(10_000);
  }
});

test("the radar images are not public", async ({ request }) => {
  const image = await request.get("/radar/mirage.png", { maxRedirects: 0 });
  expect(image.status()).toBe(307);
  expect(image.headers()["location"]).toMatch(/\/login$/);
});
