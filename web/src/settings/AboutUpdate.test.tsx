import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";
import { cleanup, render, screen, waitFor } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { setCsrfToken } from "../api/client.ts";
import { mockApi } from "../test/helpers.ts";
import { AboutPane, upgradeLabel } from "./AboutPane.tsx";

// GONZBD-341: About tells of a new release and offers Back up now, with the
// passphrase option of the Backup pane. Nothing is installed by Gonzo.

beforeEach(() => setCsrfToken("tok"));
afterEach(() => {
  cleanup();
  vi.unstubAllGlobals();
});

const about = (updates: Record<string, unknown>) => ({
  version: "0.22.1",
  commit: "abc",
  build_date: "2026-12-30",
  go_version: "go1.25",
  os: "linux",
  arch: "amd64",
  licences: [],
  updates,
});

const newer = {
  enabled: true,
  latest: "0.23.0",
  url: "https://github.com/piwi3910/gonzo/releases/tag/v0.23.0",
  newer: true,
  checked_at: "2026-12-30T08:00:00Z",
  ok: true,
};

function setup(updates: Record<string, unknown>) {
  const push = vi.fn();
  const api = mockApi({
    "GET /api/v1/about": about(updates),
    "POST /api/v1/backups": {
      name: "backup-20261230T080000Z.tar.gz",
      kind: "manual",
      label: "before-0_23_0",
    },
  });
  vi.stubGlobal("fetch", api.fetch);
  render(<AboutPane push={push} />);
  return { api, push };
}

const backups = (api: ReturnType<typeof mockApi>) =>
  api.calls.filter((c) => c.method === "POST" && c.path === "/api/v1/backups");

describe("About, a newer release", () => {
  it("shows the version, release notes, last check and Back up now, and says nothing is installed", async () => {
    setup(newer);
    expect(await screen.findByText("Gonzo 0.23.0 is available")).toBeTruthy();
    const notes = screen.getAllByRole("link", { name: "Release notes" });
    expect(notes[0].getAttribute("href")).toBe(newer.url);
    expect(screen.getAllByText(/Last checked/).length).toBeGreaterThan(0);
    expect(screen.getByRole("button", { name: "Back up now" })).toBeTruthy();
    expect(
      screen.getByText(/Gonzo installs nothing itself/, { exact: false }),
    ).toBeTruthy();
  });

  it("backs up with a label made from the version and no passphrase", async () => {
    const { api, push } = setup(newer);
    await userEvent.click(
      await screen.findByRole("button", { name: "Back up now" }),
    );
    await waitFor(() => expect(backups(api)).toHaveLength(1));
    expect(JSON.parse(String(backups(api)[0].body))).toEqual({
      label: "before-0_23_0",
    });
    await waitFor(() =>
      expect(push).toHaveBeenCalledWith(
        expect.objectContaining({ tone: "good", title: "Backup made" }),
      ),
    );
  });

  it("offers the passphrase option of the Backup pane and sends it with the label", async () => {
    const { api } = setup(newer);
    await userEvent.click(
      await screen.findByRole("button", { name: "Back up with a passphrase" }),
    );
    await userEvent.type(screen.getByLabelText("Passphrase"), "correct horse");
    await userEvent.type(
      screen.getByLabelText("Repeat passphrase"),
      "correct horse",
    );
    await userEvent.click(
      screen.getByRole("button", { name: "Back up with passphrase" }),
    );
    await waitFor(() => expect(backups(api)).toHaveLength(1));
    expect(JSON.parse(String(backups(api)[0].body))).toEqual({
      label: "before-0_23_0",
      passphrase: "correct horse",
    });
  });

  it("makes labels the server accepts", () => {
    expect(upgradeLabel("0.23.0")).toBe("before-0_23_0");
    expect(upgradeLabel("1.0.0-rc.1+x".repeat(5)).length).toBeLessThanOrEqual(
      40,
    );
    expect(upgradeLabel("1.0.0-rc.1")).toMatch(/^[A-Za-z0-9_-]+$/);
  });
});

describe("About, nothing newer", () => {
  it.each([
    ["up to date", { ...newer, newer: false, latest: "0.22.1" }],
    ["check off", { enabled: false, newer: false, ok: false }],
  ])("shows no prompt when %s", async (_n, updates) => {
    setup(updates);
    expect(await screen.findByText("Latest release")).toBeTruthy();
    expect(screen.queryByRole("button", { name: "Back up now" })).toBeNull();
    expect(screen.queryByRole("link", { name: "Release notes" })).toBeNull();
    expect(screen.queryByText(/is available/)).toBeNull();
    expect(screen.queryByText(/installs nothing/)).toBeNull();
  });
});
