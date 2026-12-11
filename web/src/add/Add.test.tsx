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
import { Add } from "./Add.tsx";

const nzb = (name: string, body = "<nzb/>") =>
  new File([body], name, { type: "application/x-nzb" });

const categories = [
  { name: "tv", dir: "tv", priority: 0, post_process: 3 },
  { name: "movies", dir: "movies", priority: 1, post_process: 2 },
];

const created = (name: string) =>
  new Response(
    JSON.stringify({ ids: ["nzo_1"], jobs: [{ id: "nzo_1", name }] }),
    { status: 201 },
  );
const refused = (status: number, error: string, detail = "") =>
  new Response(JSON.stringify({ error, detail }), { status });

type Form = FormData;
const forms = (calls: { method: string; path: string; body: unknown }[]) =>
  calls
    .filter((c) => c.method === "POST" && c.path === "/api/v1/jobs")
    .map((c) => c.body as Form);

function setup(post: (n: number, form: Form) => Response) {
  let n = 0;
  const api = mockApi({
    "GET /api/v1/categories": { categories },
    "POST /api/v1/jobs": ({ init }: { init: RequestInit | undefined }) =>
      post(n++, init?.body as Form),
  });
  vi.stubGlobal("fetch", api.fetch);
  render(<Add />);
  return api;
}

beforeEach(() => setCsrfToken("tok"));
afterEach(() => {
  cleanup();
  vi.unstubAllGlobals();
});

describe("Add view", () => {
  // Batching several files into one request would give one job per request, not one per NZB, and one verdict for all.
  it("drops several files and creates one job per NZB with the chosen options", async () => {
    const { calls } = setup((_, f) => created((f.get("nzb") as File).name));
    await screen.findByRole("option", { name: "movies" });
    await userEvent.selectOptions(screen.getByLabelText("Category"), "movies");
    await userEvent.selectOptions(screen.getByLabelText("Priority"), "High");
    await userEvent.selectOptions(
      screen.getByLabelText("Post-processing"),
      "Repair and unpack",
    );
    await userEvent.type(screen.getByLabelText("Archive password"), "s3cret");

    fireEvent.drop(screen.getByTestId("dropzone"), {
      dataTransfer: { files: [nzb("a.nzb"), nzb("b.nzb"), nzb("c.nzb")] },
    });
    expect(await screen.findAllByText("Ready to add")).toHaveLength(3);
    await userEvent.click(
      screen.getByRole("button", { name: "Add 3 files to queue" }),
    );

    await waitFor(() =>
      expect(screen.getAllByText("Added to the queue")).toHaveLength(3),
    );
    const sent = forms(calls);
    expect(sent.map((f) => (f.get("nzb") as File).name)).toEqual([
      "a.nzb",
      "b.nzb",
      "c.nzb",
    ]);
    for (const f of sent) {
      expect(f.getAll("nzb")).toHaveLength(1);
      expect(f.get("category")).toBe("movies");
      expect(f.get("priority")).toBe("1");
      expect(f.get("post_process")).toBe("2");
      expect(f.get("password")).toBe("s3cret");
      expect(f.has("allow_duplicate")).toBe(false);
    }
    expect(screen.getByRole("status").textContent).toContain(
      "Added 3 of 3 files.",
    );
  });

  // Options left on "Default" must not be sent, or they would override the category's defaults.
  it("omits options the user left at their default", async () => {
    const { calls } = setup((_, f) => created((f.get("nzb") as File).name));
    fireEvent.drop(screen.getByTestId("dropzone"), {
      dataTransfer: { files: [nzb("a.nzb")] },
    });
    await userEvent.click(
      await screen.findByRole("button", { name: "Add 1 file to queue" }),
    );
    await waitFor(() => expect(forms(calls)).toHaveLength(1));
    const f = forms(calls)[0]!;
    for (const k of ["category", "priority", "post_process", "password"])
      expect(f.has(k)).toBe(false);
  });

  // A rejected file must show its own reason and leave the others alone; a batch-wide failure would hide which file was bad.
  it("rejects invalid files per file with the reason shown", async () => {
    const { calls } = setup((i, f) =>
      i === 1
        ? refused(
            400,
            "unsupported NZB: bad.nzb",
            "line 1: not an NZB document",
          )
        : created((f.get("nzb") as File).name),
    );
    fireEvent.drop(screen.getByTestId("dropzone"), {
      dataTransfer: {
        files: [
          nzb("good.nzb"),
          nzb("bad.nzb", "nope"),
          nzb("also-good.nzb"),
          nzb("empty.nzb", ""),
        ],
      },
    });
    await userEvent.click(
      await screen.findByRole("button", { name: "Add 3 files to queue" }),
    );
    await waitFor(() =>
      expect(screen.getByRole("status").textContent).toContain(
        "Added 2 of 3 files. 1 needs your attention.",
      ),
    );

    const items = within(
      screen.getByRole("list", { name: "Selected files" }),
    ).getAllByRole("listitem");
    expect(items).toHaveLength(4);
    expect(within(items[0]!).getByText("Added to the queue")).toBeTruthy();
    expect(within(items[1]!).getByText("Rejected")).toBeTruthy();
    expect(within(items[1]!).getByRole("alert").textContent).toContain(
      "unsupported NZB: bad.nzb: line 1: not an NZB document",
    );
    expect(within(items[2]!).getByText("Added to the queue")).toBeTruthy();
    // The empty file never left the browser.
    expect(within(items[3]!).getByRole("alert").textContent).toContain(
      "The file is empty",
    );
    expect(forms(calls)).toHaveLength(3);
  });

  // A 409 must offer "add anyway" and resubmit that one file with allow_duplicate set.
  it("shows a duplicate per file and re-adds it on request", async () => {
    const { calls } = setup((_, f) =>
      f.get("allow_duplicate") === "true"
        ? created("dup.nzb")
        : refused(
            409,
            "duplicate NZB",
            "an identical NZB is already in the queue",
          ),
    );
    fireEvent.drop(screen.getByTestId("dropzone"), {
      dataTransfer: { files: [nzb("dup.nzb")] },
    });
    await userEvent.click(
      await screen.findByRole("button", { name: "Add 1 file to queue" }),
    );
    expect(
      await screen.findByText("Already in your queue or history"),
    ).toBeTruthy();
    expect(
      screen.getByText(
        "duplicate NZB: an identical NZB is already in the queue",
      ),
    ).toBeTruthy();

    await userEvent.click(screen.getByRole("button", { name: /^Add anyway/ }));
    await waitFor(() =>
      expect(screen.getByText("Added to the queue")).toBeTruthy(),
    );
    const sent = forms(calls);
    expect(sent).toHaveLength(2);
    expect(sent[1]!.get("allow_duplicate")).toBe("true");
  });

  // Without the categories endpoint the form must still work.
  it("still works when categories cannot be loaded", async () => {
    const api = mockApi({});
    vi.stubGlobal("fetch", api.fetch);
    render(<Add />);
    expect(
      await screen.findByRole("button", { name: "Choose files" }),
    ).toBeTruthy();
    expect(
      (screen.getByLabelText("Category") as HTMLSelectElement)
        .selectedOptions[0]!.text,
    ).toBe("No category");
  });
});
