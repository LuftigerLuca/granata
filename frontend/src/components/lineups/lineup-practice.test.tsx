import { render, screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { describe, expect, it } from "vitest";
import { SETUP_COMMAND } from "@/lib/lineups/commands";
import { LineupPractice } from "./lineup-practice";

const lineup = {
  id: "7",
  map: "nuke",
  throw: { x: 1.5, y: -2, z: -640 },
  pitch: -10,
  yaw: 45,
  editable: true,
};
const noAltitude = { ...lineup, throw: { x: 1, y: 2 } };
const command = (name: string) => screen.queryByRole("textbox", { name });
const trigger = () => screen.getByRole("button", { name: "Practice in CS2" });

async function open(props: Parameters<typeof LineupPractice>[0]["lineup"]) {
  const user = userEvent.setup();
  render(<LineupPractice lineup={props} />);
  await user.click(trigger());
}

describe("LineupPractice", () => {
  it("is closed at first and opens with the keyboard", async () => {
    const user = userEvent.setup();
    render(<LineupPractice lineup={lineup} />);
    expect(trigger()).toHaveAttribute("aria-expanded", "false");
    expect(command("Load the map")).toBeNull();

    await user.tab();
    await user.keyboard("{Enter}");

    expect(trigger()).toHaveAttribute("aria-expanded", "true");
    expect(command("Load the map")).toBeInTheDocument();
  });

  it("shows the four commands and how to use them", async () => {
    await open(lineup);

    expect(command("Load the map")).toHaveValue("map de_nuke; sv_cheats 1");
    expect(command("Practice setup")).toHaveValue(SETUP_COMMAND);
    expect(command("Go to the throw position and aim yourself")).toHaveValue(
      "setpos 1.5 -2 -640",
    );
    expect(command("Go to the throw position with the right aim")).toHaveValue(
      "setpos 1.5 -2 -640; setang -10 45",
    );
    expect(screen.getByText(/join a team, run the practice/)).toHaveTextContent(
      "only work on your own server with cheats",
    );
  });

  it("asks the owner for a missing altitude", async () => {
    await open(noAltitude);

    expect(command("Load the map")).toBeInTheDocument();
    expect(command("Practice setup")).toBeInTheDocument();
    expect(screen.getAllByRole("textbox")).toHaveLength(2);
    expect(screen.getByText(/altitude \(Z\) is not known/)).toBeInTheDocument();
    expect(
      screen.getByRole("link", { name: "Edit the lineup" }),
    ).toHaveAttribute("href", "/lineups/7/edit");
  });

  it("does not ask anybody else for it", async () => {
    await open({ ...noAltitude, editable: false });

    expect(screen.getByText(/altitude \(Z\) is not known/)).toBeInTheDocument();
    expect(screen.queryByRole("link")).toBeNull();
  });
});
