import { expect, test } from "@playwright/test";
import {
  createInvitationCode,
  formError,
  register,
  registerViaApi,
  uniqueUsername,
} from "./support";

/** A frame of a demo: command, tick and size as varints, then the data. */
function frame(command: number, size: number) {
  const varint = [];
  let rest = size;
  for (; rest > 127; rest = Math.floor(rest / 128)) {
    varint.push((rest % 128) + 128);
  }
  return Buffer.concat([
    Buffer.from([command, 1, ...varint, rest]),
    Buffer.alloc(size, "x"),
  ]);
}

/** A demo that is larger than the 10 MB that Next.js lets through in one request. */
const demo = Buffer.concat([
  Buffer.from("PBDEMS2\0offsets."),
  frame(7, 17_000_000),
  frame(0, 0),
]);
const demoFile = (name: string, buffer: Buffer) => ({
  name,
  mimeType: "application/octet-stream",
  buffer,
});

test("a demo is uploaded in parts and checked in the background", async ({
  page,
  playwright,
  baseURL,
}) => {
  await register(page, uniqueUsername(), createInvitationCode());
  await page.getByRole("link", { name: "Your demos" }).click();
  const picker = page.getByLabel("Upload a demo");
  await expect(picker).toBeEnabled();
  const row = (name: string) =>
    page.getByRole("listitem").filter({ hasText: name });

  await picker.setInputFiles(demoFile("match.dem", demo));
  await expect(row("match.dem").getByText("Checked")).toBeVisible({
    timeout: 20_000,
  });

  await picker.setInputFiles(
    demoFile("cut-off.dem", demo.subarray(0, 9_000_000)),
  );
  await expect(row("cut-off.dem").getByText("ends too early")).toBeVisible({
    timeout: 20_000,
  });

  await picker.setInputFiles(demoFile("notes.dem", Buffer.alloc(100, "x")));
  await expect(formError(page, "not a CS2 demo")).toBeVisible();
  await expect(row("notes.dem")).toHaveCount(0);

  // The demos are stored, and only for the owner.
  await page.reload();
  await expect(row("match.dem").getByText("Checked")).toBeVisible();
  const [{ id }] = await (await page.request.get("/api/demos")).json();
  const other = await playwright.request.newContext({ baseURL });
  expect((await other.get(`/api/demos/${id}`)).status()).toBe(401);
  await registerViaApi(other);
  expect((await other.get(`/api/demos/${id}`)).status()).toBe(404);
  await other.dispose();

  await page.getByRole("button", { name: "Delete match.dem" }).click();
  await expect(row("match.dem")).toHaveCount(0);
});
