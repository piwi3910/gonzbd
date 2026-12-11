import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";
import { cleanup, render, screen, waitFor } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { setCsrfToken } from "../api/client.ts";
import { initialStream } from "../events/stream.ts";
import { LiveContext, type LiveView } from "../events/useEventStream.ts";
import { mockApi } from "../test/helpers.ts";
import { DownloadsSection } from "./DownloadsSection.tsx";

const status = {
  downloads_paused: false,
  postprocessing_paused: false,
  bandwidth_limit: 50 * 1024 * 1024,
};

function setup(extra: Record<string, unknown> = {}) {
  const api = mockApi({
    "GET /api/v1/status": status,
    "GET /api/v1/settings/downloads": { cancel_policy: "retain" },
    "GET /api/v1/history/retention": {
      history_retention_days: 30,
      history_retention_count: 0,
    },
    ...extra,
  });
  vi.stubGlobal("fetch", api.fetch);
  render(<DownloadsSection />);
  return api;
}

const bodyOf = (
  calls: { method: string; path: string; body: unknown }[],
  path: string,
) =>
  JSON.parse(
    calls.find((c) => c.method === "PUT" && c.path === path)!.body as string,
  );

beforeEach(() => setCsrfToken("tok"));
afterEach(() => {
  cleanup();
  vi.unstubAllGlobals();
});

describe("Downloads section", () => {
  // The limit is shown in the largest even unit and saved back as bytes per second through /status.
  it("shows and saves the bandwidth limit in bytes per second", async () => {
    const { calls } = setup({ "PUT /api/v1/status": status });
    const limit = await screen.findByLabelText("Limit");
    await waitFor(() => expect((limit as HTMLInputElement).value).toBe("50"));
    await userEvent.clear(limit);
    await userEvent.type(limit, "1.5");
    await userEvent.click(
      screen.getByRole("button", { name: "Save bandwidth limit" }),
    );
    await waitFor(() =>
      expect(calls.some((c) => c.method === "PUT")).toBe(true),
    );
    expect(bodyOf(calls, "/api/v1/status")).toEqual({
      bandwidth_limit: 1572864,
    });
    expect(await screen.findByText("Bandwidth limit saved.")).toBeTruthy();
  });

  // A non-number must stay in the form with a message at the field.
  it("rejects a bad bandwidth value inline", async () => {
    const { calls } = setup();
    const limit = await screen.findByLabelText("Limit");
    await waitFor(() => expect((limit as HTMLInputElement).value).toBe("50"));
    await userEvent.clear(limit);
    await userEvent.type(limit, "lots");
    await userEvent.click(
      screen.getByRole("button", { name: "Save bandwidth limit" }),
    );
    expect(screen.getByText(/Enter a number, 0 or more/)).toBeTruthy();
    expect(limit.getAttribute("aria-invalid")).toBe("true");
    expect(calls.some((c) => c.method === "PUT")).toBe(false);
  });

  // The cancel policy has its own endpoint; choosing delete must be sent as "delete".
  it("saves the cancel policy", async () => {
    const { calls } = setup({
      "PUT /api/v1/settings/downloads": { cancel_policy: "delete" },
    });
    const select = await screen.findByLabelText("Downloaded files");
    await waitFor(() =>
      expect((select as HTMLSelectElement).disabled).toBe(false),
    );
    await userEvent.selectOptions(select, "delete");
    await userEvent.click(
      screen.getByRole("button", { name: "Save cancel behaviour" }),
    );
    await waitFor(() =>
      expect(calls.some((c) => c.method === "PUT")).toBe(true),
    );
    expect(bodyOf(calls, "/api/v1/settings/downloads")).toEqual({
      cancel_policy: "delete",
    });
  });

  // Without the endpoint the cancel-policy form disappears but the rest still works.
  it("hides the cancel policy form on a server without it", async () => {
    setup({
      "GET /api/v1/settings/downloads": new Response("{}", { status: 404 }),
    });
    await screen.findByLabelText("Keep entries for (days)");
    expect(screen.queryByLabelText("Downloaded files")).toBeNull();
  });

  // Retention takes whole numbers only; the request carries both limits as numbers.
  it("validates and saves history retention", async () => {
    const { calls } = setup({ "PUT /api/v1/history/retention": {} });
    const days = await screen.findByLabelText("Keep entries for (days)");
    await waitFor(() => expect((days as HTMLInputElement).value).toBe("30"));
    await userEvent.clear(days);
    await userEvent.type(days, "-3");
    await userEvent.click(
      screen.getByRole("button", { name: "Save history retention" }),
    );
    expect(screen.getByText("Enter a whole number, 0 or more.")).toBeTruthy();
    expect(calls.some((c) => c.method === "PUT")).toBe(false);
    await userEvent.clear(days);
    await userEvent.type(days, "90");
    await userEvent.type(screen.getByLabelText("Keep at most (entries)"), "5");
    await userEvent.click(
      screen.getByRole("button", { name: "Save history retention" }),
    );
    await waitFor(() =>
      expect(calls.some((c) => c.method === "PUT")).toBe(true),
    );
    expect(bodyOf(calls, "/api/v1/history/retention")).toEqual({
      history_retention_days: 90,
      history_retention_count: 5,
    });
  });
});

describe("Downloads section live updates", () => {
  const live = (bandwidth_limit: number): LiveView => ({
    stream: { ...initialStream, status: { ...status, bandwidth_limit } },
    connection: "open",
    refetchTick: 0,
    batchTick: 1,
  });
  const ui = (v: LiveView) => (
    <LiveContext.Provider value={v}>
      <DownloadsSection />
    </LiveContext.Provider>
  );

  // A limit changed by a schedule or another client must show without a reload, but never
  // replace a value the user is typing.
  it("follows the status topic until the user edits the limit", async () => {
    const api = mockApi({
      "GET /api/v1/status": status,
      "GET /api/v1/settings/downloads": { cancel_policy: "retain" },
      "GET /api/v1/history/retention": {
        history_retention_days: 30,
        history_retention_count: 0,
      },
    });
    vi.stubGlobal("fetch", api.fetch);
    const { rerender } = render(ui({ ...live(0), stream: initialStream }));
    const limit = (await screen.findByLabelText("Limit")) as HTMLInputElement;
    await waitFor(() => expect(limit.value).toBe("50"));

    rerender(ui(live(25 * 1024 * 1024)));
    await waitFor(() => expect(limit.value).toBe("25"));

    await userEvent.clear(limit);
    await userEvent.type(limit, "7");
    rerender(ui(live(10 * 1024 * 1024)));
    expect(limit.value).toBe("7");
  });
});
