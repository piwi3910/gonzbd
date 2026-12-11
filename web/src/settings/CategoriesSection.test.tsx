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
import { CategoriesSection } from "./CategoriesSection.tsx";

const list = {
  categories: [
    { name: "*", dir: "", priority: 0, post_process: 3 },
    { name: "tv", dir: "tv", priority: 0, post_process: 3 },
    { name: "movies", dir: "movies", priority: 1, post_process: 2 },
  ],
};

function setup(extra: Record<string, unknown> = {}) {
  const api = mockApi({ "GET /api/v1/categories": list, ...extra });
  vi.stubGlobal("fetch", api.fetch);
  render(<CategoriesSection />);
  return api;
}

beforeEach(() => setCsrfToken("tok"));
afterEach(() => {
  cleanup();
  vi.unstubAllGlobals();
});

describe("Categories section", () => {
  // Creating sends PUT /categories/{name} with the typed folder, priority and level.
  it("adds a category with a PUT", async () => {
    const { calls } = setup({
      "PUT /api/v1/categories/music": { name: "music" },
    });
    await userEvent.click(
      await screen.findByRole("button", { name: "Add category" }),
    );
    await userEvent.type(screen.getByLabelText("Name"), "music");
    await userEvent.type(screen.getByLabelText("Folder"), "audio");
    await userEvent.selectOptions(screen.getByLabelText("Processing"), "1");
    await userEvent.click(
      screen.getByRole("button", { name: "Save category" }),
    );
    await waitFor(() =>
      expect(calls.some((c) => c.method === "PUT")).toBe(true),
    );
    const put = calls.find((c) => c.method === "PUT")!;
    expect(put.path).toBe("/api/v1/categories/music");
    expect(JSON.parse(put.body as string)).toEqual({
      dir: "audio",
      priority: 0,
      post_process: 1,
    });
  });

  // An empty name must be refused in the form, next to the field, before any request.
  it("validates the name inline without calling the server", async () => {
    const { calls } = setup();
    await userEvent.click(
      await screen.findByRole("button", { name: "Add category" }),
    );
    await userEvent.click(
      screen.getByRole("button", { name: "Save category" }),
    );
    const name = screen.getByLabelText("Name");
    expect(name.getAttribute("aria-invalid")).toBe("true");
    expect(screen.getByText(/Enter a name for the category/)).toBeTruthy();
    expect(calls.some((c) => c.method === "PUT")).toBe(false);
  });

  // The server's 400 {error, field:"dir"} must appear at the Folder input.
  it("shows a server validation error next to the folder field", async () => {
    setup({
      "PUT /api/v1/categories/bad": new Response(
        JSON.stringify({
          error: "invalid destination",
          detail: "destination is outside the complete directory",
          field: "dir",
        }),
        { status: 400 },
      ),
    });
    await userEvent.click(
      await screen.findByRole("button", { name: "Add category" }),
    );
    await userEvent.type(screen.getByLabelText("Name"), "bad");
    await userEvent.type(screen.getByLabelText("Folder"), "/etc");
    await userEvent.click(
      screen.getByRole("button", { name: "Save category" }),
    );
    const err = await screen.findByText(/outside the complete directory/);
    expect(
      screen.getByLabelText("Folder").getAttribute("aria-describedby"),
    ).toContain(err.id);
    expect(screen.getByLabelText("Folder").getAttribute("aria-invalid")).toBe(
      "true",
    );
  });

  // Deleting must ask where queued jobs go and pass it as ?reassign=.
  it("deletes with reassignment of queued jobs", async () => {
    const { calls } = setup({
      "DELETE /api/v1/categories/tv": { deleted: "tv", reassigned: 2 },
    });
    await userEvent.click(
      await screen.findByRole("button", { name: "Delete category tv" }),
    );
    const dialog = screen.getByRole("dialog");
    await userEvent.selectOptions(
      within(dialog).getByLabelText("Move queued downloads to"),
      "movies",
    );
    await userEvent.click(
      within(dialog).getByRole("button", { name: "Delete category" }),
    );
    await waitFor(() =>
      expect(calls.some((c) => c.method === "DELETE")).toBe(true),
    );
    expect(calls.find((c) => c.method === "DELETE")!.search).toBe(
      "?reassign=movies",
    );
    expect(await screen.findByText(/2 jobs moved to movies/)).toBeTruthy();
  });

  // The default category cannot be removed, so no Delete button is offered for it.
  it("offers no delete for the default category", async () => {
    setup();
    await screen.findByRole("button", { name: "Edit category tv" });
    expect(
      screen.queryByRole("button", { name: "Delete category *" }),
    ).toBeNull();
    expect(
      screen.getByRole("button", { name: "Edit category *" }),
    ).toBeTruthy();
  });

  // A server that answers with a bare array (older shape) must still list.
  it("accepts a bare array answer", async () => {
    const api = mockApi({ "GET /api/v1/categories": list.categories });
    vi.stubGlobal("fetch", api.fetch);
    render(<CategoriesSection />);
    expect(
      await screen.findByRole("button", { name: "Edit category movies" }),
    ).toBeTruthy();
  });
});
