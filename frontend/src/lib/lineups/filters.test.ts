import { describe, expect, it } from "vitest";
import { NO_FILTERS, parseFilters, toQuery } from "./filters";

describe("parseFilters", () => {
  it("reads single and repeated values", () => {
    expect(
      parseFilters({ type: "flash", side: "ct", tag: "Mid ", q: " pipe " }),
    ).toEqual({ types: ["flash"], side: "ct", tags: ["mid"], q: "pipe" });
    expect(
      parseFilters({ type: ["he", "smoke"], tag: ["b", "a", "b"] }),
    ).toEqual({ types: ["smoke", "he"], tags: ["b", "a"], q: "" });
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
    });

    expect(query).toBe("?type=smoke&type=he&side=t&tag=a+site&tag=b&q=x%26y");
  });
});
