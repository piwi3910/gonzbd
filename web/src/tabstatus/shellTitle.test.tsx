import { act, cleanup, render, screen, waitFor } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";
import { setCsrfToken } from "../api/client.ts";
import { Shell } from "../shell/Shell.tsx";
import { queueList, queueSummary } from "../test/fixtures.ts";
import { FakeEventSource, mockApi, session } from "../test/helpers.ts";

const status = {
  downloads_paused: false,
  postprocessing_paused: false,
  bandwidth_limit: 0,
};

function open() {
  const api = mockApi({
    "GET /api/v1/queue": queueList([]),
    "GET /api/v1/queue/summary": queueSummary(),
    "GET /api/v1/history": { total: 0, limit: 5, offset: 0, jobs: [] },
    "GET /api/v1/status": status,
    "GET /api/v1/servers": [],
    "GET /api/v1/settings/general": {
      instance_name: "gonzbd",
      time_zone: "UTC",
      base_url: "",
      base_url_running: "",
      base_url_provisioned: false,
      restart_required: false,
    },
  });
  vi.stubGlobal("fetch", api.fetch);
  render(<Shell session={session} onLogout={() => undefined} />);
}

beforeEach(() => {
  const m = new Map<string, string>();
  Object.defineProperty(window, "localStorage", {
    configurable: true,
    value: {
      getItem: (k: string) => m.get(k) ?? null,
      setItem: (k: string, v: string) => void m.set(k, String(v)),
      removeItem: (k: string) => void m.delete(k),
    },
  });
  FakeEventSource.reset();
  vi.stubGlobal("EventSource", FakeEventSource);
  window.location.hash = "#/queue";
  setCsrfToken("tok");
});
afterEach(() => {
  cleanup();
  vi.unstubAllGlobals();
});

describe("the tab title in the shell", () => {
  it("shows the queue while it downloads, follows the stream, and goes back when switched off", async () => {
    open();
    await waitFor(() => expect(document.title).toMatch(/^↓ .*2 queued/));
    expect(document.title).toMatch(/— Queue · /);

    // A pause arrives on the event stream; the title follows within a second.
    act(() => FakeEventSource.last.emit("hello", { seq: 1 }));
    await act(() => new Promise((r) => setTimeout(r, 50)));
    act(() => {
      FakeEventSource.last.emit("batch", {
        seq: 2,
        items: [
          {
            topic: "queue.summary",
            key: "global",
            data: queueSummary({ downloads_paused: true }),
          },
        ],
      });
    });
    await waitFor(
      () => expect(document.title).toMatch(/^⏸ Paused · 2 queued/),
      {
        timeout: 3000,
      },
    );

    // The preference in Settings, Appearance puts the plain title back at once.
    window.location.hash = "#/settings/appearance";
    const toggle = await screen.findByRole("switch", {
      name: "Show download status in the browser tab and app icon",
    });
    expect((toggle as HTMLInputElement).checked).toBe(true);
    await userEvent.click(toggle);
    await waitFor(() => expect(document.title).toMatch(/^Settings · /));
    expect((toggle as HTMLInputElement).checked).toBe(false);
  });
});
