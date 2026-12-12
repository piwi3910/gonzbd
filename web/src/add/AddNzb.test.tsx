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
import { AddNzb } from "./AddNzb.tsx";
import type { CheckItem } from "./actions.ts";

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
      };
    },
    "POST /api/v1/jobs": ({ init }: { init: RequestInit | undefined }) =>
      submit(init?.body as Form),
  });
  vi.stubGlobal("fetch", api.fetch);
  render(<AddNzb open onClose={onClose} onAdded={onAdded} />);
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

describe("Add NZB dialog", () => {
  it("shows the artboard: drop zone, tabs, options, and the three actions", async () => {
    setup({});
    expect(screen.getByRole("dialog", { name: "Add NZBs" })).toBeTruthy();
    expect(screen.getByText("Drop .nzb, .nzb.gz or .zip files")).toBeTruthy();
    for (const t of ["Upload", "From URL", "Paste NZB"])
      expect(screen.getByRole("tab", { name: t })).toBeTruthy();
    expect(screen.getByRole("radio", { name: "Normal" })).toBeTruthy();
    await screen.findByRole("option", { name: "movies" });
    expect(screen.getByLabelText("Archive password")).toBeTruthy();
    expect(screen.getByRole("button", { name: "Cancel" })).toBeTruthy();
    expect(
      (screen.getByRole("button", { name: "Add paused" }) as HTMLButtonElement)
        .disabled,
    ).toBe(true);
    expect(
      (screen.getByRole("button", { name: "Add 0 NZBs" }) as HTMLButtonElement)
        .disabled,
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
    expect(screen.getByRole("button", { name: "Add 1 NZB" })).toBeTruthy();
    expect(screen.getByText(/2 files ready/)).toBeTruthy();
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
    await userEvent.click(screen.getByRole("button", { name: "Add 2 NZBs" }));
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
    expect(form!.get("start_paused")).toBeNull();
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
      (screen.getByRole("button", { name: "Add 0 NZBs" }) as HTMLButtonElement)
        .disabled,
    ).toBe(true);
    await userEvent.click(screen.getByRole("button", { name: "Add anyway" }));
    expect(screen.getByText("1 duplicate will be added")).toBeTruthy();
    await userEvent.click(screen.getByRole("button", { name: "Add 1 NZB" }));
    await waitFor(() => expect(submits(calls)).toHaveLength(1));
    expect(JSON.parse(String(submits(calls)[0]!.get("items")))).toEqual([
      { category: "", force_duplicate: true },
    ]);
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
    await userEvent.click(screen.getByRole("radio", { name: "High" }));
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

  it("adds URLs and pasted NZBs to the same list", async () => {
    const { calls } = setup({});
    await userEvent.click(screen.getByRole("tab", { name: "From URL" }));
    await userEvent.type(
      screen.getByLabelText("NZB URLs"),
      "ftp://nope.example/x.nzb",
    );
    await userEvent.click(screen.getByRole("button", { name: "Add URLs" }));
    expect(screen.getByText(/Not an http or https URL/)).toBeTruthy();
    await userEvent.clear(screen.getByLabelText("NZB URLs"));
    await userEvent.type(
      screen.getByLabelText("NZB URLs"),
      "https://idx.example/getnzb/Show.nzb?apikey=SECRET",
    );
    await userEvent.click(screen.getByRole("button", { name: "Add URLs" }));
    await screen.findByText(/fetched when added/);
    // The key in the query string is not shown.
    expect(document.body.textContent).not.toContain("SECRET");
    await userEvent.click(screen.getByRole("tab", { name: "Paste NZB" }));
    fireEvent.change(screen.getByLabelText("NZB document"), {
      target: { value: "<nzb></nzb>" },
    });
    await userEvent.type(screen.getByLabelText("Name"), "my paste");
    await userEvent.click(
      screen.getByRole("button", { name: "Add pasted NZB" }),
    );
    await waitFor(() =>
      expect(screen.getByRole("button", { name: "Add 2 NZBs" })).toBeTruthy(),
    );
    await userEvent.click(screen.getByRole("button", { name: "Add 2 NZBs" }));
    await waitFor(() => expect(submits(calls)).toHaveLength(1));
    const form = submits(calls)[0]!;
    expect(form.getAll("nzb").map((f) => (f as File).name)).toEqual([
      "my paste.nzb",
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
    await userEvent.click(screen.getByRole("button", { name: "Add 1 NZB" }));
    const alert = await screen.findByText("Could not add the NZBs");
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
    expect(screen.getByRole("button", { name: "Add 1 NZB" })).toBeTruthy();
    expect(calls.filter((c) => c.path === "/api/v1/jobs")).toHaveLength(0);
  });
});
