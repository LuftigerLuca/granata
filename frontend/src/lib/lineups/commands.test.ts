import { describe, expect, it } from "vitest";
import { positionCommand, prepareCommand } from "./commands";

describe("prepareCommand", () => {
  it("loads the map by its name in the game", () => {
    expect(prepareCommand("nuke")).toBe("map de_nuke; sv_cheats 1");
  });
});

describe("positionCommand", () => {
  it("sets the position and the angles in one line", () => {
    expect(
      positionCommand({
        throw: { x: 618.429, y: -1953.589, z: 136.031 },
        pitch: -12.5,
        yaw: 90,
      }),
    ).toBe("setpos 618.429 -1953.589 136.031; setang -12.5 90");
  });

  it("never writes exponents, and takes an altitude of 0", () => {
    expect(
      positionCommand({
        throw: { x: 1e-7, y: -1e-9, z: 0 },
        pitch: 0.000001,
        yaw: -179.99999999,
      }),
    ).toBe("setpos 0 0 0; setang 0.000001 -180");
  });

  it("needs the altitude", () => {
    expect(
      positionCommand({ throw: { x: 1, y: 2 }, pitch: 0, yaw: 0 }),
    ).toBeUndefined();
  });
});
