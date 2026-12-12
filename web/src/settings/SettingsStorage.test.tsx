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
import { baseRoutes, categories } from "./testFixtures.ts";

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
    expect(software.getByText("50 MB/s")).toBeTruthy();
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
      (screen.getByLabelText("Speed cap for this category") as HTMLInputElement)
        .value,
    ).toBe("50 MB/s");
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

  // A speed cap, match names and the switches must all reach the server in the shape it reads.
  it("saves speed cap, match names and the switches", async () => {
    const api = setup({ "PUT /api/v1/categories/software": {} });
    await userEvent.click(
      await screen.findByRole("button", { name: "Edit category software" }),
    );
    const cap = screen.getByLabelText("Speed cap for this category");
    await userEvent.clear(cap);
    await userEvent.type(cap, "80 MB/s");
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
        match_patterns: ["iso", "dvd", "x86_64"],
        start_before_lower: false,
      }),
    );
    expect(await screen.findByText("Category software saved")).toBeTruthy();
  });

  it("leaves direct unpack following the default until it is touched", async () => {
    const api = setup({ "PUT /api/v1/categories/audio": {} });
    await userEvent.click(
      await screen.findByRole("button", { name: "Edit category audio" }),
    );
    expect(
      screen.getByText(/Follows the default on the Post-processing pane/),
    ).toBeTruthy();
    await userEvent.click(
      screen.getByRole("button", { name: "Save category" }),
    );
    await waitFor(() =>
      expect(
        sent(api, "PUT", "/api/v1/categories/audio").direct_unpack,
      ).toBeNull(),
    );
  });

  it("refuses a speed cap it cannot read and a duplicate name", async () => {
    setup();
    await userEvent.click(
      await screen.findByRole("button", { name: "Edit category software" }),
    );
    const cap = screen.getByLabelText("Speed cap for this category");
    await userEvent.clear(cap);
    await userEvent.type(cap, "plenty");
    await userEvent.click(
      screen.getByRole("button", { name: "Save category" }),
    );
    expect(
      await screen.findByText(/Enter a speed such as "50 MB\/s"/),
    ).toBeTruthy();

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
  // Each folder gets a verdict from the server's check, not from a guess in the browser.
  it("checks each folder and shows its verdict, space and disk", async () => {
    const api = setup();
    const label = await screen.findByText("Complete folder");
    const complete = label.closest(".az-set-row") as HTMLElement;
    expect(await within(complete).findByText("Writable")).toBeTruthy();
    expect(within(complete).getByText(/different disk|same disk/)).toBeTruthy();
    expect(
      (within(complete).getByLabelText("Complete folder") as HTMLInputElement)
        .value,
    ).toBe("/downloads/complete");
    expect(
      api.calls.filter((c) => c.path === "/api/v1/storage/check").length,
    ).toBeGreaterThanOrEqual(4);
    const incomplete = screen
      .getByText("Incomplete folder")
      .closest(".az-set-row")!;
    expect(
      within(incomplete as HTMLElement).getByText(/Below the minimum/),
    ).toBeTruthy();
    expect(screen.getByLabelText("Pause threshold")).toBeTruthy();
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
});
