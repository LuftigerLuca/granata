import {
  act,
  fireEvent,
  render,
  screen,
  waitFor,
  within,
} from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { renderToString } from "react-dom/server";
import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";
import type { Demo } from "@/lib/demos/upload";

const get = vi.fn();
const del = vi.fn();
const uploadDemo = vi.fn();
vi.mock("@/lib/api/client", () => ({
  createApiClient: () => ({ GET: get, DELETE: del }),
}));
vi.mock("@/lib/demos/upload", async (original) => ({
  ...(await original<typeof import("@/lib/demos/upload")>()),
  uploadDemo: (...args: unknown[]) => uploadDemo(...args),
}));
vi.mock("@/lib/demos/queries", () => ({
  getDemos: async () => [demo({ fileName: "stored.dem" })],
}));

vi.mock("@/lib/maps", () => ({ getMaps: async () => maps }));

import { DemoUploads } from "./demo-uploads";
import { DemosContent } from "./demos-page-content";

const maps = [{ slug: "nuke", name: "Nuke" }];

function demo(values: Partial<Demo> = {}): Demo {
  return {
    id: "1",
    fileName: "match.dem",
    size: 250_400_000,
    received: 250_400_000,
    status: "done",
    map: "nuke",
    throws: 312,
    createdAt: "2031-02-03T04:05:06Z",
    ...values,
  };
}

const file = new File(["demo"], "match.dem");
const picker = () => screen.getByLabelText("Upload a demo");
const rows = () =>
  within(screen.getByRole("list", { name: "Demos" })).getAllByRole("listitem");

beforeEach(() => vi.resetAllMocks());
afterEach(() => vi.useRealTimers());

describe("DemoUploads", () => {
  it("shows the stored demos with their status", async () => {
    render(await DemosContent());

    expect(rows()).toHaveLength(1);
    expect(rows()[0]).toHaveTextContent("stored.dem");
    expect(rows()[0]).toHaveTextContent("251 MB");
    expect(rows()[0]).toHaveTextContent("Nuke: 312 throws");
    expect(screen.getByRole("status")).toHaveTextContent("Done");
    expect(
      screen.getByRole("link", { name: "Pick lineups from stored.dem" }),
    ).toHaveAttribute("href", "/demos/1");
  });

  it("offers nothing to pick from a demo without throws", () => {
    render(<DemoUploads maps={maps} demos={[demo({ throws: 0 })]} />);

    expect(rows()[0]).toHaveTextContent("Nuke: 0 throws");
    expect(screen.queryByRole("link")).not.toBeInTheDocument();
  });

  it("offers nothing to pick from a demo on an inactive map", () => {
    render(<DemoUploads maps={maps} demos={[demo({ map: "train" })]} />);

    expect(rows()[0]).toHaveTextContent("train: 312 throws");
    expect(screen.queryByRole("link")).not.toBeInTheDocument();
  });

  it("says when there are no demos", () => {
    render(<DemoUploads maps={maps} demos={[]} />);

    expect(screen.getByText("You have no demos yet.")).toBeInTheDocument();
  });

  it.each([
    ["incomplete", "ends too early"],
    ["damaged", "is damaged"],
    ["unknown_map", "does not have the map"],
    ["internal", "went wrong on the server"],
  ] as const)("explains the problem %s", (problem, text) => {
    render(
      <DemoUploads
        maps={maps}
        demos={[demo({ status: "failed", problem, map: undefined })]}
      />,
    );

    expect(screen.getByRole("status")).toHaveTextContent("Failed");
    expect(rows()[0]).toHaveTextContent(text);
    expect(rows()[0]).not.toHaveTextContent("Only the throws and rounds");
  });

  it("says when only a part of the throws was found", () => {
    render(
      <DemoUploads
        maps={maps}
        demos={[demo({ problem: "incomplete", throws: 1 })]}
      />,
    );

    expect(screen.getByRole("status")).toHaveTextContent("Done");
    expect(rows()[0]).toHaveTextContent("Nuke: 1 throw");
    expect(rows()[0]).toHaveTextContent("Only the throws and rounds before");
  });

  it("shows the progress of an upload and then the demo", async () => {
    let finish: (result: unknown) => void = () => {};
    uploadDemo.mockReturnValue(new Promise((resolve) => (finish = resolve)));
    render(
      <DemoUploads
        maps={maps}
        demos={[demo({ id: "2", status: "uploading" })]}
      />,
    );

    await userEvent.upload(picker(), file);
    expect(picker()).toBeDisabled();
    const [sent, { onProgress }] = uploadDemo.mock.calls[0];
    expect(sent).toBe(file);
    act(() => onProgress(demo({ id: "2", size: 200, received: 50 })));

    expect(
      screen.getByRole("progressbar", { name: "Uploading match.dem" }),
    ).toHaveAttribute("aria-valuenow", "50");
    // It is not listed a second time.
    expect(screen.queryByRole("list")).not.toBeInTheDocument();
    expect(screen.queryByText("You have no demos yet.")).toBeNull();
    expect(fireEvent(window, new Event("beforeunload", { cancelable: true }))) // the browser asks before it leaves
      .toBe(false);

    await act(async () =>
      finish({ status: "uploaded", demo: demo({ id: "2" }) }),
    );

    expect(screen.queryByRole("progressbar")).not.toBeInTheDocument();
    expect(rows()).toHaveLength(1);
    expect(picker()).toBeEnabled();
    expect(
      fireEvent(window, new Event("beforeunload", { cancelable: true })),
    ).toBe(true);
  });

  it("cancels an upload", async () => {
    uploadDemo.mockImplementation(
      (_, { onProgress, signal }) =>
        new Promise((resolve) => {
          onProgress(demo({ received: 0 }));
          signal.addEventListener("abort", () =>
            resolve({ status: "cancelled" }),
          );
        }),
    );
    render(<DemoUploads maps={maps} demos={[]} />);
    await userEvent.upload(picker(), file);

    await userEvent.click(screen.getByRole("button", { name: "Cancel" }));

    expect(
      await screen.findByText("You have no demos yet."),
    ).toBeInTheDocument();
    expect(screen.queryByRole("alert")).not.toBeInTheDocument();
  });

  it("shows why an upload failed", async () => {
    uploadDemo.mockResolvedValue({ status: "failed", message: "not a demo" });
    render(<DemoUploads maps={maps} demos={[]} />);

    await userEvent.upload(picker(), file);

    expect(await screen.findByRole("alert")).toHaveTextContent("not a demo");
  });

  it("refuses another file without an upload", () => {
    render(<DemoUploads maps={maps} demos={[]} />);

    fireEvent.change(picker(), {
      target: { files: [new File(["x"], "match.zip")] },
    });

    expect(screen.getByRole("alert")).toHaveTextContent("Choose a .dem file");
    expect(uploadDemo).not.toHaveBeenCalled();
  });

  it("does nothing when the file dialog is cancelled", () => {
    render(<DemoUploads maps={maps} demos={[]} />);

    fireEvent.change(picker(), { target: { files: [] } });

    expect(uploadDemo).not.toHaveBeenCalled();
  });

  it("takes no file before the page reacts to input", () => {
    expect(renderToString(<DemoUploads maps={maps} demos={[]} />)).toMatch(
      /<input[^>]* disabled=""/,
    );
  });

  it("follows the processing until it has ended", async () => {
    vi.useFakeTimers();
    render(<DemoUploads maps={maps} demos={[demo({ status: "waiting" })]} />);
    expect(screen.getByRole("status")).toHaveTextContent("Waiting");
    const next = () => act(() => vi.advanceTimersByTimeAsync(2000));

    get.mockResolvedValueOnce({
      data: [demo({ status: "running" })],
      response: { ok: true },
    });
    await next();
    expect(screen.getByRole("status")).toHaveTextContent("Processing…");

    get.mockRejectedValueOnce(new TypeError("network"));
    await next();
    expect(screen.getByRole("status")).toHaveTextContent("Processing…");

    get.mockResolvedValueOnce({ data: [demo()], response: { ok: true } });
    await next();
    expect(screen.getByRole("status")).toHaveTextContent("Done");

    await next();
    expect(get).toHaveBeenCalledTimes(3);
  });

  it("ignores an answer after the page was left", async () => {
    vi.useFakeTimers();
    let finish: (result: unknown) => void = () => {};
    get.mockReturnValue(new Promise((resolve) => (finish = resolve)));
    const { unmount } = render(
      <DemoUploads maps={maps} demos={[demo({ status: "running" })]} />,
    );
    await act(() => vi.advanceTimersByTimeAsync(2000));

    unmount();
    finish({ data: [], response: { ok: true } });
    await vi.advanceTimersByTimeAsync(5000);

    expect(get).toHaveBeenCalledTimes(1);
  });

  it("deletes a demo", async () => {
    del.mockResolvedValue({ response: { ok: true } });
    render(
      <DemoUploads
        maps={maps}
        demos={[demo(), demo({ id: "2", fileName: "b.dem" })]}
      />,
    );

    await userEvent.click(
      screen.getByRole("button", { name: "Delete match.dem" }),
    );

    await waitFor(() => expect(rows()).toHaveLength(1));
    expect(rows()[0]).toHaveTextContent("b.dem");
    expect(del).toHaveBeenCalledWith("/demos/{id}", {
      params: { path: { id: "1" } },
    });
  });

  it("keeps a demo that could not be deleted", async () => {
    del.mockRejectedValue(new TypeError("network"));
    render(<DemoUploads maps={maps} demos={[demo()]} />);

    await userEvent.click(
      screen.getByRole("button", { name: "Delete match.dem" }),
    );

    expect(await screen.findByRole("alert")).toHaveTextContent("not reachable");
    expect(rows()).toHaveLength(1);
  });
});
