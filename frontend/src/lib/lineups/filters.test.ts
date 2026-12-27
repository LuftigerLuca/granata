import { describe, expect, it } from "vitest";
import { NO_FILTERS, parseFilters, toQuery } from "./filters";

describe("parseFilters", () => {
  it("reads single and repeated values", () => {
    expect(
      parseFilters({
        type: "flash",
        side: "ct",
        tag: "Mid ",
        q: " pipe ",
        mine: "1",
        favorites: "1",
      }),
    ).toEqual({
      types: ["flash"],
      side: "ct",
      tags: ["mid"],
      q: "pipe",
      mine: true,
      favorites: true,
    });
    expect(
      parseFilters({ type: ["he", "smoke"], tag: ["b", "a", "b"] }),
    ).toEqual({
      types: ["smoke", "he"],
      tags: ["b", "a"],
      q: "",
      mine: false,
      favorites: false,
    });
  });

  it("has no filters without a query", () => {
    expect(parseFilters({})).toEqual(NO_FILTERS);
  });

  it("ignores what the backend would refuse", () => {
    expect(
      parseFilters({
        type: ["decoy", "toString"],
        side: ["t", "ct"],
        tag: ["-", ""],
        q: "\0",
        mine: "yes",
        favorites: ["1", "1"],
      }),
    ).toEqual(NO_FILTERS);
    const { tags, q } = parseFilters({
      tag: Array.from({ length: 12 }, (_, i) => `tag${i}`),
      q: "😀".repeat(101),
    });
    expect(tags).toHaveLength(10);
    expect([...q]).toHaveLength(100);
  });
});

describe("toQuery", () => {
  it("is empty without filters", () => {
    expect(toQuery(NO_FILTERS)).toBe("");
  });

  it("writes what parseFilters reads", () => {
    const query = toQuery({
      types: ["smoke", "he"],
      side: "t",
      tags: ["a site", "b"],
      q: "x&y",
      mine: true,
      favorites: true,
    });

    expect(query).toBe(
      "?type=smoke&type=he&side=t&tag=a+site&tag=b&q=x%26y&mine=1&favorites=1",
    );
  });
});
