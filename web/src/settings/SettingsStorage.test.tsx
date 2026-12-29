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
import { Settings } from "./Settings.tsx";
import {
  baseRoutes,
  categories,
  postprocess,
  storage,
  storageSettings,
} from "./testFixtures.ts";

const GIB = 1024 ** 3;

beforeEach(() => setCsrfToken("tok"));
afterEach(() => {
  cleanup();
  vi.unstubAllGlobals();
});

function setup(extra: Record<string, unknown> = {}, param = "storage") {
  const api = mockApi({ ...baseRoutes(), ...extra });
  vi.stubGlobal("fetch", api.fetch);
  render(<Settings route="settings" param={param} />);
  return api;
}

const sent = (
  api: ReturnType<typeof mockApi>,
  method: string,
  path: string,
) => {
  const call = [...api.calls]
    .reverse()
    .find((c) => c.method === method && c.path === path);
  return call ? JSON.parse(String(call.body)) : undefined;
};

const row = (name: string) =>
  screen.getByText(name, { selector: ".gz-chip" }).closest("tr")!;

describe("Categories", () => {
  // The table must show every column of the artboard, with the default category last.
  it("lists the categories with priority, speed cap and unpack, default last", async () => {
    setup();
    await screen.findByText("movies", { selector: ".gz-chip" });
    const rows = screen
      .getAllByRole("row")
      .slice(1)
      .map((r) => r.querySelector(".gz-chip")?.textContent);
    expect(rows).toEqual(["movies", "software", "audio", "* default"]);
    const software = within(row("software"));
    expect(software.getByText("Normal")).toBeTruthy();
    expect(software.getByText("Repair, extract")).toBeTruthy();
    expect(software.getByText("50 MiB/s")).toBeTruthy();
    expect(software.queryByText("Direct unpack")).toBeNull();
    const movies = within(row("movies"));
    expect(movies.getByText("High").className).toContain("az-badge--warn");
    expect(movies.getByText("No limit")).toBeTruthy();
    expect(movies.getByText("Direct unpack")).toBeTruthy();
    expect(within(row("audio")).getByText("Low").className).toContain(
      "az-badge--outline",
    );
    // The default category shows the complete folder it files into.
    expect(
      within(row("* default")).getByText("/downloads/complete"),
    ).toBeTruthy();
  });

  it("opens the first category in the editor, with its match names", async () => {
    setup();
    expect(
      await screen.findByRole("heading", { name: "Edit category · movies" }),
    ).toBeTruthy();
    await userEvent.click(
      screen.getByRole("button", { name: "Edit category software" }),
    );
    expect(
      screen.getByRole("heading", { name: "Edit category · software" }),
    ).toBeTruthy();
    expect(
      (
        screen.getByLabelText(
          "Speed cap for this category",
        ) as HTMLSelectElement
      ).value,
    ).toBe(String(50 * 1024 * 1024));
    expect(screen.getByText("iso")).toBeTruthy();
    expect(screen.getByText("dvd")).toBeTruthy();
    expect(
      (
        screen.getByRole("switch", {
          name: /Always start before/,
        }) as HTMLInputElement
      ).checked,
    ).toBe(true);
  });

  // The default row's edit button must open its editor (scrolled to, first field focused), and save through PUT.
  it("opens the default category editor, saves a change and updates the row", async () => {
    const scroll = vi.fn();
    Element.prototype.scrollIntoView = scroll;
    let saved = false;
    const api = setup({
      "PUT /api/v1/categories/*": () => {
        saved = true;
        return {};
      },
      "GET /api/v1/categories": () => ({
        categories: saved
          ? categories.map((c) => (c.name === "*" ? { ...c, priority: 1 } : c))
          : categories,
      }),
    });
    await userEvent.click(
      await screen.findByRole("button", { name: "Edit category *" }),
    );
    expect(
      await screen.findByRole("heading", { name: "Edit category · default" }),
    ).toBeTruthy();
    expect(scroll).toHaveBeenCalled();
    expect(document.activeElement).toBe(screen.getByLabelText("Output folder"));
    expect((screen.getByLabelText("Name") as HTMLInputElement).disabled).toBe(
      true,
    );
    expect(screen.getByText(/cannot be renamed or deleted/)).toBeTruthy();
    await userEvent.selectOptions(
      screen.getByLabelText("Default priority"),
      "1",
    );
    await userEvent.click(
      screen.getByRole("button", { name: "Save category" }),
    );
    await waitFor(() =>
      expect(sent(api, "PUT", "/api/v1/categories/*")?.priority).toBe(1),
    );
    expect(await screen.findByText("Category * saved")).toBeTruthy();
    await waitFor(() =>
      expect(within(row("* default")).getByText("High")).toBeTruthy(),
    );
  });

  // The cap is a dropdown of presets plus Custom, stored as bytes per second.
  it("picks a preset speed cap, and shows a stored odd cap as Custom with its value", async () => {
    const api = setup({ "PUT /api/v1/categories/software": {} });
    await userEvent.click(
      await screen.findByRole("button", { name: "Edit category software" }),
    );
    const cap = screen.getByLabelText("Speed cap for this category");
    expect(screen.queryByLabelText("Custom speed cap (MiB/s)")).toBeNull();
    await userEvent.selectOptions(cap, String(100 * 1024 * 1024));
    await userEvent.click(
      screen.getByRole("button", { name: "Save category" }),
    );
    await waitFor(() =>
      expect(sent(api, "PUT", "/api/v1/categories/software")?.speed_cap).toBe(
        100 * 1024 * 1024,
      ),
    );
    await userEvent.selectOptions(cap, "none");
    await userEvent.click(
      screen.getByRole("button", { name: "Save category" }),
    );
    await waitFor(() =>
      expect(sent(api, "PUT", "/api/v1/categories/software")?.speed_cap).toBe(
        0,
      ),
    );
  });

  it("shows a cap that is not a preset as Custom with the value filled in", async () => {
    setup({
      "GET /api/v1/categories": {
        categories: categories.map((c) =>
          c.name === "software" ? { ...c, speed_cap: 80 * 1024 * 1024 } : c,
        ),
      },
    });
    await userEvent.click(
      await screen.findByRole("button", { name: "Edit category software" }),
    );
    expect(
      (
        screen.getByLabelText(
          "Speed cap for this category",
        ) as HTMLSelectElement
      ).value,
    ).toBe("custom");
    expect(
      (screen.getByLabelText("Custom speed cap (MiB/s)") as HTMLInputElement)
        .value,
    ).toBe("80");
  });

  // A speed cap, match names and the switches must all reach the server in the shape it reads.
  it("saves speed cap, match names and the switches", async () => {
    const api = setup({ "PUT /api/v1/categories/software": {} });
    await userEvent.click(
      await screen.findByRole("button", { name: "Edit category software" }),
    );
    await userEvent.selectOptions(
      screen.getByLabelText("Speed cap for this category"),
      "custom",
    );
    const cap = screen.getByLabelText("Custom speed cap (MiB/s)");
    await userEvent.clear(cap);
    await userEvent.type(cap, "80");
    const tags = screen.getByLabelText("Match names");
    await userEvent.type(tags, "x86_64{Enter}");
    await userEvent.selectOptions(
      screen.getByLabelText("Default priority"),
      "1",
    );
    await userEvent.click(
      screen.getByRole("switch", { name: /Direct unpack/ }),
    );
    await userEvent.click(
      screen.getByRole("switch", { name: /Always start before/ }),
    );
    await userEvent.click(
      screen.getByRole("button", { name: "Save category" }),
    );
    await waitFor(() =>
      expect(sent(api, "PUT", "/api/v1/categories/software")).toEqual({
        dir: "software",
        priority: 1,
        post_process: 2,
        speed_cap: 80 * 1024 * 1024,
        direct_unpack: true,
        deobfuscate: null,
        remove_samples: null,
        hardlink: null,
        match_patterns: ["iso", "dvd", "x86_64"],
        aliases: [],
        start_before_lower: false,
        encrypted_action: "",
        duplicate_action: "",
        seed_ratio: null,
        seed_minutes: null,
      }),
    );
    expect(await screen.findByText("Category software saved")).toBeTruthy();
  });

  // GONZBD-229: a category sets when its finished torrents stop seeding; empty follows the global setting.
  it("sends the seeding limits of a category, and refuses a ratio that is not a number", async () => {
    // Fails if the limits are not sent as numbers (null for empty), or a bad ratio is sent.
    const api = setup({ "PUT /api/v1/categories/software": {} });
    await userEvent.click(
      await screen.findByRole("button", { name: "Edit category software" }),
    );
    const ratio = screen.getByLabelText("Seed ratio limit");
    await userEvent.type(ratio, "abc");
    await userEvent.click(
      screen.getByRole("button", { name: "Save category" }),
    );
    expect(
      await screen.findByText(
        "Enter a ratio from 0 to 1000, or leave it empty",
      ),
    ).toBeTruthy();
    expect(sent(api, "PUT", "/api/v1/categories/software")).toBeUndefined();
    await userEvent.clear(ratio);
    await userEvent.type(ratio, "2.5");
    await userEvent.type(
      screen.getByLabelText("Seed time limit (minutes)"),
      "0",
    );
    await userEvent.click(
      screen.getByRole("button", { name: "Save category" }),
    );
    await waitFor(() => {
      const body = sent(api, "PUT", "/api/v1/categories/software");
      expect(body?.seed_ratio).toBe(2.5);
      expect(body?.seed_minutes).toBe(0);
    });
  });

  // GONZBD-227: a category sends its torrents to a debrid account; the choice appears only with an account.
  it("sends the debrid account of a category to the server, and hides the choice without an account", async () => {
    // Fails if the choice shows without an account, or the chosen account is not saved with the category.
    const api = setup({
      "PUT /api/v1/categories/software": {},
      "GET /api/v1/settings/debrid-accounts": {
        accounts: [
          {
            id: "deb_1",
            name: "Main",
            service: "realdebrid",
            token: "********",
            created_at: "",
          },
        ],
        services: [],
      },
    });
    await userEvent.click(
      await screen.findByRole("button", { name: "Edit category software" }),
    );
    const pick = await screen.findByLabelText("Send torrents to debrid");
    await userEvent.selectOptions(pick, "deb_1");
    await userEvent.click(
      screen.getByRole("button", { name: "Save category" }),
    );
    await waitFor(() =>
      expect(
        sent(api, "PUT", "/api/v1/categories/software")?.debrid_account,
      ).toBe("deb_1"),
    );
  });

  // GONZBD-295: a category names a group of accounts in priority order.
  it("sends a group of debrid accounts in the order they were chosen", async () => {
    // Fails if the fallbacks are not offered after the first account, an account can be chosen twice,
    // or the group is not sent in order (with the first account also as debrid_account).
    const acct = (id: string, name: string) => ({
      id,
      name,
      service: "realdebrid",
      token: "********",
      created_at: "",
    });
    const api = setup({
      "PUT /api/v1/categories/software": {},
      "GET /api/v1/settings/debrid-accounts": {
        accounts: [
          acct("deb_1", "Main"),
          acct("deb_2", "Spare"),
          acct("deb_3", "Third"),
        ],
        services: [],
      },
    });
    await userEvent.click(
      await screen.findByRole("button", { name: "Edit category software" }),
    );
    expect(screen.queryByLabelText("Add a fallback account")).toBeNull();
    await userEvent.selectOptions(
      await screen.findByLabelText("Send torrents to debrid"),
      "deb_2",
    );
    const add = await screen.findByLabelText("Add a fallback account");
    expect(within(add).queryByRole("option", { name: "Spare" })).toBeNull();
    await userEvent.selectOptions(add, "deb_3");
    await userEvent.selectOptions(
      await screen.findByLabelText("Add a fallback account"),
      "deb_1",
    );
    await userEvent.click(
      screen.getByRole("button", { name: "Save category" }),
    );
    await waitFor(() => {
      const body = sent(api, "PUT", "/api/v1/categories/software");
      expect(body?.debrid_accounts).toEqual(["deb_2", "deb_3", "deb_1"]);
      expect(body?.debrid_account).toBe("deb_2");
    });
  });

  // GONZBD-296: a category hands its NZBs to TorBox Usenet; the choice appears only with a TorBox account.
  it("sends the TorBox Usenet route of a category to the server, and hides it without a TorBox account", async () => {
    // Fails if the route shows without a TorBox account (a Real-Debrid one has no Usenet downloader), or
    // the chosen route is not saved with the category.
    const api = setup({
      "PUT /api/v1/categories/software": {},
      "GET /api/v1/settings/debrid-accounts": {
        accounts: [
          {
            id: "deb_rd",
            name: "RD",
            service: "realdebrid",
            token: "********",
            created_at: "",
          },
          {
            id: "deb_tb",
            name: "TB",
            service: "torbox",
            token: "********",
            created_at: "",
          },
        ],
        services: [],
      },
    });
    await userEvent.click(
      await screen.findByRole("button", { name: "Edit category software" }),
    );
    const pick = await screen.findByLabelText("TorBox Usenet");
    // One TorBox account: no account choice.
    expect(screen.queryByLabelText("TorBox account")).toBeNull();
    await userEvent.selectOptions(pick, "fallback");
    await userEvent.click(
      screen.getByRole("button", { name: "Save category" }),
    );
    await waitFor(() =>
      expect(
        sent(api, "PUT", "/api/v1/categories/software")?.torbox_usenet,
      ).toBe("fallback"),
    );
  });

  it("has no TorBox Usenet choice without a TorBox account", async () => {
    // Fails if the choice shows although no TorBox account exists.
    setup({
      "GET /api/v1/settings/debrid-accounts": {
        accounts: [
          {
            id: "deb_rd",
            name: "RD",
            service: "realdebrid",
            token: "********",
            created_at: "",
          },
        ],
        services: [],
      },
    });
    await userEvent.click(
      await screen.findByRole("button", { name: "Edit category software" }),
    );
    await screen.findByLabelText("Send torrents to debrid");
    expect(screen.queryByLabelText("TorBox Usenet")).toBeNull();
  });

  // GONZBD-293: the ordered routes of a torrent the debrid service has not cached, or cannot say about.
  it("sends the route lists of a category to the server and offers them only with a debrid account", async () => {
    // Fails if the two choices show without an account, offer other orders than send, download or refuse,
    // or are not saved with the category.
    const api = setup({
      "PUT /api/v1/categories/software": {},
      "GET /api/v1/settings/debrid-accounts": {
        accounts: [
          {
            id: "deb_1",
            name: "Main",
            service: "realdebrid",
            token: "********",
            created_at: "",
          },
        ],
        services: [],
      },
    });
    await userEvent.click(
      await screen.findByRole("button", { name: "Edit category software" }),
    );
    const uncached = await screen.findByLabelText("If it is not cached");
    const unknown = screen.getByLabelText("If the service cannot say");
    expect(
      Array.from((uncached as HTMLSelectElement).options).map((o) => o.value),
    ).toEqual(["", "anyway", "torrent", "refuse"]);
    await userEvent.selectOptions(uncached, "torrent");
    await userEvent.selectOptions(unknown, "refuse");
    await userEvent.click(
      screen.getByRole("button", { name: "Save category" }),
    );
    await waitFor(() => {
      const body = sent(api, "PUT", "/api/v1/categories/software");
      expect(body?.debrid_routes).toEqual(["debrid_cached", "torrent"]);
      expect(body?.debrid_unknown_routes).toEqual(["refuse"]);
    });
  });

  it("has no debrid choice without a debrid account", async () => {
    // Fails if the choice shows although no account exists.
    setup();
    await userEvent.click(
      await screen.findByRole("button", { name: "Edit category software" }),
    );
    expect(screen.queryByLabelText("Send torrents to debrid")).toBeNull();
    expect(screen.queryByLabelText("If it is not cached")).toBeNull();
  });

  // GONZBD-187: aliases show as chips, are added and removed, and reach the server.
  it("edits the aliases of a category", async () => {
    const api = setup({
      "GET /api/v1/categories": {
        categories: categories.map((c) =>
          c.name === "movies" ? { ...c, aliases: ["film*", "2???"] } : c,
        ),
      },
      "PUT /api/v1/categories/movies": {},
    });
    await userEvent.click(
      await screen.findByRole("button", { name: "Edit category movies" }),
    );
    expect(screen.getByText("film*")).toBeTruthy();
    expect(screen.getByText("2???")).toBeTruthy();
    expect(
      screen.getByText(/Use \* for any text and \? for one character/),
    ).toBeTruthy();
    await userEvent.type(screen.getByLabelText("Aliases"), "5030{Enter}");
    await userEvent.click(screen.getByRole("button", { name: "Remove film*" }));
    await userEvent.click(
      screen.getByRole("button", { name: "Save category" }),
    );
    await waitFor(() =>
      expect(sent(api, "PUT", "/api/v1/categories/movies")?.aliases).toEqual([
        "2???",
        "5030",
      ]),
    );
  });

  it("refuses aliases that are too long or listed twice", async () => {
    const api = setup({ "PUT /api/v1/categories/audio": {} });
    await userEvent.click(
      await screen.findByRole("button", { name: "Edit category audio" }),
    );
    const input = screen.getByLabelText("Aliases");
    await userEvent.type(input, "Music{Enter}music{Enter}");
    await userEvent.click(
      screen.getByRole("button", { name: "Save category" }),
    );
    expect(await screen.findByText(/"music" is listed twice/)).toBeTruthy();
    expect(sent(api, "PUT", "/api/v1/categories/audio")).toBeUndefined();
    await userEvent.click(screen.getByRole("button", { name: "Remove music" }));
    await userEvent.type(input, `${"a".repeat(101)}{Enter}`);
    await userEvent.click(
      screen.getByRole("button", { name: "Save category" }),
    );
    expect(
      await screen.findByText(/is longer than 100 characters/),
    ).toBeTruthy();
    expect(sent(api, "PUT", "/api/v1/categories/audio")).toBeUndefined();
  });

  it("leaves direct unpack following the default until it is touched", async () => {
    const api = setup({ "PUT /api/v1/categories/audio": {} });
    await userEvent.click(
      await screen.findByRole("button", { name: "Edit category audio" }),
    );
    expect(
      screen.getAllByText(/Follows the default on the Post-processing pane/),
    ).toHaveLength(4);
    await userEvent.click(
      screen.getByRole("button", { name: "Save category" }),
    );
    await waitFor(() => {
      const b = sent(api, "PUT", "/api/v1/categories/audio");
      expect(b.hardlink).toBeNull();
      expect(b.direct_unpack).toBeNull();
      expect(b.deobfuscate).toBeNull();
      expect(b.remove_samples).toBeNull();
    });
  });

  // GONZBD-175, GONZBD-177: the two switches show the default until touched,
  // then send an explicit choice.
  it("sets renaming and sample removal for one category", async () => {
    const api = setup({ "PUT /api/v1/categories/audio": {} });
    await userEvent.click(
      await screen.findByRole("button", { name: "Edit category audio" }),
    );
    const rename = screen.getByRole("switch", { name: /Rename obfuscated/ });
    const samples = screen.getByRole("switch", { name: /Remove sample/ });
    expect((rename as HTMLInputElement).checked).toBe(true);
    expect((samples as HTMLInputElement).checked).toBe(false);
    await userEvent.click(rename);
    await userEvent.click(samples);
    await userEvent.click(
      screen.getByRole("button", { name: "Save category" }),
    );
    await waitFor(() => {
      const b = sent(api, "PUT", "/api/v1/categories/audio");
      expect(b.deobfuscate).toBe(false);
      expect(b.remove_samples).toBe(true);
    });
  });

  // GONZBD-188: the switch shows the default until touched, then sends a choice.
  it("sets hard links for one category", async () => {
    const api = setup({ "PUT /api/v1/categories/audio": {} });
    await userEvent.click(
      await screen.findByRole("button", { name: "Edit category audio" }),
    );
    const link = screen.getByRole("switch", { name: /Hard-link finished/ });
    expect((link as HTMLInputElement).checked).toBe(false);
    await userEvent.click(link);
    await userEvent.click(
      screen.getByRole("button", { name: "Save category" }),
    );
    await waitFor(() => {
      expect(sent(api, "PUT", "/api/v1/categories/audio").hardlink).toBe(true);
    });
  });

  it("refuses a speed cap it cannot read and a duplicate name", async () => {
    setup();
    await userEvent.click(
      await screen.findByRole("button", { name: "Edit category software" }),
    );
    await userEvent.selectOptions(
      screen.getByLabelText("Speed cap for this category"),
      "custom",
    );
    const cap = screen.getByLabelText("Custom speed cap (MiB/s)");
    await userEvent.clear(cap);
    await userEvent.type(cap, "plenty");
    await userEvent.click(
      screen.getByRole("button", { name: "Save category" }),
    );
    expect(await screen.findByText(/Enter a speed in MiB\/s/)).toBeTruthy();

    await userEvent.click(screen.getByRole("button", { name: "Add category" }));
    await userEvent.type(screen.getByLabelText("Name"), "Movies");
    await userEvent.click(
      screen.getByRole("button", { name: "Save category" }),
    );
    expect(
      await screen.findByText(/A category with this name exists/),
    ).toBeTruthy();
    await userEvent.clear(screen.getByLabelText("Name"));
    await userEvent.click(
      screen.getByRole("button", { name: "Save category" }),
    );
    expect(
      await screen.findByText(/Enter a name for the category/),
    ).toBeTruthy();
  });

  it("shows the server's complaint about the output folder next to the field", async () => {
    setup({
      "PUT /api/v1/categories/audio": () =>
        new Response(
          JSON.stringify({
            error: "invalid destination",
            detail: "outside the complete folder",
            field: "dir",
          }),
          { status: 400 },
        ),
    });
    await userEvent.click(
      await screen.findByRole("button", { name: "Edit category audio" }),
    );
    await userEvent.click(
      screen.getByRole("button", { name: "Save category" }),
    );
    expect(
      await screen.findByText(
        "invalid destination: outside the complete folder",
      ),
    ).toBeTruthy();
  });

  it("checks the output folder and shows the result under the field", async () => {
    setup();
    expect(
      await screen.findByText(
        /Writable · 3\.0 TiB free · same disk as complete/,
      ),
    ).toBeTruthy();
  });

  // Order sets precedence: a move must send the whole new order and survive a failure.
  it("reorders with the move buttons and sends the new order", async () => {
    const reordered = [
      categories[0],
      categories[2],
      categories[1],
      categories[3],
    ];
    const api = setup({
      "POST /api/v1/categories/reorder": { categories: reordered },
    });
    await userEvent.click(
      await screen.findByRole("button", { name: "Move down" }),
    );
    await waitFor(() =>
      expect(sent(api, "POST", "/api/v1/categories/reorder")).toEqual({
        order: ["software", "movies", "audio"],
      }),
    );
    await waitFor(() =>
      expect(
        screen
          .getAllByRole("row")
          .slice(1)
          .map((r) => r.querySelector(".gz-chip")?.textContent),
      ).toEqual(["software", "movies", "audio", "* default"]),
    );
    // The first cannot move up and the last cannot move down.
    await userEvent.click(
      screen.getByRole("button", { name: "Edit category software" }),
    );
    expect(
      (
        screen.getByRole("button", {
          name: "Move up",
        }) as HTMLButtonElement
      ).disabled,
    ).toBe(true);
    await userEvent.click(
      screen.getByRole("button", { name: "Edit category audio" }),
    );
    expect(
      (
        screen.getByRole("button", {
          name: "Move down",
        }) as HTMLButtonElement
      ).disabled,
    ).toBe(true);
  });

  it("puts the old order back when the reorder fails", async () => {
    setup({
      "POST /api/v1/categories/reorder": () =>
        new Response(JSON.stringify({ error: "busy" }), { status: 500 }),
    });
    await userEvent.click(
      await screen.findByRole("button", { name: "Move down" }),
    );
    expect(await screen.findByText("Could not reorder")).toBeTruthy();
    expect(
      screen
        .getAllByRole("row")
        .slice(1)
        .map((r) => r.querySelector(".gz-chip")?.textContent),
    ).toEqual(["movies", "software", "audio", "* default"]);
  });

  // Deleting moves queued jobs somewhere; the choice must reach the server.
  it("deletes a category after choosing where its queued jobs go", async () => {
    const api = setup({
      "DELETE /api/v1/categories/audio": { deleted: "audio", reassigned: 2 },
    });
    await userEvent.click(
      await screen.findByRole("button", { name: "Delete category audio" }),
    );
    const dlg = screen.getByRole("dialog", { name: "Delete category audio?" });
    await userEvent.selectOptions(
      within(dlg).getByLabelText("Move queued downloads to"),
      "movies",
    );
    await userEvent.click(
      within(dlg).getByRole("button", { name: "Delete category" }),
    );
    await waitFor(() =>
      expect(api.calls.find((c) => c.method === "DELETE")?.search).toBe(
        "?reassign=movies",
      ),
    );
    expect(await screen.findByText("Category audio deleted")).toBeTruthy();
    expect(screen.getByText("2 jobs moved to movies.")).toBeTruthy();
  });

  it("does not offer to delete the default category", async () => {
    setup();
    await screen.findByText("* default", { selector: ".gz-chip" });
    expect(
      screen.queryByRole("button", { name: "Delete category *" }),
    ).toBeNull();
  });

  it("explains a category list that cannot load", async () => {
    setup({
      "GET /api/v1/categories": () =>
        new Response(JSON.stringify({ error: "database busy" }), {
          status: 500,
        }),
    });
    expect(await screen.findByText("Could not load categories")).toBeTruthy();
    expect(screen.getByText("database busy")).toBeTruthy();
  });
});

describe("Storage", () => {
  const saveStorage = () =>
    userEvent.click(screen.getByRole("button", { name: "Save storage" }));

  // The pane shows the rows of the artboard with the stored values.
  it("shows the folders, threshold, reserve, cleanup and ownership", async () => {
    setup();
    expect(
      ((await screen.findByLabelText("Incomplete folder")) as HTMLInputElement)
        .value,
    ).toBe("/downloads/incomplete");
    expect(
      (screen.getByLabelText("Complete folder") as HTMLInputElement).value,
    ).toBe("/downloads/complete");
    expect(
      (screen.getByLabelText("Pause threshold") as HTMLInputElement).value,
    ).toBe("8%");
    expect(
      (screen.getByLabelText("Extraction reserve") as HTMLInputElement).value,
    ).toBe("1.1 ×");
    expect(
      (
        screen.getByRole("switch", {
          name: "Clean up orphaned files",
        }) as HTMLInputElement
      ).checked,
    ).toBe(true);
    expect(
      (screen.getByLabelText("File owner") as HTMLInputElement).value,
    ).toBe("1000:1000");
    expect((screen.getByLabelText("File mode") as HTMLInputElement).value).toBe(
      "0664",
    );
    expect(screen.getByText(/unknown sizes count as 1.1×/)).toBeTruthy();
    expect(
      screen.getByText(
        "Each folder is checked for permissions and free space when you save",
      ),
    ).toBeTruthy();
  });

  // Each folder gets a verdict from the server's check, not from a guess in the browser.
  it("checks each folder and shows its verdict and disk", async () => {
    const api = setup();
    const label = await screen.findByText("Complete folder");
    const complete = label.closest(".az-set-row") as HTMLElement;
    expect(await within(complete).findByText("Writable")).toBeTruthy();
    expect(
      within(complete).getByText(/different disk|same disk/i),
    ).toBeTruthy();
    await waitFor(() =>
      expect(
        api.calls.filter((c) => c.path === "/api/v1/storage/check").length,
      ).toBeGreaterThanOrEqual(2),
    );
    const incomplete = screen
      .getByText("Incomplete folder")
      .closest(".az-set-row")!;
    expect(
      within(incomplete as HTMLElement).getByText(/Below the minimum/),
    ).toBeTruthy();
  });

  // Fails if a changed folder, threshold, reserve, cleanup choice or ownership does not reach
  // the server in the shape it reads.
  it("saves the folders, threshold, reserve, cleanup and ownership", async () => {
    const api = setup({
      "PUT /api/v1/storage/settings": () => storageSettings,
    });
    const inc = await screen.findByLabelText("Incomplete folder");
    await userEvent.clear(inc);
    await userEvent.type(inc, "/mnt/fast/incomplete");
    const th = screen.getByLabelText("Pause threshold");
    await userEvent.clear(th);
    await userEvent.type(th, "20 GB");
    const re = screen.getByLabelText("Extraction reserve");
    await userEvent.clear(re);
    await userEvent.type(re, "1.5 ×");
    await userEvent.click(
      screen.getByRole("checkbox", { name: /Remove what the scan finds/ }),
    );
    const mode = screen.getByLabelText("File mode");
    await userEvent.clear(mode);
    await userEvent.type(mode, "0640");
    await saveStorage();
    await waitFor(() => {
      const b = sent(api, "PUT", "/api/v1/storage/settings");
      expect(b).toMatchObject({
        incomplete_dir: "/mnt/fast/incomplete",
        complete_dir: "/downloads/complete",
        min_free_bytes: 20 * GIB,
        min_free_percent: 0,
        reserve_factor: 1.5,
        orphan_scan: true,
        orphan_cleanup: true,
        file_owner: "1000:1000",
        file_mode: "0640",
      });
    });
    expect(await screen.findByText("Storage settings saved")).toBeTruthy();
  });

  // Fails if the time before output counts as not imported is not sent as minutes, a bad value
  // reaches the server, or the total of un-imported output is missing from the pane.
  it("sets the minutes before output counts as not imported and shows the total", async () => {
    const api = setup({
      "GET /api/v1/storage": {
        ...storage,
        unimported: { jobs: 2, bytes: 10 * GIB },
      },
      "PUT /api/v1/storage/settings": () => storageSettings,
    });
    const field = await screen.findByLabelText(
      "Minutes before output counts as not imported",
    );
    expect((field as HTMLInputElement).value).toBe("120");
    expect((await screen.findByTestId("unimported-total")).textContent).toBe(
      "2 downloads (10.0 GiB) not imported. Show in History",
    );
    expect(
      screen
        .getByRole("link", { name: "Show in History" })
        .getAttribute("href"),
    ).toBe("#/history?not_imported=1");
    await userEvent.clear(field);
    await userEvent.type(field, "x");
    await saveStorage();
    expect(await screen.findByText(/whole number of minutes/)).toBeTruthy();
    expect(sent(api, "PUT", "/api/v1/storage/settings")).toBeUndefined();
    await userEvent.clear(field);
    await userEvent.type(field, "0");
    await saveStorage();
    await waitFor(() =>
      expect(sent(api, "PUT", "/api/v1/storage/settings")).toMatchObject({
        unimported_after_minutes: 0,
      }),
    );
  });

  // The scheduler's low-disk override is the same setting and may hold a size the field shows rounded.
  it("leaves the threshold out of the request while it is not edited", async () => {
    const api = setup({
      "PUT /api/v1/storage/settings": () => storageSettings,
    });
    await screen.findByLabelText("Pause threshold");
    await saveStorage();
    await waitFor(() => {
      const b = sent(api, "PUT", "/api/v1/storage/settings");
      expect(b).toBeTruthy();
      expect("min_free_bytes" in b).toBe(false);
      expect("min_free_percent" in b).toBe(false);
    });
  });

  it("refuses a threshold and a reserve it cannot read, without asking the server", async () => {
    const api = setup();
    const th = await screen.findByLabelText("Pause threshold");
    await userEvent.clear(th);
    await userEvent.type(th, "lots");
    const re = screen.getByLabelText("Extraction reserve");
    await userEvent.clear(re);
    await userEvent.type(re, "0.5");
    await saveStorage();
    expect(await screen.findByText(/Enter a share such as 8%/)).toBeTruthy();
    expect(screen.getByText(/Enter a factor from 1 to 10/)).toBeTruthy();
    expect(sent(api, "PUT", "/api/v1/storage/settings")).toBeUndefined();
  });

  // The server decides whether a folder exists and can be written; its words go next to the field.
  it("shows the server's complaint about a folder next to the field", async () => {
    setup({
      "PUT /api/v1/storage/settings": () =>
        new Response(
          JSON.stringify({
            error: "/mnt/nope does not exist",
            field: "complete_dir",
          }),
          { status: 400 },
        ),
    });
    const complete = await screen.findByLabelText("Complete folder");
    await userEvent.clear(complete);
    await userEvent.type(complete, "/mnt/nope");
    await saveStorage();
    const row = complete.closest(".az-set-row") as HTMLElement;
    expect(
      await within(row).findByText("/mnt/nope does not exist"),
    ).toBeTruthy();
  });

  // An owner cannot be applied without the privilege; the pane says so instead of pretending.
  it("says an owner is not applied when the process cannot change owners", async () => {
    setup({
      "GET /api/v1/storage/settings": {
        ...storageSettings,
        ownership: {
          can_change_owner: false,
          runs_as: "1000:1000",
          note: "Gonzo runs as 1000:1000 without the privilege to change owners (root or CAP_CHOWN), so the owner is not applied; the mode is",
        },
      },
    });
    expect(
      await screen.findByText(/without the privilege to change owners/),
    ).toBeTruthy();
  });

  it("names the folder running jobs keep after the incomplete folder changed", async () => {
    setup({
      "GET /api/v1/storage/settings": {
        ...storageSettings,
        previous_incomplete: ["/old/incomplete"],
      },
    });
    expect(
      await screen.findByText(/Running jobs keep \/old\/incomplete/),
    ).toBeTruthy();
  });

  it("shows a folder that is not writable as a failure", async () => {
    setup({
      "POST /api/v1/storage/check": ({ init }: { init?: RequestInit }) => {
        const path = String(JSON.parse(String(init?.body)).path);
        return {
          path,
          exists: true,
          is_dir: true,
          writable: path !== "/downloads/complete",
          same_filesystem_as_incomplete: true,
          same_filesystem_as_complete: true,
        };
      },
    });
    const row = (await screen.findByText("Complete folder")).closest(
      ".az-set-row",
    ) as HTMLElement;
    const badge = await within(row).findByText("Not writable");
    expect(badge.className).toContain("az-badge--bad");
  });

  it("reports a failed check with the server's words", async () => {
    setup({
      "POST /api/v1/storage/check": () =>
        new Response(JSON.stringify({ error: "invalid path", field: "path" }), {
          status: 400,
        }),
    });
    const row = (await screen.findByText("Complete folder")).closest(
      ".az-set-row",
    ) as HTMLElement;
    expect((await within(row).findByText("Missing")).className).toContain(
      "az-badge--bad",
    );
  });
});

describe("Health check", () => {
  it("shows the stored values and saves changes as fractions", async () => {
    const api = setup({ "PUT /api/v1/settings/postprocess": {} });
    const toggle = await screen.findByRole("switch", { name: "Health check" });
    expect((toggle as HTMLInputElement).checked).toBe(true);
    expect(
      screen.getByText(/Samples 2% of articles, at least 50/),
    ).toBeTruthy();
    expect((screen.getByLabelText("Threshold") as HTMLInputElement).value).toBe(
      "90%",
    );
    const rate = screen.getByLabelText("Sample size");
    await userEvent.clear(rate);
    await userEvent.type(rate, "5%");
    await userEvent.selectOptions(
      screen.getByLabelText("Incomplete action"),
      "pause",
    );
    await userEvent.click(toggle);
    await userEvent.click(
      screen.getByRole("button", { name: "Save health check" }),
    );
    await waitFor(() => {
      const b = sent(api, "PUT", "/api/v1/settings/postprocess");
      expect(b.health_check_on_intake).toBe(false);
      expect(b.sample_rate).toBeCloseTo(0.05);
      expect(b.fail_early_threshold).toBeCloseTo(0.9);
      expect(b.incomplete_action).toBe("pause");
    });
  });

  it("rejects a share outside 0.1% to 100%", async () => {
    setup();
    const rate = await screen.findByLabelText("Sample size");
    await userEvent.clear(rate);
    await userEvent.type(rate, "150%");
    await userEvent.click(
      screen.getByRole("button", { name: "Save health check" }),
    );
    expect(
      await screen.findByText("Enter a share from 0.1% to 100%."),
    ).toBeTruthy();
  });

  it("has the direct unpack default on the Post-processing pane", async () => {
    setup({}, "pp");
    const sw = await screen.findByRole("switch", {
      name: "Direct unpack by default",
    });
    expect((sw as HTMLInputElement).checked).toBe(true);
  });

  // GONZBD-175, GONZBD-177
  it("saves the rename and sample switches and the extension list", async () => {
    const api = setup({}, "pp");
    const rename = await screen.findByRole("switch", {
      name: "Rename obfuscated files",
    });
    expect((rename as HTMLInputElement).checked).toBe(true);
    expect(
      (
        screen.getByRole("switch", {
          name: "Remove sample files",
        }) as HTMLInputElement
      ).checked,
    ).toBe(false);
    await userEvent.type(
      screen.getByLabelText("Extensions to leave alone"),
      ".iso .avi",
    );
    await userEvent.click(
      screen.getByRole("switch", { name: "Remove sample files" }),
    );
    await userEvent.click(
      screen.getByRole("button", { name: "Save unpacking" }),
    );
    await waitFor(() => {
      const b = sent(api, "PUT", "/api/v1/settings/postprocess");
      expect(b.deobfuscate).toBe(true);
      expect(b.deobfuscate_skip_ext).toBe(".iso .avi");
      expect(b.remove_samples).toBe(true);
    });
  });

  // GONZBD-188: the switch saves, and with the folders on two filesystems it
  // is off and says why.
  it("saves the hard link switch", async () => {
    const api = setup({ "PUT /api/v1/settings/postprocess": {} }, "pp");
    const sw = await screen.findByRole("switch", {
      name: "Hard-link finished files while downloading",
    });
    expect((sw as HTMLInputElement).disabled).toBe(false);
    await userEvent.click(sw);
    await userEvent.click(
      screen.getByRole("button", { name: "Save unpacking" }),
    );
    await waitFor(() => {
      expect(sent(api, "PUT", "/api/v1/settings/postprocess").hardlink).toBe(
        true,
      );
    });
  });

  it("explains why hard links are not possible on two filesystems", async () => {
    const reason =
      "the complete folder (/c) is on a different filesystem than the incomplete folder (/i); hard links cannot cross filesystems";
    setup(
      {
        "GET /api/v1/settings/postprocess": {
          ...postprocess,
          hardlink_possible: false,
          hardlink_reason: reason,
        },
      },
      "pp",
    );
    const sw = await screen.findByRole("switch", {
      name: "Hard-link finished files while downloading",
    });
    expect((sw as HTMLInputElement).disabled).toBe(true);
    expect(
      await screen.findByText(new RegExp("Not possible now: the complete")),
    ).toBeTruthy();
  });

  // One home for the health check: Storage owns it, Post-processing only points there.
  it("keeps the health check card on the Storage pane only", async () => {
    setup({}, "pp");
    await screen.findByRole("switch", { name: "Direct unpack by default" });
    expect(screen.queryByText("Health check before download")).toBeNull();
    expect(
      screen.getByRole("link", { name: "Storage and categories" }),
    ).toHaveProperty("hash", "#/settings/storage");
    cleanup();
    setup({}, "storage");
    expect(
      await screen.findByText("Health check before download"),
    ).toBeTruthy();
  });

  // Saving unpacking must not rewrite the health figures the pane never showed.
  it("saves the unpacking default without touching the health figures", async () => {
    const api = setup({}, "pp");
    await userEvent.click(
      await screen.findByRole("switch", { name: "Direct unpack by default" }),
    );
    await userEvent.click(
      screen.getByRole("button", { name: "Save unpacking" }),
    );
    await waitFor(() => {
      const b = sent(api, "PUT", "/api/v1/settings/postprocess");
      expect(b.direct_unpack).toBe(false);
      expect(b.sample_rate).toBe(0.02);
    });
  });
});
