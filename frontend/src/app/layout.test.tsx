import { renderToStaticMarkup } from "react-dom/server";
import { describe, expect, it, vi } from "vitest";

// next/font is compiled by the Next.js toolchain and does not exist under Vitest.
vi.mock("next/font/google", () => ({
  Geist: () => ({ variable: "font-sans-var" }),
  Barlow_Condensed: () => ({ variable: "font-heading-var" }),
  Geist_Mono: () => ({ variable: "font-mono-var" }),
}));
vi.mock("./globals.css", () => ({}));

import RootLayout, { metadata, viewport } from "./layout";

describe("RootLayout", () => {
  it("renders the document with the fonts and the children", () => {
    const html = renderToStaticMarkup(
      <RootLayout params={Promise.resolve({})}>
        <p>content</p>
      </RootLayout>,
    );

    expect(html).toContain('<html lang="en"');
    expect(html).toContain("font-sans-var");
    expect(html).toContain("font-mono-var");
    expect(html).toContain("font-heading-var dark");
    expect(html).toContain("<p>content</p>");
  });

  it("describes the app in the metadata", () => {
    expect(metadata.title).toBe("Granata");
    expect(viewport.colorScheme).toBe("dark");
  });
});
