import { fireEvent, render, screen, waitFor } from "@testing-library/react";
import { renderToString } from "react-dom/server";
import userEvent from "@testing-library/user-event";
import { beforeEach, describe, expect, it, vi } from "vitest";

const post = vi.fn();
const del = vi.fn();
const refresh = vi.fn();
vi.mock("@/lib/api/client", () => ({
  createApiClient: () => ({ POST: post, DELETE: del }),
}));
vi.mock("next/navigation", () => ({ useRouter: () => ({ refresh }) }));

import { LineupMedia } from "./lineup-media";

beforeEach(() => {
  vi.clearAllMocks();
  // jsdom has no object URLs
  URL.createObjectURL = vi.fn(() => "blob:http://localhost/preview");
  URL.revokeObjectURL = vi.fn();
});

const png = new File(["image"], "shot.png", { type: "image/png" });
const picker = () => screen.getByLabelText("Add a screenshot");
const shots = () => screen.queryAllByAltText(/^Screenshot/);

describe("adding a screenshot", () => {
  it("previews the file while it is uploaded and then shows the stored image", async () => {
    let finish: (result: unknown) => void = () => {};
    post.mockReturnValue(new Promise((resolve) => (finish = resolve)));
    render(<LineupMedia lineupId="7" media={[{ id: "a" }]} />);

    await userEvent.upload(picker(), png);

    expect(
      screen.getByAltText("Preview of the new screenshot"),
    ).toHaveAttribute("src", "blob:http://localhost/preview");
    expect(screen.getByRole("status")).toHaveTextContent("Uploading");
    expect(picker()).toBeDisabled();

    finish({ data: { id: "b" }, response: { ok: true } });

    await waitFor(() => expect(shots()).toHaveLength(2));
    expect(shots()[1]).toHaveAttribute("src", "/api/lineups/7/media/b");
    expect(screen.queryByAltText(/^Preview/)).not.toBeInTheDocument();
    expect(URL.revokeObjectURL).toHaveBeenCalledWith(
      "blob:http://localhost/preview",
    );
    expect(refresh).toHaveBeenCalled();
    expect(picker()).toBeEnabled();

    const [path, options] = post.mock.calls[0];
    expect(path).toBe("/lineups/{id}/media");
    expect(options).toMatchObject({
      params: { path: { id: "7" } },
      headers: { "Content-Type": "image/png" },
    });
    expect(options.bodySerializer(options.body)).toBe(png);
  });

  it.each([
    ["another type", "image/gif", 10, "PNG, JPEG or WebP"],
    ["a file that is too large", "image/png", 10_000_001, "at most 10 MB"],
  ])("refuses %s without an upload", async (_, type, size, message) => {
    render(<LineupMedia lineupId="7" media={[]} />);
    const file = new File(["x"], "file", { type });
    Object.defineProperty(file, "size", { value: size });

    fireEvent.change(picker(), { target: { files: [file] } });

    expect(await screen.findByRole("alert")).toHaveTextContent(message);
    expect(post).not.toHaveBeenCalled();
  });

  it("shows why the backend refuses a file, and forgets it with the next one", async () => {
    post.mockResolvedValueOnce({
      error: { message: "the image is damaged" },
      response: { ok: false },
    });
    post.mockResolvedValueOnce({ data: { id: "a" }, response: { ok: true } });
    render(<LineupMedia lineupId="7" media={[]} />);

    await userEvent.upload(picker(), png);
    expect(await screen.findByRole("alert")).toHaveTextContent("damaged");
    expect(shots()).toHaveLength(0);

    await userEvent.upload(picker(), png);
    await waitFor(() => expect(shots()).toHaveLength(1));
    expect(screen.queryByRole("alert")).not.toBeInTheDocument();
  });

  it("does nothing when the file dialog is cancelled", () => {
    render(<LineupMedia lineupId="7" media={[]} />);

    fireEvent.change(picker(), { target: { files: [] } });

    expect(post).not.toHaveBeenCalled();
    expect(picker()).toBeEnabled();
  });

  it("is not possible before the page reacts to input", () => {
    const html = renderToString(<LineupMedia lineupId="7" media={[]} />);

    expect(html).toMatch(/<input[^>]* disabled=""/);
  });

  it("is not possible for a full lineup", () => {
    const media = ["a", "b", "c", "d", "e"].map((id) => ({ id }));
    render(<LineupMedia lineupId="7" media={media} />);

    expect(picker()).toBeDisabled();
    expect(screen.getByText(/Delete one to add another/)).toBeInTheDocument();
  });
});

describe("deleting a screenshot", () => {
  it("removes it", async () => {
    del.mockResolvedValue({ response: { ok: true } });
    render(<LineupMedia lineupId="7" media={[{ id: "a" }, { id: "b" }]} />);

    await userEvent.click(
      screen.getByRole("button", { name: "Delete screenshot 1" }),
    );

    await waitFor(() => expect(shots()).toHaveLength(1));
    expect(shots()[0]).toHaveAttribute("src", "/api/lineups/7/media/b");
    expect(del).toHaveBeenCalledWith("/lineups/{id}/media/{mediaId}", {
      params: { path: { id: "7", mediaId: "a" } },
    });
    expect(refresh).toHaveBeenCalled();
  });

  it("keeps it when that fails", async () => {
    del.mockRejectedValue(new TypeError("offline"));
    render(<LineupMedia lineupId="7" media={[{ id: "a" }]} />);

    await userEvent.click(
      screen.getByRole("button", { name: "Delete screenshot 1" }),
    );

    expect(await screen.findByRole("alert")).toHaveTextContent("not reachable");
    expect(shots()).toHaveLength(1);
  });
});
