import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";
import {
  cleanup,
  render,
  screen,
  waitFor,
  within,
} from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { setCsrfToken } from "../api/client.ts";
import { mockApi } from "../test/helpers.ts";
import { ImportPage } from "./ImportPage.tsx";
import { baseRoutes, importPreview, importResult } from "./testFixtures.ts";

beforeEach(() => setCsrfToken("tok"));
afterEach(() => {
  cleanup();
  vi.unstubAllGlobals();
  window.location.hash = "";
});

function setup(extra: Record<string, unknown> = {}) {
  const api = mockApi({
    ...baseRoutes(),
    "POST /api/v1/import/sabnzbd/preview": importPreview,
    "POST /api/v1/import/sabnzbd/apply": importResult,
    "POST /api/v1/import/sabnzbd/cancel": { cancelled: true },
    ...extra,
  });
  vi.stubGlobal("fetch", api.fetch);
  render(<ImportPage />);
  return api;
}

async function preview() {
  const input = await screen.findByLabelText(
    "SABnzbd config file (sabnzbd.ini)",
  );
  await userEvent.upload(
    input,
    new File(["[misc]\n"], "sabnzbd.ini", { type: "text/plain" }),
  );
  await userEvent.click(screen.getByRole("button", { name: "Preview import" }));
  await screen.findByRole("heading", { name: "Servers" });
}

const applied = (api: ReturnType<typeof mockApi>) =>
  JSON.parse(
    String(
      api.calls.find((c) => c.path === "/api/v1/import/sabnzbd/apply")?.body,
    ),
  );

describe("Import from SABnzbd", () => {
  it("starts with the upload step and its promises", async () => {
    setup();
    expect(
      await screen.findByRole("heading", {
        name: "Import from SABnzbd",
        level: 1,
      }),
    ).toBeTruthy();
    expect(
      screen
        .getByText("Upload sabnzbd.ini")
        .closest("li")
        ?.getAttribute("aria-current"),
    ).toBe("step");
    expect(
      screen.getByText(/never the queue|not imported and no scripts are run/i),
    ).toBeTruthy();
  });

  it("asks for a file before previewing", async () => {
    setup();
    await userEvent.click(
      await screen.findByRole("button", { name: "Preview import" }),
    );
    expect(
      await screen.findByText("Choose your sabnzbd.ini file first."),
    ).toBeTruthy();
  });

  it("shows the server's refusal of a file that is not sabnzbd.ini", async () => {
    setup({
      "POST /api/v1/import/sabnzbd/preview": () =>
        new Response(JSON.stringify({ error: "this is not a sabnzbd.ini" }), {
          status: 422,
        }),
    });
    const input = await screen.findByLabelText(
      "SABnzbd config file (sabnzbd.ini)",
    );
    await userEvent.upload(input, new File(["x"], "x.ini"));
    await userEvent.click(
      screen.getByRole("button", { name: "Preview import" }),
    );
    expect(await screen.findByText("this is not a sabnzbd.ini")).toBeTruthy();
  });

  // The review must tell new from duplicate from changed, and say why something is not imported.
  it("shows per-item status, the decision dropdown and the reasons", async () => {
    setup();
    await preview();
    const alpha = screen.getByText("news.alpha.example:563").closest("tr")!;
    expect(within(alpha).getByText("New").className).toContain(
      "az-badge--good",
    );
    expect(within(alpha).getByText("Add as Alpha EU")).toBeTruthy();
    const bravo = screen.getByText("news.bravo.example:443").closest("tr")!;
    expect(within(bravo).getByText("Matches Bravo US").className).toContain(
      "az-badge--warn",
    );
    const choice = within(bravo).getByLabelText("Duplicate action for Bravo");
    expect((choice as HTMLSelectElement).value).toBe("skip");
    expect(within(alpha).queryByRole("combobox")).toBeNull();
    // A server that cannot be imported says why and cannot be ticked.
    const broken = screen
      .getByText("the server has no host name")
      .closest("tr")!;
    expect(
      (within(broken).getByRole("checkbox") as HTMLInputElement).disabled,
    ).toBe(true);

    const tv = screen.getByText("tv", { selector: ".gz-chip" }).closest("tr")!;
    expect(within(tv).getByText("Changes priority to High")).toBeTruthy();
    expect(
      within(
        screen.getByText("movies", { selector: ".gz-chip" }).closest("tr")!,
      ).getByText("Same as current"),
    ).toBeTruthy();
    expect(
      within(
        screen.getByText("anime", { selector: ".gz-chip" }).closest("tr")!,
      ).getByText("New"),
    ).toBeTruthy();
    expect(screen.getByText("Replaces current key")).toBeTruthy();

    expect(screen.getByText("Post-processing scripts (3)")).toBeTruthy();
    expect(screen.getByText("Never run; use webhooks instead")).toBeTruthy();
    expect(screen.getByText("Never migrated, by design")).toBeTruthy();
    await userEvent.click(screen.getByText(/All settings in the file/));
    expect(screen.getByText("scripts are never run")).toBeTruthy();
    // The summary cards count what is selected, what needs a decision and what is out.
    expect(
      screen.getByText("Will import").closest(".az-stat")?.textContent,
    ).toContain("settings");
    expect(screen.getByText(/Post-processing, RSS/)).toBeTruthy();
    // The feeds: addresses redacted, a duplicate is off, gaps are listed.
    const feedTv = screen
      .getByText("tv", { selector: ".az-table__primary" })
      .closest("tr")!;
    expect(within(feedTv).getByText(/apikey=REDACTED/)).toBeTruthy();
    expect(
      within(feedTv).getByText(/a minimum age has no counterpart/),
    ).toBeTruthy();
    const feedMovies = screen
      .getByText("movies", { selector: ".az-table__primary" })
      .closest("tr")!;
    expect(
      within(feedMovies).getByText("Already here as Old movies"),
    ).toBeTruthy();
    expect(
      (within(feedMovies).getByRole("checkbox") as HTMLInputElement).checked,
    ).toBe(false);
  });

  // Per-item choices and the path map are the whole point of the apply step.
  it("applies with the chosen duplicate action and the path map", async () => {
    const api = setup();
    await preview();
    await userEvent.selectOptions(
      screen.getByLabelText("Duplicate action for Bravo"),
      "add_second",
    );
    // The unmapped watch folder gets a target; the suggested one is already filled in.
    const incomplete = screen.getByLabelText(
      "Maps to for /mnt/user/downloads/incomplete",
    );
    expect((incomplete as HTMLInputElement).value).toBe(
      "/downloads/incomplete",
    );
    expect(await screen.findByText("Not mapped")).toBeTruthy();
    await userEvent.type(
      screen.getByLabelText("Maps to for /mnt/user/watch"),
      "/watch",
    );
    expect((await screen.findAllByText(/Writable/)).length).toBeGreaterThan(0);
    // Untick the category that only differs by one field and the key that replaces the current one.
    await userEvent.click(
      screen.getByRole("checkbox", { name: "Import category tv" }),
    );
    await userEvent.click(
      screen.getByRole("button", { name: /^Apply \d+ settings?$/ }),
    );
    await waitFor(() => expect(applied(api).token).toBe("tok-1"));
    const body = applied(api);
    expect(body.actions).toEqual({
      "server:servers/b": "add_second",
      "category:movies": "replace",
      "category:tv": "skip",
    });
    expect(body.servers).toEqual(["servers/a", "servers/b"]);
    expect(body.categories).toEqual(["movies", "anime"]);
    expect(body.path_map).toEqual([
      { from: "/mnt/user/downloads/incomplete", to: "/downloads/incomplete" },
      { from: "/mnt/user/watch", to: "/watch" },
    ]);
    // The main key replaces the one in use and is ticked by default, so the flag goes along.
    expect(body.replace_api_keys).toBe(true);
    expect(await screen.findByText("Import finished.")).toBeTruthy();
    expect(
      screen.getByText(/pre-import-sabnzbd.tar.gz was made first/),
    ).toBeTruthy();
  });

  it("keeps a duplicate out unless a choice other than skip is made", async () => {
    const api = setup();
    await preview();
    await userEvent.click(
      screen.getByRole("button", { name: /^Apply \d+ settings?$/ }),
    );
    await waitFor(() => expect(applied(api).token).toBe("tok-1"));
    expect(applied(api).actions["server:servers/b"]).toBe("skip");
    expect(applied(api).servers).toEqual(["servers/a"]);
    // The duplicate feed is off by default; the new one goes in.
    expect(applied(api).feeds).toEqual(["tv"]);
  });

  it("applies nothing when nothing is selected", async () => {
    setup({
      "POST /api/v1/import/sabnzbd/preview": {
        ...importPreview,
        servers: [],
        categories: [],
        api_keys: [],
        feeds: [],
        path_suggestions: [],
      },
    });
    const input = await screen.findByLabelText(
      "SABnzbd config file (sabnzbd.ini)",
    );
    await userEvent.upload(input, new File(["x"], "sabnzbd.ini"));
    await userEvent.click(
      screen.getByRole("button", { name: "Preview import" }),
    );
    const btn = await screen.findByRole("button", { name: "Apply 0 settings" });
    expect((btn as HTMLButtonElement).disabled).toBe(true);
  });

  it("shows why an apply failed and keeps the review", async () => {
    setup({
      "POST /api/v1/import/sabnzbd/apply": () =>
        new Response(JSON.stringify({ error: "the preview expired" }), {
          status: 404,
        }),
    });
    await preview();
    await userEvent.click(
      screen.getByRole("button", { name: /^Apply \d+ settings?$/ }),
    );
    expect(await screen.findByText("The import failed")).toBeTruthy();
    expect(screen.getByText("the preview expired")).toBeTruthy();
    expect(screen.getByRole("heading", { name: "Servers" })).toBeTruthy();
  });

  it("drops the preview when going back", async () => {
    const api = setup();
    await preview();
    await userEvent.click(screen.getByRole("button", { name: "Back" }));
    expect(
      await screen.findByRole("button", { name: "Preview import" }),
    ).toBeTruthy();
    expect(
      JSON.parse(
        String(
          api.calls.find((c) => c.path === "/api/v1/import/sabnzbd/cancel")
            ?.body,
        ),
      ),
    ).toEqual({ token: "tok-1" });
  });

  it("rolls the last import back from the upload step", async () => {
    const api = setup({
      "GET /api/v1/import/sabnzbd": {
        last: {
          id: "imp-0",
          applied_at: "2026-12-09T20:41:00Z",
          rollback_available: true,
        },
      },
      "POST /api/v1/import/sabnzbd/rollback": { import_id: "imp-0" },
    });
    await userEvent.click(
      await screen.findByRole("button", { name: "Roll back this import" }),
    );
    await waitFor(() =>
      expect(
        JSON.parse(
          String(
            api.calls.find((c) => c.path === "/api/v1/import/sabnzbd/rollback")
              ?.body,
          ),
        ),
      ).toEqual({ id: "imp-0" }),
    );
  });

  it("goes back to Settings when the import is cancelled", async () => {
    setup();
    await userEvent.click(
      await screen.findByRole("button", { name: "Cancel import" }),
    );
    expect(window.location.hash).toBe("#/settings/backup");
  });
});
