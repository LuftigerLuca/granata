import { render, screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { beforeEach, describe, expect, it, vi } from "vitest";
import type { LiveSession } from "@/lib/strats/schema";
import { LivePanel } from "./live-panel";

const session: LiveSession = {
  version: 1,
  phase: "p2",
  guestsDraw: false,
  viewers: [],
  sketches: [],
};
const sketch = { id: "s", phase: "p1", author: "gus", points: [] };
const live = {
  lost: false,
  error: null,
  present: vi.fn(),
  end: vi.fn(),
  sketch: vi.fn(),
  clear: vi.fn(),
};
const props = {
  live,
  phase: "p1",
  drawing: false,
  onDrawing: vi.fn(),
  following: true,
  onFollowing: vi.fn(),
};
const button = (name: string) => screen.getByRole("button", { name });
const click = (name: string) => userEvent.click(button(name));

beforeEach(() => vi.clearAllMocks());

describe("without a session", () => {
  it("lets the owner start one with the shown phase", async () => {
    render(<LivePanel {...props} />);
    await click("Present live");
    expect(live.present).toHaveBeenCalledWith("p1", false);
  });

  it("has nothing for others", () => {
    const { container } = render(<LivePanel {...props} owner="olga" />);
    expect(container).toBeEmptyDOMElement();
  });

  it("says when the connection fails and why an action failed", () => {
    render(
      <LivePanel {...props} live={{ ...live, lost: true, error: "no luck" }} />,
    );
    expect(screen.getByRole("status")).toHaveTextContent("Trying again");
    expect(screen.getByRole("alert")).toHaveTextContent("no luck");
    expect(screen.queryByRole("button")).toBeNull();
  });
});

describe("for the owner", () => {
  it("leads the session", async () => {
    const running = {
      ...live,
      session: { ...session, sketches: [{ ...sketch, mine: false }] },
    };
    render(<LivePanel {...props} live={running} />);
    expect(screen.getByText("Nobody is watching yet")).toBeInTheDocument();
    expect(screen.queryByRole("button", { name: /Follow/ })).toBeNull();

    await click("Guests can draw");
    expect(live.present).toHaveBeenCalledWith("p2", true);
    await click("Draw for everybody");
    expect(props.onDrawing).toHaveBeenCalled();
    await click("Remove all lines");
    expect(live.clear).toHaveBeenCalled();
    await click("End the session");
    expect(live.end).toHaveBeenCalled();
  });
});

describe("for a guest", () => {
  it("follows the owner and only draws when allowed", async () => {
    const running = {
      ...live,
      lost: true,
      session: { ...session, viewers: ["anna", "gus"] },
    };
    const { rerender } = render(
      <LivePanel {...props} owner="olga" live={running} />,
    );
    expect(screen.getByText("olga presents")).toBeInTheDocument();
    expect(screen.getByText("Watching: anna, gus")).toBeInTheDocument();
    expect(screen.getByRole("status")).toHaveTextContent("Trying again");
    expect(
      screen.queryByRole("button", { name: /End|Guests|Draw/ }),
    ).toBeNull();
    await click("Follow the phases");
    expect(props.onFollowing).toHaveBeenCalled();

    const allowed = { ...running.session, guestsDraw: true };
    const show = (mine: boolean) =>
      rerender(
        <LivePanel
          {...props}
          owner="olga"
          live={{
            ...running,
            session: { ...allowed, sketches: [{ ...sketch, mine }] },
          }}
        />,
      );
    show(false);
    expect(button("Draw for everybody")).toBeEnabled();
    expect(button("Remove my lines")).toBeDisabled();
    show(true);
    expect(button("Remove my lines")).toBeEnabled();
  });
});
