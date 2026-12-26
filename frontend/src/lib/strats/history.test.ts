import { describe, expect, it } from "vitest";
import { addStep, closeStep, redo, startHistory, undo } from "./history";

describe("the history", () => {
  it("goes back and forth", () => {
    let h = addStep(addStep(startHistory("a"), "b"), "c");
    h = undo(undo(h));
    expect(h.present).toBe("a");
    expect(undo(h)).toBe(h);
    h = redo(redo(h));
    expect(h.present).toBe("c");
    expect(redo(h)).toBe(h);
  });

  it("forgets what was undone after a new step", () => {
    const h = addStep(undo(addStep(startHistory("a"), "b")), "c");
    expect(h.future).toEqual([]);
    expect(undo(h).present).toBe("a");
  });

  it("joins steps with the same key until something else happens", () => {
    let h = addStep(startHistory(""), "x", "name");
    h = addStep(h, "xy", "name");
    expect(undo(h).present).toBe("");
    h = addStep(closeStep(h), "xyz", "name");
    expect(undo(h).present).toBe("xy");
    // Typing after an undo is a step of its own.
    h = addStep(undo(h), "xy!", "name");
    expect(undo(h).present).toBe("xy");
  });

  it("does not grow forever", () => {
    let h = startHistory(0);
    for (let i = 1; i <= 150; i++) {
      h = addStep(h, i);
    }
    expect(h.past).toHaveLength(100);
    expect(h.past[0]).toBe(50);
  });
});
