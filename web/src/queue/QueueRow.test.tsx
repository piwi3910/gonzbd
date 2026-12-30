import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";
import { cleanup, render, screen, within } from "@testing-library/react";
import { setCsrfToken } from "../api/client.ts";
import { Shell } from "../shell/Shell.tsx";
import {
  idleStatus,
  queueJob,
  queueList,
  queueSummary,
} from "../test/fixtures.ts";
import { FakeEventSource, mockApi, session } from "../test/helpers.ts";

function setup() {
  const api = mockApi({
    "GET /api/v1/queue": queueList([
      queueJob("a", { state: "paused", paused_reason: "start_paused" }),
      queueJob("b", { state: "paused" }),
      queueJob("c", {
        state: "paused",
        source_kind: "torrent",
        paused_reason: "protocol_disabled",
        paused_params: { protocol: "torrent" },
      }),
      queueJob("d", {
        state: "paused",
        source_kind: "torrent",
        paused_reason: "protocol_paused",
        paused_params: { protocol: "torrent" },
      }),
    ]),
    "GET /api/v1/queue/summary": queueSummary({ total: 4 }),
    "GET /api/v1/history": { total: 0, limit: 10, offset: 0, jobs: [] },
    "GET /api/v1/seeding": { total: 0, jobs: [] },
    "GET /api/v1/queue/order": {
      placement: "priority",
      small_first: true,
      small_seconds: 60,
    },
    "GET /api/v1/line-speed": {
      bytes_per_sec: 0,
      measured: false,
      samples: 0,
      small_bytes: 0,
    },
    "GET /api/v1/status": idleStatus,
    "GET /api/v1/categories": { categories: [] },
    "POST /api/v1/jobs/a/resume": queueJob("a"),
  });
  vi.stubGlobal("fetch", api.fetch);
  render(<Shell session={session} onLogout={() => undefined} />);
  return api;
}

const row = (name: string) =>
  screen.getByRole("link", { name }).closest("tr")! as HTMLElement;

beforeEach(() => {
  FakeEventSource.reset();
  vi.stubGlobal("EventSource", FakeEventSource);
  window.location.hash = "#/downloads";
  setCsrfToken("tok");
});
afterEach(() => {
  cleanup();
  vi.unstubAllGlobals();
});

describe("queue row of a job added paused (GONZBD-313)", () => {
  // Fails if a job with paused_reason start_paused shows no note, a job the user paused shows it,
  // or the row of the job added paused offers no Resume.
  it("says the job was added paused and offers Resume", async () => {
    setup();
    await screen.findByRole("link", { name: "Show a" });
    expect(
      within(row("Show a")).getByText("Added paused: resume to start"),
    ).toBeTruthy();
    expect(
      within(row("Show a")).getByRole("button", { name: /Resume/ }),
    ).toBeTruthy();
    expect(
      within(row("Show b")).queryByText("Added paused: resume to start"),
    ).toBeNull();
  });
});

describe("queue row of a job its protocol switch paused (GONZBD-308)", () => {
  // Fails if a job paused by switching its protocol off does not say which protocol is off.
  it("names the protocol that is switched off", async () => {
    setup();
    await screen.findByRole("link", { name: "Show c" });
    expect(
      within(row("Show c")).getByText("Paused: BitTorrent is switched off"),
    ).toBeTruthy();
    expect(within(row("Show b")).queryByText(/is switched off/)).toBeNull();
  });
});

describe("queue row of a job its protocol pause paused (GONZBD-311)", () => {
  // Fails if a job paused by pausing its protocol does not say which protocol is paused.
  it("names the protocol that is paused", async () => {
    setup();
    await screen.findByRole("link", { name: "Show d" });
    expect(
      within(row("Show d")).getByText("Paused: BitTorrent is paused"),
    ).toBeTruthy();
    expect(within(row("Show b")).queryByText(/is paused/)).toBeNull();
  });
});
