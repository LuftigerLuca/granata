import { render } from "@testing-library/react";
import { expect, it } from "vitest";
import { GRENADE_TYPES, valuesOf } from "@/lib/lineups/options";
import { GrenadeIcon, GrenadeShape } from "./grenade-symbol";

it("draws every grenade type with its own silhouette", () => {
  const outlines = valuesOf(GRENADE_TYPES).map((type) => {
    const { container } = render(<GrenadeIcon type={type} />);
    expect(container.querySelector("svg")).toHaveAttribute("aria-hidden");
    return container.querySelector("path")!.getAttribute("d");
  });

  expect(new Set(outlines).size).toBe(4);
});

it("draws the picture around its center", () => {
  const { container } = render(
    <svg>
      <GrenadeShape type="he" center={{ x: 100, y: 50 }} radius={24} />
    </svg>,
  );

  expect(container.querySelector("[data-grenade=he]")).toHaveAttribute(
    "transform",
    "translate(76 26) scale(2)",
  );
});
