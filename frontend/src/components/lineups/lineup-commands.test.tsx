import { render, screen } from "@testing-library/react";
import { describe, expect, it } from "vitest";
import { LineupCommands } from "./lineup-commands";

const lineup = {
  map: "nuke",
  throw: { x: 1.5, y: -2, z: -640 },
  pitch: -10,
  yaw: 45,
};
const command = (name: string) => screen.queryByRole("textbox", { name });

describe("LineupCommands", () => {
  it("shows the commands for the map and the throw position", () => {
    render(<LineupCommands lineup={lineup} />);

    expect(command("Load the map")).toHaveValue("map de_nuke; sv_cheats 1");
    expect(command("Go to the throw position")).toHaveValue(
      "setpos 1.5 -2 -640; setang -10 45",
    );
    expect(screen.getByText(/only work on your own server/)).toBeVisible();
  });

  it("asks for the altitude instead of showing a wrong command", () => {
    render(<LineupCommands lineup={{ ...lineup, throw: { x: 1, y: 2 } }} />);

    expect(command("Load the map")).toBeInTheDocument();
    expect(command("Go to the throw position")).toBeNull();
    expect(screen.getByText(/needs its altitude/)).toBeVisible();
  });
});
