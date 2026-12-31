import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";
import {
  cleanup,
  fireEvent,
  render,
  screen,
  waitFor,
  within,
} from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { setCsrfToken } from "../api/client.ts";
import { mockApi } from "../test/helpers.ts";
import { AddDownload } from "./AddDownload.tsx";
import type { CheckItem, HealthItem } from "./actions.ts";

const nzb = (name: string, body = "<nzb/>") =>
  new File([body], name, { type: "application/x-nzb" });

const categories = [
  { name: "*", dir: "", priority: 0, post_process: 3 },
  { name: "tv", dir: "tv", priority: 0, post_process: 3 },
  { name: "movies", dir: "movies", priority: 1, post_process: 2 },
];

const item = (name: string, extra: Partial<CheckItem> = {}): CheckItem => ({
  index: 0,
  name,
  bytes: 412 * 1024,
  hash: name,
  category_guess: "",
  matches: [],
  ...extra,
});

const finished = new Date();
finished.setHours(13, 57, 0, 0);
const hashMatch = {
  by: "hash" as const,
  job: {
    id: "nzo_9",
    name: "Spring.Blender.Studio.4K",
    category: "movies",
    state: "completed",
    bytes: 1,
    where: "history" as const,
    finished_at: finished.toISOString(),
  },
};

type Form = FormData;

/**
 * Mounts the dialog with a check that answers per file name from `checks`
 * (in the order the server numbers them) and a submit that answers `submit`.
 */
function setup(
  checks: Record<string, CheckItem>,
  submit: (form: Form) => Response = () =>
    new Response(JSON.stringify({ ids: ["a"], jobs: [], items: [] }), {
      status: 201,
    }),
  duplicateActions: Record<string, string> = {},
  extra: Record<string, unknown> = {},
) {
  const onAdded = vi.fn();
  const onClose = vi.fn();
  const api = mockApi({
    "GET /api/v1/categories": { categories },
    "POST /api/v1/jobs/check-duplicates": ({
      init,
    }: {
      init: RequestInit | undefined;
    }) => {
      const f = init?.body as Form;
      const names = [
        ...f.getAll("nzb").map((x) => (x as File).name),
        ...f.getAll("url").map(String),
      ];
      return {
        items: names.map((n, i) => ({
          // The server names a URL after its path, never with the query.
          ...(checks[n] ?? item(n.startsWith("http") ? "Show" : n)),
          index: i,
        })),
        duplicate_actions: duplicateActions,
      };
    },
    "POST /api/v1/jobs": ({ init }: { init: RequestInit | undefined }) =>
      submit(init?.body as Form),
    ...extra,
  });
  vi.stubGlobal("fetch", api.fetch);
  render(<AddDownload open onClose={onClose} onAdded={onAdded} />);
  return { ...api, onAdded, onClose };
}

const submits = (calls: { method: string; path: string; body: unknown }[]) =>
  calls
    .filter((c) => c.method === "POST" && c.path === "/api/v1/jobs")
    .map((c) => c.body as Form);

async function drop(files: File[]) {
  fireEvent.drop(window, { dataTransfer: { files, types: ["Files"] } });
  await screen.findByRole("list", { name: "Files to add" });
}

beforeEach(() => setCsrfToken("tok"));
afterEach(() => {
  cleanup();
  vi.unstubAllGlobals();
});

// Pasting a value is one step where typing it is one per character: the long
// strings of these tests stay inside the test timeout on a loaded machine.
async function pasteInto(label: string, text: string) {
  await userEvent.click(screen.getByLabelText(label));
  await userEvent.paste(text);
}

describe("Add download dialog", () => {
  it("shows the artboard: one drop and paste zone, the other ways, options, and the three actions", async () => {
    setup({});
    expect(screen.getByRole("dialog", { name: "Add download" })).toBeTruthy();
    expect(screen.getByText("Drop files or paste anything")).toBeTruthy();
    // No tabs and no "Paste NZB": the zone takes files, links, magnets and NZB text.
    expect(screen.queryByRole("tab")).toBeNull();
    for (const t of ["Remote", "Link list"])
      expect(screen.getByRole("button", { name: t })).toBeTruthy();
    expect((screen.getByLabelText("Priority") as HTMLSelectElement).value).toBe(
      "0",
    );
    await screen.findByRole("option", { name: "movies" });
    expect(screen.getByLabelText("Archive password")).toBeTruthy();
    expect(screen.getByRole("button", { name: "Cancel" })).toBeTruthy();
    expect(
      (screen.getByRole("button", { name: "Add paused" }) as HTMLButtonElement)
        .disabled,
    ).toBe(true);
    expect(
      (
        screen.getByRole("button", {
          name: "Add 0 downloads",
        }) as HTMLButtonElement
      ).disabled,
    ).toBe(true);
  });

  // Checks go to the server as files arrive; a guess, a hash match and a bad file each show on their own row.
  it("checks dropped files and shows guesses, a duplicate warning and a rejected file", async () => {
    const { calls } = setup({
      "Agent.327.nzb": item("Agent.327", { category_guess: "movies" }),
      "Spring.Blender.Studio.4K.nzb": item("Spring.Blender.Studio.4K", {
        matches: [hashMatch],
      }),
      "broken.nzb": item("", {
        bytes: 0,
        error: "unsupported NZB: broken.nzb",
      }),
    });
    await drop([
      nzb("Agent.327.nzb"),
      nzb("Spring.Blender.Studio.4K.nzb"),
      nzb("broken.nzb"),
    ]);
    await screen.findByText(/category guess: movies/);
    expect(
      calls.filter((c) => c.path.endsWith("check-duplicates")),
    ).toHaveLength(1);
    expect(screen.getByText(/Already downloaded 13:57/)).toBeTruthy();
    const alert = screen
      .getByText("1 duplicate")
      .closest(".az-alert") as HTMLElement;
    expect(alert.textContent).toContain(
      "Spring.Blender.Studio.4K matches a job completed today at 13:57 by NZB hash.",
    );
    expect(alert.textContent).toContain("skipped unless you add anyway");
    expect(screen.getByText("unsupported NZB: broken.nzb")).toBeTruthy();
    expect(screen.getByText("Not an NZB")).toBeTruthy();
    // Only the first file is added: the duplicate waits for "Add anyway", the broken one never goes.
    expect(screen.getByRole("button", { name: "Add 1 download" })).toBeTruthy();
    expect(screen.getByText(/2 files ready/)).toBeTruthy();
  });

  // TestPreviewSmartDuplicate's screen: GONZBD-212.
  it("shows a smart duplicate match with the original, a link to it and the action that will apply", async () => {
    const original = {
      reason: "smart" as const,
      detail: "Some Show S02E05",
      job: {
        id: "nzo_77",
        name: "Some.Show.S02E05.720p.HDTV",
        category: "tv",
        state: "downloading",
        bytes: 1,
        where: "queue" as const,
      },
    };
    const { calls } = setup(
      {
        "Some.Show.S02E05.1080p.WEB-DL.nzb": item(
          "Some.Show.S02E05.1080p.WEB-DL",
          { category_guess: "tv", smart: original },
        ),
        "Dune.2021.2160p.nzb": item("Dune.2021.2160p", {
          category_guess: "movies",
          smart: {
            ...original,
            detail: "Dune (2021)",
            job: {
              ...original.job,
              id: "nzo_5",
              name: "Dune.2021.1080p",
              where: "history",
            },
          },
        }),
      },
      undefined,
      { "": "refuse", tv: "pause", movies: "refuse" },
    );
    await drop([
      nzb("Some.Show.S02E05.1080p.WEB-DL.nzb"),
      nzb("Dune.2021.2160p.nzb"),
    ]);
    const tv = await screen.findByText(/Same release \(Some Show S02E05\) as/);
    // The original is named and linked, and the category's action is said.
    const link = within(tv).getByRole("link", {
      name: "Some.Show.S02E05.720p.HDTV",
    });
    expect(link.getAttribute("href")).toBe("#/job/nzo_77");
    expect(tv.textContent).toContain("(in the queue)");
    expect(tv.textContent).toContain("added paused until you decide");
    // The movie category refuses only exact copies, so the similar release goes in as usual.
    const movie = screen.getByText(/Same release \(Dune \(2021\)\) as/);
    expect(movie.textContent).toContain("(in the history)");
    expect(movie.textContent).toContain(
      "added as usual, because only exact copies are refused",
    );
    // A similar release is not an exact duplicate: it never waits for "Add anyway".
    expect(
      screen.queryByText(/duplicate/i, { selector: ".az-alert *" }),
    ).toBeNull();
    expect(
      screen.getByRole("button", { name: "Add 2 downloads" }),
    ).toBeTruthy();
    expect(
      calls.filter((c) => c.path.endsWith("check-duplicates")),
    ).toHaveLength(1);
    // Choosing another category changes the action that is said.
    await userEvent.selectOptions(
      screen.getByLabelText("Category for Dune.2021.2160p.nzb"),
      "tv",
    );
    expect(
      screen.getByText(/Same release \(Dune \(2021\)\) as/).textContent,
    ).toContain("added paused until you decide");
  });

  // GONZBD-186: an archive of several NZBs shows one row per NZB it holds.
  it("lists one row per NZB of an archive", async () => {
    setup({
      "Season.zip": item("Season", {
        bytes: 300,
        entries: [
          item("Show.S01E01", { bytes: 100 }),
          item("Show.S01E02", { bytes: 100, matches: [hashMatch] }),
          { ...item("Broken"), error: "unsupported NZB: Broken.nzb" },
        ],
      }),
    });
    await drop([nzb("Season.zip")]);
    const rows = await screen.findByRole("list", {
      name: "NZBs in Season.zip",
    });
    expect(rows.querySelectorAll("li")).toHaveLength(3);
    expect(rows.textContent).toContain("Show.S01E01");
    expect(rows.textContent).toContain(
      "duplicate of a job in the queue or history",
    );
    expect(rows.textContent).toContain("unsupported NZB: Broken.nzb");
    expect(screen.getByText(/3 NZBs, one job each/)).toBeTruthy();
  });

  // One request carries every file, each with its own category and priority; the duplicate is skipped.
  it("submits one request with per-file category and priority and skips the duplicate", async () => {
    const { calls, onAdded, onClose } = setup({
      "Agent.327.nzb": item("Agent.327", { category_guess: "movies" }),
      "Show.S01E01.nzb": item("Show.S01E01", { category_guess: "tv" }),
      "Spring.nzb": item("Spring", { matches: [hashMatch] }),
    });
    await drop([
      nzb("Agent.327.nzb"),
      nzb("Spring.nzb"),
      nzb("Show.S01E01.nzb"),
    ]);
    await screen.findByText(/category guess: tv/);
    // Own priority for the show; the movie keeps the guess.
    await userEvent.selectOptions(
      screen.getByLabelText("Priority for Show.S01E01.nzb"),
      "Force",
    );
    await userEvent.click(
      screen.getByRole("button", { name: "Add 2 downloads" }),
    );
    await waitFor(() => expect(onAdded).toHaveBeenCalledWith(2, false));
    expect(onClose).toHaveBeenCalled();
    const [form] = submits(calls);
    expect(form!.getAll("nzb").map((f) => (f as File).name)).toEqual([
      "Agent.327.nzb",
      "Show.S01E01.nzb",
    ]);
    expect(JSON.parse(String(form!.get("items")))).toEqual([
      { category: "movies" },
      { category: "tv", priority: 2 },
    ]);
    expect(form!.get("start_paused")).toBe("false");
    expect(form!.get("post_process")).toBeNull();
  });

  // "Add anyway" is the only way a duplicate is sent, and it says so per item.
  it("adds a duplicate with force_duplicate after Add anyway", async () => {
    const { calls } = setup({
      "Spring.nzb": item("Spring", { matches: [hashMatch] }),
    });
    await drop([nzb("Spring.nzb")]);
    await screen.findByText("1 duplicate");
    expect(
      (
        screen.getByRole("button", {
          name: "Add 0 downloads",
        }) as HTMLButtonElement
      ).disabled,
    ).toBe(true);
    await userEvent.click(screen.getByRole("button", { name: "Add anyway" }));
    expect(screen.getByText("1 duplicate will be added")).toBeTruthy();
    await userEvent.click(
      screen.getByRole("button", { name: "Add 1 download" }),
    );
    await waitFor(() => expect(submits(calls)).toHaveLength(1));
    expect(JSON.parse(String(submits(calls)[0]!.get("items")))).toEqual([
      { category: "", force_duplicate: true },
    ]);
  });

  // GONZBD-186: a refused NZB of an archive is not counted as added.
  it("counts the NZBs of an archive that were added, not the refused ones", async () => {
    const { onAdded } = setup(
      {},
      () =>
        new Response(
          JSON.stringify({
            ids: ["a", "b"],
            jobs: [],
            items: [
              { id: "a", name: "One" },
              { id: "", name: "Two", refused: true, reason: "duplicate" },
              { id: "b", name: "Three" },
            ],
          }),
          { status: 201 },
        ),
    );
    await drop([nzb("Pack.zip")]);
    await screen.findByText(/no category guess/);
    await userEvent.click(
      screen.getByRole("button", { name: /^Add 1 download/ }),
    );
    await waitFor(() => expect(onAdded).toHaveBeenCalledWith(2, false, 1));
  });

  it("applies the dialog's category, priority, post-processing, password, paused and name", async () => {
    const { calls, onAdded } = setup({});
    await drop([nzb("one.nzb")]);
    await screen.findByText(/no category guess/);
    await userEvent.selectOptions(screen.getByLabelText("Category"), "tv");
    await userEvent.selectOptions(
      screen.getByLabelText("Post-processing"),
      "Repair only",
    );
    await userEvent.selectOptions(screen.getByLabelText("Priority"), "High");
    await userEvent.type(screen.getByLabelText("Archive password"), "hunter2");
    await userEvent.click(screen.getByRole("button", { name: /Advanced/ }));
    await userEvent.type(screen.getByLabelText("Rename job"), "Pretty Name");
    await userEvent.click(screen.getByRole("button", { name: "Add paused" }));
    await waitFor(() => expect(onAdded).toHaveBeenCalledWith(1, true));
    const [form] = submits(calls);
    expect(form!.get("post_process")).toBe("1");
    expect(form!.get("password")).toBe("hunter2");
    expect(form!.get("start_paused")).toBe("true");
    expect(JSON.parse(String(form!.get("items")))).toEqual([
      { category: "tv", priority: 1, name: "Pretty Name" },
    ]);
  });

  // GONZBD-313: the instance default is the box's starting state, and the request always says which.
  // Fails if the box ignores the default, or unticking it still sends true (the server would then
  // apply the default).
  it("starts the paused box from the instance default and sends the choice", async () => {
    const { calls, onAdded } = setup(
      {},
      undefined,
      {},
      { "GET /api/v1/settings/general": { start_paused_default: true } },
    );
    await drop([nzb("one.nzb")]);
    await screen.findByText(/no category guess/);
    await userEvent.click(screen.getByRole("button", { name: /Advanced/ }));
    const box = screen.getByRole("switch", {
      name: /Start paused/,
    }) as HTMLInputElement;
    await waitFor(() => expect(box.checked).toBe(true));
    await userEvent.click(box);
    await userEvent.click(
      screen.getByRole("button", { name: /^Add 1 download/ }),
    );
    await waitFor(() => expect(onAdded).toHaveBeenCalledWith(1, false));
    expect(submits(calls)[0]!.get("start_paused")).toBe("false");
  });

  it("adds URLs and a pasted NZB document to the same list", async () => {
    const { calls } = setup({});
    await pasteInto("URLs and magnet links", "nope.example/x.nzb");
    await userEvent.click(screen.getByRole("button", { name: "Add URLs" }));
    expect(screen.getByText(/Not a URL or a magnet link/)).toBeTruthy();
    await userEvent.clear(screen.getByLabelText("URLs and magnet links"));
    await pasteInto(
      "URLs and magnet links",
      "https://idx.example/getnzb/Show.nzb?apikey=SECRET",
    );
    await userEvent.click(screen.getByRole("button", { name: "Add URLs" }));
    await screen.findByText(/fetched when added/);
    // The key in the query string is not shown.
    expect(document.body.textContent).not.toContain("SECRET");
    // An NZB document pasted into the same box is a file of the list.
    await userEvent.clear(screen.getByLabelText("URLs and magnet links"));
    await pasteInto("URLs and magnet links", "<nzb></nzb>");
    await userEvent.click(screen.getByRole("button", { name: "Add URLs" }));
    await waitFor(() =>
      expect(
        screen.getByRole("button", { name: "Add 2 downloads" }),
      ).toBeTruthy(),
    );
    await userEvent.click(
      screen.getByRole("button", { name: "Add 2 downloads" }),
    );
    await waitFor(() => expect(submits(calls)).toHaveLength(1));
    const form = submits(calls)[0]!;
    expect(form.getAll("nzb").map((f) => (f as File).name)).toEqual([
      "pasted.nzb",
    ]);
    expect(form.getAll("url")).toEqual([
      "https://idx.example/getnzb/Show.nzb?apikey=SECRET",
    ]);
  });

  // The server can still refuse (a race, or a duplicate by name and size); its words show and nothing closes.
  it("shows the server's refusal and keeps the dialog open", async () => {
    const { onAdded, onClose } = setup(
      {},
      () =>
        new Response(
          JSON.stringify({
            error: "duplicate NZB",
            detail: "duplicate of job nzo_1 (X)",
            reason: "duplicate",
          }),
          { status: 409 },
        ),
    );
    await drop([nzb("x.nzb")]);
    await screen.findByText(/no category guess/);
    await userEvent.click(
      screen.getByRole("button", { name: "Add 1 download" }),
    );
    const alert = await screen.findByText("Could not add the downloads");
    expect(alert.closest(".az-alert")!.textContent).toContain(
      "duplicate NZB: duplicate of job nzo_1 (X)",
    );
    expect(onAdded).not.toHaveBeenCalled();
    expect(onClose).not.toHaveBeenCalled();
    // A removed file leaves the list.
    await userEvent.click(
      screen.getByRole("button", { name: "Remove file x.nzb" }),
    );
    expect(screen.queryByRole("list", { name: "Files to add" })).toBeNull();
  });

  it("marks a repeat inside the list and a failed check without blocking the add", async () => {
    const { calls } = setup({
      "a.nzb": item("a", { hash: "h" }),
      "b.nzb": item("b", { hash: "h", duplicate_of: 0 }),
    });
    await drop([nzb("a.nzb"), nzb("b.nzb")]);
    await screen.findByText(/Repeated in this list/);
    const dup = screen
      .getByText("1 duplicate")
      .closest(".az-alert") as HTMLElement;
    expect(within(dup).getByText(/b.nzb is in this list twice/)).toBeTruthy();
    expect(screen.getByRole("button", { name: "Add 1 download" })).toBeTruthy();
    expect(calls.filter((c) => c.path === "/api/v1/jobs")).toHaveLength(0);
  });
});

// GONZBD-158: the sampled availability of each NZB is shown before it is added.
describe("Add download health and output folder", () => {
  const health = (over: Partial<HealthItem> = {}): HealthItem => ({
    index: 0,
    checked: true,
    health: 99.8,
    verdict: "healthy",
    sampled: 12,
    par2_blocks: 100,
    ...over,
  });

  function setupHealth(
    answers: HealthItem[] | "fail",
    submit: (form: Form) => Response = () =>
      new Response(JSON.stringify({ ids: ["a"], jobs: [], items: [] }), {
        status: 201,
      }),
  ) {
    const onClose = vi.fn();
    const onAdded = vi.fn();
    const api = mockApi({
      "GET /api/v1/categories": { categories },
      "GET /api/v1/storage": {
        dirs: [{ role: "complete", path: "/downloads/complete" }],
      },
      "POST /api/v1/jobs/check-duplicates": ({
        init,
      }: {
        init: RequestInit | undefined;
      }) => {
        const form = init!.body as Form;
        const names = form.getAll("nzb").map((x) => (x as File).name);
        return {
          items: names.map((n, i) => ({ ...item(n), index: i })),
        };
      },
      "POST /api/v1/jobs/check-health": () =>
        answers === "fail"
          ? new Response(JSON.stringify({ error: "no" }), { status: 501 })
          : { items: answers },
      "POST /api/v1/jobs": ({ init }: { init: RequestInit | undefined }) =>
        submit(init?.body as Form),
    });
    vi.stubGlobal("fetch", api.fetch);
    const view = render(
      <AddDownload open onClose={onClose} onAdded={onAdded} />,
    );
    return { ...api, onAdded, onClose, view };
  }

  it("replaces Valid NZB with the sampled health of each file, toned by the verdict", async () => {
    const { calls } = setupHealth([
      health({ health: 99.8 }),
      health({
        index: 1,
        health: 62.5,
        verdict: "likely_to_fail",
        detail: "More articles look missing than the PAR2 blocks can rebuild.",
      }),
      health({ index: 2, health: 100 }),
    ]);
    await drop([nzb("a.nzb"), nzb("b.nzb"), nzb("c.nzb")]);
    expect(await screen.findByText("Health 99.8%")).toBeTruthy();
    expect(screen.getByText("Health 62.5%").className).toContain("bad");
    expect(screen.getByText("Health 99.8%").className).toContain("good");
    expect(screen.getByText("Health 100%")).toBeTruthy();
    expect(screen.queryByText("Valid NZB")).toBeNull();
    // The reason of a bad verdict is on the row; a healthy file says nothing more.
    expect(
      screen.getByText(/More articles look missing than the PAR2 blocks/),
    ).toBeTruthy();
    // One call for the three files, in file order, and nothing was added.
    const sent = calls.filter((c) => c.path === "/api/v1/jobs/check-health");
    expect(sent).toHaveLength(1);
    expect(
      (sent[0]!.body as Form).getAll("nzb").map((f) => (f as File).name),
    ).toEqual(["a.nzb", "b.nzb", "c.nzb"]);
    expect(calls.filter((c) => c.path === "/api/v1/jobs")).toHaveLength(0);
  });

  // GONZBD-203: the check before adding carries a completion forecast.
  it("shows the forecast of each NZB with its reasons before it is added", async () => {
    // Fails if the forecast badge or a reason is missing from the row, a reason is not
    // worded from its code and figures, or a doubtful NZB can no longer be added.
    const { calls, onAdded } = setupHealth([
      health({
        health: 15,
        verdict: "likely_to_fail",
        forecast: {
          class: "unlikely",
          sampled: 40,
          missing_share: 0.85,
          par2_coverage: 0.08,
          age_days: 3300,
          age_rate: 0.61,
          created_at: "2026-12-12T10:00:00Z",
          reasons: [
            {
              code: "sample_missing",
              severity: "bad",
              params: { missing: 34, sampled: 40 },
            },
            {
              code: "par2_short",
              severity: "bad",
              params: { coverage_pct: 8, missing_pct: 85 },
            },
            {
              code: "age_rate",
              severity: "warn",
              params: { age_days: 3300, rate_pct: 61 },
            },
          ],
        },
      }),
      health({
        index: 1,
        forecast: {
          class: "likely",
          sampled: 12,
          missing_share: 0,
          par2_coverage: 0.1,
          age_days: 2,
          age_rate: null,
          created_at: "2026-12-12T10:00:00Z",
          reasons: [
            {
              code: "sample_complete",
              severity: "info",
              params: { sampled: 12 },
            },
            { code: "par2_none", severity: "warn" },
          ],
        },
      }),
    ]);
    await drop([nzb("a.nzb"), nzb("b.nzb")]);
    expect(await screen.findByText("Unlikely to complete")).toBeTruthy();
    expect(screen.getByText("Unlikely to complete").className).toContain("bad");
    expect(screen.getByText("Likely to complete").className).toContain("good");
    expect(
      screen.getByText("34 of 40 sampled articles missing on all servers"),
    ).toBeTruthy();
    expect(
      screen.getByText("PAR2 covers 8 % but 85 % look missing"),
    ).toBeTruthy();
    expect(
      screen.getByText(
        "Posted 9 years ago; your servers have 61 % success at that age",
      ),
    ).toBeTruthy();
    expect(
      screen.getByText("All 12 sampled articles are on a server"),
    ).toBeTruthy();
    expect(screen.getByText("No PAR2 recovery data")).toBeTruthy();
    // The forecast never holds back the add.
    await userEvent.click(
      screen.getByRole("button", { name: "Add 2 downloads" }),
    );
    await waitFor(() => expect(onAdded).toHaveBeenCalled());
    expect(calls.filter((c) => c.path === "/api/v1/jobs")).toHaveLength(1);
  });

  it("adds without a forecast when none could be made", async () => {
    // Fails if an NZB without a forecast (null) breaks the row or the add.
    setupHealth([health({ forecast: null })]);
    await drop([nzb("a.nzb")]);
    expect(await screen.findByText("Health 99.8%")).toBeTruthy();
    expect(screen.queryByText("Likely to complete")).toBeNull();
    expect(
      (
        screen.getByRole("button", {
          name: "Add 1 download",
        }) as HTMLButtonElement
      ).disabled,
    ).toBe(false);
  });

  // GONZBD-162: a URL is checked like a file; the server fetches it.
  it("checks a URL as it does a file and never blocks the add", async () => {
    const { calls } = setupHealth([health({ health: 98.4 })]);
    await userEvent.type(
      screen.getByLabelText("URLs and magnet links"),
      "https://idx.example/getnzb/Show.nzb?apikey=SECRET",
    );
    await userEvent.click(screen.getByRole("button", { name: "Add URLs" }));
    expect(await screen.findByText("Health 98.4%")).toBeTruthy();
    const sent = calls.filter((c) => c.path === "/api/v1/jobs/check-health");
    expect(sent).toHaveLength(1);
    expect((sent[0]!.body as Form).getAll("url")).toEqual([
      "https://idx.example/getnzb/Show.nzb?apikey=SECRET",
    ]);
    expect(document.body.textContent).not.toContain("SECRET");
    expect(
      (
        screen.getByRole("button", {
          name: "Add 1 download",
        }) as HTMLButtonElement
      ).disabled,
    ).toBe(false);
  });

  it("says why a URL could not be checked and still lets it be added", async () => {
    setupHealth([
      health({
        health: null,
        checked: false,
        verdict: "unknown",
        error: "Could not fetch the NZB: the server answered 404 Not Found",
      }),
    ]);
    await userEvent.type(
      screen.getByLabelText("URLs and magnet links"),
      "https://idx.example/getnzb/Show.nzb",
    );
    await userEvent.click(screen.getByRole("button", { name: "Add URLs" }));
    expect(
      await screen.findByText(
        /Could not fetch the NZB: the server answered 404/,
      ),
    ).toBeTruthy();
    expect(
      (
        screen.getByRole("button", {
          name: "Add 1 download",
        }) as HTMLButtonElement
      ).disabled,
    ).toBe(false);
  });

  it("keeps Valid NZB when no health is known and never blocks the add", async () => {
    setupHealth([health({ health: null, checked: false, verdict: "unknown" })]);
    await drop([nzb("a.nzb")]);
    expect(await screen.findByText("Valid NZB")).toBeTruthy();
    expect(
      (
        screen.getByRole("button", {
          name: "Add 1 download",
        }) as HTMLButtonElement
      ).disabled,
    ).toBe(false);
    cleanup();
    vi.unstubAllGlobals();
    setupHealth("fail");
    await drop([nzb("a.nzb")]);
    expect(await screen.findByText("Valid NZB")).toBeTruthy();
    expect(screen.queryByText(/Health \d/)).toBeNull();
  });

  it("stops the checks that are still running when the dialog goes away", async () => {
    let signal: AbortSignal | undefined;
    const api = mockApi({
      "GET /api/v1/categories": { categories },
      "POST /api/v1/jobs/check-duplicates": { items: [item("a.nzb")] },
    });
    vi.stubGlobal("fetch", (url: string, init?: RequestInit) => {
      if (String(url).endsWith("/jobs/check-health")) {
        signal = init?.signal ?? undefined;
        return new Promise(() => undefined); // never answers
      }
      return api.fetch(url, init);
    });
    const { unmount } = render(
      <AddDownload open onClose={vi.fn()} onAdded={vi.fn()} />,
    );
    await drop([nzb("a.nzb")]);
    await waitFor(() => expect(signal).toBeDefined());
    expect(signal!.aborted).toBe(false);
    unmount();
    expect(signal!.aborted).toBe(true);
  });

  it("sends the custom output folder with the submit and counts three advanced options", async () => {
    const { calls, onAdded } = setupHealth([health()]);
    await drop([nzb("a.nzb")]);
    await screen.findByText("Health 99.8%");
    expect(screen.getByText("3 options")).toBeTruthy();
    await userEvent.click(screen.getByRole("button", { name: /Advanced/ }));
    const folder = screen.getByLabelText("Custom output folder");
    expect(screen.getByText(/Under \/downloads\/complete/)).toBeTruthy();
    await userEvent.type(folder, " films/4k ");
    await userEvent.click(
      screen.getByRole("button", { name: "Add 1 download" }),
    );
    await waitFor(() => expect(onAdded).toHaveBeenCalled());
    const [form] = submits(calls);
    expect(form!.get("output_dir")).toBe("films/4k");
  });

  it("shows the refusal of a bad output folder and keeps the dialog", async () => {
    const { onAdded } = setupHealth(
      [health()],
      () =>
        new Response(
          JSON.stringify({
            error: "invalid output_dir",
            detail: 'destination "../x" is outside the complete directory',
            field: "output_dir",
          }),
          { status: 400 },
        ),
    );
    await drop([nzb("a.nzb")]);
    await screen.findByText("Health 99.8%");
    await userEvent.click(screen.getByRole("button", { name: /Advanced/ }));
    await userEvent.type(screen.getByLabelText("Custom output folder"), "../x");
    await userEvent.click(
      screen.getByRole("button", { name: "Add 1 download" }),
    );
    const alert = await screen.findByText("Could not add the downloads");
    expect(alert.closest(".az-alert")!.textContent).toContain(
      "invalid output_dir: destination",
    );
    expect(onAdded).not.toHaveBeenCalled();
  });
});

describe("Add download: one dialog for every protocol (GONZBD-283)", () => {
  const account = {
    id: "deb_1",
    name: "Main RD",
    service: "realdebrid",
    token: "********",
    created_at: "",
  };

  function mixedSetup(accounts: unknown[] = []) {
    const onAdded = vi.fn();
    const api = mockApi({
      "GET /api/v1/categories": { categories },
      "GET /api/v1/storage": { dirs: [] },
      "GET /api/v1/settings/debrid-accounts": { accounts, services: [] },
      "GET /api/v1/remote-sources": { sources: [] },
      "GET /api/v1/prefs": { show_torrent_files: false },
      "POST /api/v1/jobs/check-health": { items: [] },
      "POST /api/v1/jobs/check-duplicates": ({
        init,
      }: {
        init?: RequestInit;
      }) => {
        const f = init?.body as FormData;
        const names = [
          ...f.getAll("nzb").map((x) => (x as File).name),
          ...f.getAll("url").map(String),
        ];
        return {
          items: names.map((n, i) => ({ ...item(n), index: i })),
          duplicate_actions: {},
        };
      },
      "POST /api/v1/jobs": () =>
        new Response(JSON.stringify({ ids: ["a"], jobs: [], items: [] }), {
          status: 201,
        }),
    });
    vi.stubGlobal("fetch", api.fetch);
    render(<AddDownload open onClose={() => undefined} onAdded={onAdded} />);
    return { ...api, onAdded };
  }

  const row = (text: string) =>
    within(screen.getByRole("list", { name: "Files to add" }))
      .getAllByRole("listitem")
      .find((li) => li.textContent?.includes(text))!;
  const protocolOfRow = (text: string) =>
    row(text).querySelector("[data-kind]")?.getAttribute("data-kind");

  async function addMixed() {
    await drop([
      nzb("Show.S01E01.nzb"),
      new File(["d8:announce"], "Movie.torrent", {
        type: "application/x-bittorrent",
      }),
    ]);
    await pasteInto(
      "URLs and magnet links",
      "magnet:?xt=urn:btih:abc&dn=Linux\nhttps://x.test/disc.iso\nsftp://nas.test/share/a.rar",
    );
    await userEvent.click(screen.getByRole("button", { name: "Add URLs" }));
    await waitFor(() =>
      expect(
        within(screen.getByRole("list", { name: "Files to add" })).getAllByRole(
          "listitem",
        ),
      ).toHaveLength(5),
    );
  }

  it("names the protocol of each row of mixed input: an NZB, a torrent file, a magnet link, a web link and an sftp path", async () => {
    // Fails if a row of mixed input has no protocol badge or the wrong one (a magnet link shown as an NZB, an sftp path as a web file).
    mixedSetup();
    await addMixed();
    expect(protocolOfRow("Show.S01E01.nzb")).toBe("nzb");
    expect(protocolOfRow("Movie.torrent")).toBe("torrent");
    expect(protocolOfRow("magnet:")).toBe("torrent");
    expect(protocolOfRow("x.test/disc.iso")).toBe("http");
    expect(protocolOfRow("nas.test/share/a.rar")).toBe("remote");
  });

  it("shows an option only on the rows its protocol has: the order of a torrent, the checksum of a web file", async () => {
    // Fails if the download-in-order switch shows on an NZB or a web file, or the checksum on a torrent or an NZB.
    mixedSetup();
    await addMixed();
    const order = /Download in order/;
    expect(
      within(row("Movie.torrent")).queryByRole("switch", { name: order }),
    ).not.toBeNull();
    expect(
      within(row("magnet:")).queryByRole("switch", { name: order }),
    ).not.toBeNull();
    for (const r of [
      "Show.S01E01.nzb",
      "x.test/disc.iso",
      "nas.test/share/a.rar",
    ])
      expect(within(row(r)).queryByRole("switch", { name: order })).toBeNull();
    // The web file switch is for a link that is an NZB or a file, not for a magnet link or a remote path.
    const webSwitch = /Download as a web file/;
    expect(
      within(row("x.test/disc.iso")).queryByRole("switch", { name: webSwitch }),
    ).not.toBeNull();
    for (const r of ["magnet:", "nas.test/share/a.rar"])
      expect(
        within(row(r)).queryByRole("switch", { name: webSwitch }),
      ).toBeNull();
    const sum = (r: string) =>
      within(row(r)).queryByPlaceholderText(/Checksum/);
    // A link to a file starts as a web file, which has a checksum.
    expect(sum("x.test/disc.iso")).not.toBeNull();
    expect(sum("Movie.torrent")).toBeNull();
    expect(sum("Show.S01E01.nzb")).toBeNull();
  });

  it("offers the password for an NZB and an archive, and not when only torrents are listed", async () => {
    // Fails if the password field stays when every row is a torrent or a magnet link, or is missing for an NZB.
    const { calls } = mixedSetup();
    expect(screen.queryByLabelText("Archive password")).not.toBeNull();
    await pasteInto("URLs and magnet links", "magnet:?xt=urn:btih:abc");
    await userEvent.click(screen.getByRole("button", { name: "Add URLs" }));
    await screen.findByRole("list", { name: "Files to add" });
    expect(screen.queryByLabelText("Archive password")).toBeNull();
    await drop([nzb("Show.S01E01.nzb")]);
    const pw = await screen.findByLabelText("Archive password");
    await userEvent.type(pw, "secret");
    await userEvent.click(screen.getByRole("button", { name: /^Add \d/ }));
    await waitFor(() =>
      expect(
        calls.some((c) => c.method === "POST" && c.path === "/api/v1/jobs"),
      ).toBe(true),
    );
    const sent = calls.find(
      (c) => c.method === "POST" && c.path === "/api/v1/jobs",
    )!.body as FormData;
    expect(sent.get("password")).toBe("secret");
  });

  it("does not send a password typed earlier once no row takes one", async () => {
    // Fails if a password typed for an NZB goes along with a torrent added after the NZB was removed.
    const { calls } = mixedSetup();
    await drop([nzb("Show.S01E01.nzb")]);
    await userEvent.type(
      await screen.findByLabelText("Archive password"),
      "secret",
    );
    await userEvent.click(
      screen.getByRole("button", { name: /Remove file Show\.S01E01\.nzb/ }),
    );
    await pasteInto("URLs and magnet links", "magnet:?xt=urn:btih:abc");
    await userEvent.click(screen.getByRole("button", { name: "Add URLs" }));
    await waitFor(() =>
      expect(screen.queryByLabelText("Archive password")).toBeNull(),
    );
    await userEvent.click(screen.getByRole("button", { name: /^Add \d/ }));
    await waitFor(() =>
      expect(
        calls.some((c) => c.method === "POST" && c.path === "/api/v1/jobs"),
      ).toBe(true),
    );
    const sent = calls.find(
      (c) => c.method === "POST" && c.path === "/api/v1/jobs",
    )!.body as FormData;
    expect(sent.get("password")).toBeNull();
  });

  it("offers the debrid account only when a row can go to debrid, and says debrid on that row", async () => {
    // Fails if the account choice shows with only an NZB or a remote path listed, or a row sent to debrid still says its own protocol.
    mixedSetup([account]);
    await screen.findByLabelText("Debrid account");
    await drop([nzb("Show.S01E01.nzb")]);
    await waitFor(() =>
      expect(screen.queryByLabelText("Debrid account")).toBeNull(),
    );
    await pasteInto("URLs and magnet links", "magnet:?xt=urn:btih:abc");
    await userEvent.click(screen.getByRole("button", { name: "Add URLs" }));
    await screen.findByLabelText("Debrid account");
    expect(protocolOfRow("magnet:")).toBe("torrent");
    await userEvent.click(
      within(row("magnet:")).getByRole("switch", {
        name: /Send to a debrid service/,
      }),
    );
    expect(protocolOfRow("magnet:")).toBe("debrid");
    expect(
      within(row("Show.S01E01.nzb")).queryByRole("switch", { name: /debrid/i }),
    ).toBeNull();
  });

  it("takes an NZB document pasted into the link box as a file", async () => {
    // Fails if pasted NZB XML is refused as a bad link in the box that takes links.
    mixedSetup();
    await pasteInto(
      "URLs and magnet links",
      '<?xml version="1.0"?><nzb></nzb>',
    );
    await userEvent.click(screen.getByRole("button", { name: "Add URLs" }));
    const list = await screen.findByRole("list", { name: "Files to add" });
    expect(within(list).getByText("pasted.nzb")).toBeTruthy();
    expect(
      row("pasted.nzb").querySelector("[data-kind]")?.getAttribute("data-kind"),
    ).toBe("nzb");
  });
});

describe("Add download: texts and checks of every kind (GONZBD-284)", () => {
  const hash = "0123456789abcdef0123456789abcdef01234567";
  const magnet = `magnet:?xt=urn:btih:${hash}&dn=Linux`;
  const original = {
    id: "nzo_9",
    name: "Linux.ISO",
    category: "",
    state: "completed",
    bytes: 100,
    where: "queue",
  };

  function kindSetup(matchOf: (name: string) => unknown[]) {
    const onAdded = vi.fn();
    const api = mockApi({
      "GET /api/v1/categories": { categories },
      "GET /api/v1/storage": { dirs: [] },
      "POST /api/v1/jobs/check-health": { items: [] },
      "POST /api/v1/jobs/check-duplicates": ({
        init,
      }: {
        init: RequestInit | undefined;
      }) => {
        const f = init?.body as Form;
        const names = [
          ...f.getAll("nzb").map((x) => (x as File).name),
          ...f.getAll("url").map(String),
        ];
        return {
          items: names.map((n, i) => ({
            index: i,
            name: n.startsWith("magnet:") ? "Linux" : n,
            bytes: 0,
            hash: "",
            category_guess: "",
            matches: matchOf(n),
          })),
          duplicate_actions: {},
        };
      },
      "POST /api/v1/jobs": () =>
        new Response(JSON.stringify({ ids: ["a"], jobs: [], items: [] }), {
          status: 201,
        }),
    });
    vi.stubGlobal("fetch", api.fetch);
    render(<AddDownload open onClose={vi.fn()} onAdded={onAdded} />);
    return { ...api, onAdded };
  }

  const pasteLinks = async (text: string) => {
    await pasteInto("URLs and magnet links", text);
    await userEvent.click(screen.getByRole("button", { name: "Add URLs" }));
    await screen.findByRole("list", { name: "Files to add" });
  };

  it("says a torrent is a duplicate by its info hash, not by an NZB hash, and adds it anyway on request", async () => {
    // Fails if a magnet link is not checked, a match of a torrent says "NZB hash", or the badge of a torrent
    // is the one of an NZB.
    const { calls } = kindSetup((n) =>
      n.startsWith("magnet:") ? [{ by: "info_hash", job: original }] : [],
    );
    await pasteLinks(magnet);
    const alert = await screen.findByText(/matches Linux.ISO/);
    expect(alert.textContent).toContain("by info hash");
    expect(alert.textContent).not.toMatch(/NZB/);
    expect(screen.getByText("Already in the queue")).toBeTruthy();
    expect(screen.queryByText("Valid NZB")).toBeNull();
    await userEvent.click(screen.getByRole("button", { name: "Add anyway" }));
    await userEvent.click(
      screen.getByRole("button", { name: "Add 1 download" }),
    );
    await waitFor(() =>
      expect(
        calls.some((c) => c.method === "POST" && c.path === "/api/v1/jobs"),
      ).toBe(true),
    );
    const sent = calls.find(
      (c) => c.method === "POST" && c.path === "/api/v1/jobs",
    )!.body as Form;
    expect(sent.getAll("url")).toEqual([magnet]);
    expect(JSON.parse(String(sent.get("items")))).toEqual([
      { category: "", force_duplicate: true },
    ]);
  });

  it("says a web link is a duplicate by its address", async () => {
    // Fails if a match by address is worded as one by NZB hash or by name.
    kindSetup((n) =>
      n.includes("movie.mkv") ? [{ by: "url", job: original }] : [],
    );
    await pasteLinks("https://x.test/files/movie.mkv");
    const alert = await screen.findByText(/matches Linux.ISO/);
    expect(alert.textContent).toContain("by address");
    expect(alert.textContent).not.toMatch(/NZB/);
  });

  it("shows a torrent that is not a duplicate as ready, never as a valid NZB", async () => {
    // Fails if a torrent row carries the badge "Valid NZB".
    kindSetup(() => []);
    await pasteLinks(magnet);
    const row = within(
      screen.getByRole("list", { name: "Files to add" }),
    ).getAllByRole("listitem")[0]!;
    await waitFor(() => expect(within(row).getByText("Ready")).toBeTruthy());
    expect(within(row).queryByText(/NZB/)).toBeNull();
  });

  it("names the downloads, not NZBs, on the buttons, the hints and the toast", async () => {
    // Fails if the add button, the rename hint or the error title of the dialog speak of NZBs when a torrent is listed.
    kindSetup(() => []);
    await pasteLinks(`${magnet}\nhttps://t.test/a.torrent`);
    expect(
      await screen.findByRole("button", { name: "Add 2 downloads" }),
    ).toBeTruthy();
    await userEvent.click(screen.getByText("Advanced"));
    expect(
      screen.getByText("Renaming applies when one download is added"),
    ).toBeTruthy();
    // Only torrents are listed, so no password field is offered.
    expect(screen.queryByLabelText("Archive password")).toBeNull();
  });
});

describe("Add download: inspected items and their routes (GONZBD-314/315)", () => {
  const account = {
    id: "deb_1",
    name: "Main RD",
    service: "realdebrid",
    token: "********",
    created_at: "",
  };
  const magnet = "magnet:?xt=urn:btih:abc&dn=Fedora";

  function inspectSetup(inspect: unknown) {
    const onAdded = vi.fn();
    const api = mockApi({
      "GET /api/v1/categories": { categories },
      "GET /api/v1/storage": { dirs: [] },
      "GET /api/v1/settings/debrid-accounts": {
        accounts: [account],
        services: [],
      },
      "GET /api/v1/remote-sources": { sources: [] },
      "GET /api/v1/prefs": { show_torrent_files: false },
      "POST /api/v1/jobs/check-health": { items: [] },
      "POST /api/v1/jobs/inspect": inspect,
      "POST /api/v1/jobs/check-duplicates": ({
        init,
      }: {
        init?: RequestInit;
      }) => {
        const f = init?.body as FormData;
        const names = [
          ...f.getAll("nzb").map((x) => (x as File).name),
          ...f.getAll("url").map(String),
        ];
        return {
          items: names.map((n, i) => ({ ...item(n), index: i })),
          duplicate_actions: {},
        };
      },
      "POST /api/v1/jobs": () =>
        new Response(JSON.stringify({ ids: ["a"], jobs: [], items: [] }), {
          status: 201,
        }),
    });
    vi.stubGlobal("fetch", api.fetch);
    render(<AddDownload open onClose={() => undefined} onAdded={onAdded} />);
    return { ...api, onAdded };
  }

  const torrentRoutes = {
    items: [
      {
        index: 0,
        source: "link",
        status: "ok",
        kind: "torrent",
        name: "Fedora-Workstation-Live-43",
        routes: [
          {
            route: "debrid_cached",
            available: true,
            selected: true,
            cached: "cached",
            reason: { code: "cached", params: { service: "realdebrid" } },
          },
          {
            route: "torrent",
            available: true,
            selected: false,
            reason: { code: "available" },
          },
        ],
      },
    ],
    max_items: 200,
    complete: true,
  };

  async function addMagnet() {
    await userEvent.click(screen.getByLabelText("URLs and magnet links"));
    await userEvent.paste(magnet);
    await userEvent.click(screen.getByRole("button", { name: "Add URLs" }));
    await screen.findByRole("list", { name: "Files to add" });
  }

  it("asks the server what the pasted item is, once for the whole list, and shows its routes in the catalogue's words", async () => {
    // Fails if the list is not inspected, a route shows as the server's code, or the choice between routes is missing.
    const { calls } = inspectSetup(torrentRoutes);
    await addMagnet();
    const route = await screen.findByLabelText(`Route for ${"magnet:Fedora"}`);
    expect(
      within(route)
        .getAllByRole("option")
        .map((o) => o.textContent),
    ).toEqual(["Debrid, if cached · cached", "BitTorrent"]);
    expect(calls.filter((c) => c.path === "/api/v1/jobs/inspect")).toHaveLength(
      1,
    );
  });

  it("sends a torrent to the debrid service only when its route is chosen", async () => {
    // Fails if choosing the debrid route does not set the account of the item, or BitTorrent is sent to debrid.
    const { calls } = inspectSetup(torrentRoutes);
    await addMagnet();
    const route = await screen.findByLabelText("Route for magnet:Fedora");
    expect((route as HTMLSelectElement).value).toBe("torrent");
    await userEvent.selectOptions(route, "debrid_cached");
    await userEvent.click(screen.getByRole("button", { name: /^Add 1/ }));
    await waitFor(() =>
      expect(
        calls.some((c) => c.path === "/api/v1/jobs" && c.method === "POST"),
      ).toBe(true),
    );
    const sent = calls.find(
      (c) => c.method === "POST" && c.path === "/api/v1/jobs",
    )!.body as FormData;
    expect(JSON.parse(String(sent.get("items")))[0].debrid).toBe("deb_1");
  });

  it("keeps the row and its own choices when the inspection fails", async () => {
    // Fails if an unanswered inspection hides the row, blocks the buttons or leaves a route choice behind.
    inspectSetup(() => new Response("{}", { status: 500 }));
    await addMagnet();
    await waitFor(() =>
      expect(
        (screen.getByRole("button", { name: /^Add 1/ }) as HTMLButtonElement)
          .disabled,
      ).toBe(false),
    );
    expect(screen.queryByLabelText("Route for magnet:Fedora")).toBeNull();
    // Without routes the switch of the row is the way to choose debrid.
    expect(
      screen.getByRole("switch", { name: /Send to a debrid service/ }),
    ).toBeTruthy();
  });

  it("takes the kind the server reads over the one guessed from the name", async () => {
    // Fails if a link that the server reads as a torrent stays a web file, or the row of a refused kind can still be added.
    inspectSetup({
      items: [
        {
          index: 0,
          source: "link",
          status: "ok",
          kind: "torrent",
          name: "x",
          routes: [],
        },
      ],
      max_items: 200,
      complete: true,
    });
    await userEvent.click(screen.getByLabelText("URLs and magnet links"));
    await userEvent.paste("https://x.test/disc.iso");
    await userEvent.click(screen.getByRole("button", { name: "Add URLs" }));
    const list = await screen.findByRole("list", { name: "Files to add" });
    await waitFor(() =>
      expect(
        within(list)
          .getAllByRole("listitem")[0]!
          .querySelector("[data-kind]")
          ?.getAttribute("data-kind"),
      ).toBe("torrent"),
    );
  });

  it("adds what is pasted outside a text box", async () => {
    // Fails if "paste anything" needs the box to be focused first.
    inspectSetup({ items: [], max_items: 200, complete: true });
    fireEvent.paste(document.body, {
      clipboardData: { getData: () => magnet },
    });
    await screen.findByRole("list", { name: "Files to add" });
  });
});
