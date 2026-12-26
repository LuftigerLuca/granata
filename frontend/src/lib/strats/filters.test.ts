import { describe, expect, it } from "vitest";
import { parseStratFilters, stratsPath } from "./filters";

const maps = [{ slug: "nuke" }, { slug: "mirage" }];

describe("the filters of the strats", () => {
  it("come from the URL and go back into it", () => {
    const filters = parseStratFilters({ map: "nuke", side: "ct" }, maps);
    expect(filters).toEqual({ map: "nuke", side: "ct" });
    expect(stratsPath(filters)).toBe("/strats?map=nuke&side=ct");
  });

  it("ignore values that do not exist", () => {
    const filters = parseStratFilters({ map: ["nuke"], side: "x" }, maps);
    expect(filters).toEqual({});
    expect(stratsPath(filters)).toBe("/strats");
  });
});
