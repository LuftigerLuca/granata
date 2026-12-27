import { render, screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { expect, it, vi } from "vitest";

const replace = vi.fn();
vi.mock("next/navigation", () => ({ useRouter: () => ({ replace }) }));

import { RoundPicker } from "./round-picker";

it("puts the chosen round and side into the URL", async () => {
  render(
    <RoundPicker
      demo="7"
      rounds={[
        { number: 1, duration: 40.5 },
        { number: 2, duration: 90, planted: 60 },
      ]}
      chosen={{ round: 1, side: "t" }}
    />,
  );
  const select = (name: string) => screen.getByRole("combobox", { name });
  expect(select("Round")).toHaveDisplayValue("Round 1 (0:40)");

  await userEvent.selectOptions(
    select("Round"),
    "Round 2 (1:30, bomb planted)",
  );
  expect(replace).toHaveBeenLastCalledWith("/demos/7/strat?round=2&side=t", {
    scroll: false,
  });
  await userEvent.selectOptions(select("Side"), "CT");
  expect(replace).toHaveBeenLastCalledWith("/demos/7/strat?round=1&side=ct", {
    scroll: false,
  });
});
