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
import { baseRoutes } from "./testFixtures.ts";
import type { Sorter, SorterPreview } from "./sorting.ts";

beforeEach(() => setCsrfToken("tok"));
afterEach(() => {
  cleanup();
  vi.unstubAllGlobals();
});

const MIB = 1024 * 1024;

const sorters: Sorter[] = [
  {
    id: "s1",
    name: "TV shows",
    position: 0,
    enabled: true,
    categories: ["tv"],
    types: ["tv", "date"],
    min_size: 50 * MIB,
    multipart_label: "",
    format: "%sn/Season %s/%sn - S%0sE%0e.%ext",
    include_api: false,
  },
  {
    id: "s2",
    name: "Movies",
    position: 1,
    enabled: true,
    categories: [],
    types: ["movie"],
    min_size: 100 * MIB,
    multipart_label: " - CD%1",
    format: "%sn (%y)/%sn (%y).%ext",
    include_api: true,
  },
];

/** What the server answers for a name, for the two sorters above. */
function previewFor(body: {
  name: string;
  category?: string;
  via_api?: boolean;
  format?: string;
}): SorterPreview {
  const tv = /S02E05/.test(body.name);
  const base = {
    kind: tv ? "tv" : "movie",
    title: tv ? "Some Show" : "Some Movie",
    season: tv ? 2 : 0,
    episodes: tv ? [5] : [],
    year: tv ? 0 : 2020,
    resolution: "1080p",
    episode_title: tv ? "The Reckoning" : "",
    season_pack: false,
  } as const;
  if (body.format !== undefined)
    return {
      ...base,
      matched: null,
      skipped: [],
      path: body.format.endsWith(".%ext") ? "Edited/format.ext" : "Edited/",
      renames_files: body.format.endsWith(".%ext"),
    };
  if (tv && body.category === "tv")
    return body.via_api
      ? {
          ...base,
          matched: null,
          skipped: [{ id: "s1", name: "TV shows", reason: "api" }],
          path: "",
          renames_files: false,
        }
      : {
          ...base,
          matched: { id: "s1", name: "TV shows" },
          skipped: [],
          path: "Some Show/Season 2/Some Show - S02E05.ext",
          renames_files: true,
        };
  return {
    ...base,
    matched: { id: "s2", name: "Movies" },
    skipped: [{ id: "s1", name: "TV shows", reason: "type" }],
    path: "Some Movie (2020)/Some Movie (2020).ext",
    renames_files: true,
  };
}

function setup(extra: Record<string, unknown> = {}, list = sorters) {
  const api = mockApi({
    ...baseRoutes(),
    "GET /api/v1/sorters": {
      sorters: list,
      types: ["tv", "date", "movie", "unknown"],
    },
    "POST /api/v1/sorters/preview": ({ init }: { init?: RequestInit }) =>
      previewFor(JSON.parse(String(init?.body))),
    "GET /api/v1/categories": {
      categories: [{ name: "*" }, { name: "tv" }, { name: "movies" }],
    },
    "GET /api/v1/auth/session": { authenticated: true, role: "admin" },
    ...extra,
  });
  vi.stubGlobal("fetch", api.fetch);
  render(<Settings route="settings" param="sorting" />);
  return api;
}

const lastPreview = (api: ReturnType<typeof mockApi>) =>
  JSON.parse(
    String(
      [...api.calls]
        .reverse()
        .find((c) => c.path === "/api/v1/sorters/preview")!.body,
    ),
  );

describe("Sorting pane", () => {
  it("lists the sorters in order with their format, categories and kinds", async () => {
    setup();
    const table = await screen.findByRole("table", {
      name: "Sorters, in the order tried",
    });
    const rows = within(table).getAllByRole("row");
    expect(within(rows[1]!).getByText("TV shows")).toBeTruthy();
    expect(
      within(rows[1]!).getByText("%sn/Season %s/%sn - S%0sE%0e.%ext"),
    ).toBeTruthy();
    expect(within(rows[1]!).getByText("tv")).toBeTruthy();
    expect(
      within(rows[1]!).getByText("TV episodes, Dated episodes"),
    ).toBeTruthy();
    expect(within(rows[2]!).getByText("Every category")).toBeTruthy();
    expect(within(rows[2]!).getByText("Also API jobs")).toBeTruthy();
    expect(within(rows[1]!).queryByText("Also API jobs")).toBeNull();
  });

  it("says sorting is off when there are no sorters", async () => {
    setup({}, []);
    expect(await screen.findByText(/Sorting is off/)).toBeTruthy();
  });

  it("previews the path of a sample name and the sorter that matched", async () => {
    const api = setup();
    // The sample name opens with the example episode; the default category matches the movie sorter.
    expect(await screen.findByTestId("sort-path")).toBeTruthy();
    const name = screen.getByLabelText("Job name");
    await userEvent.clear(name);
    await userEvent.type(name, "Some.Show.S02E05.1080p.WEB-DL");
    await userEvent.selectOptions(screen.getByLabelText("Category"), "tv");
    await waitFor(() =>
      expect(screen.getByTestId("sort-path").textContent).toBe(
        "Some Show/Season 2/Some Show - S02E05.ext",
      ),
    );
    expect(lastPreview(api)).toMatchObject({
      name: "Some.Show.S02E05.1080p.WEB-DL",
      category: "tv",
      via_api: false,
    });
    expect(screen.getByTestId("sort-sorter").textContent).toContain("TV shows");
    expect(screen.getByTestId("sort-read").textContent).toContain(
      "season 2, episode 5",
    );
    expect(
      screen.getByText(/The largest file is renamed to this/),
    ).toBeTruthy();
  });

  it("shows that a job added through an API is left alone unless a sorter opts in", async () => {
    const api = setup();
    const name = await screen.findByLabelText("Job name");
    await userEvent.clear(name);
    await userEvent.type(name, "Some.Show.S02E05.1080p.WEB-DL");
    await userEvent.selectOptions(screen.getByLabelText("Category"), "tv");
    await userEvent.click(
      screen.getByLabelText("The job was added through an API"),
    );
    await waitFor(() =>
      expect(screen.getByTestId("sort-sorter").textContent).toContain(
        "None takes it",
      ),
    );
    expect(lastPreview(api).via_api).toBe(true);
    expect(screen.getByTestId("sort-sorter").textContent).toContain(
      "TV shows: skips jobs added through an API",
    );
    expect(screen.getByTestId("sort-path").textContent).toContain(
      "published as it is",
    );
  });

  it("previews the format being edited instead of the saved sorters", async () => {
    const api = setup();
    await userEvent.click(
      await screen.findByRole("button", { name: "Edit TV shows" }),
    );
    const format = await screen.findByLabelText("Format");
    await userEvent.clear(format);
    await userEvent.type(format, "%sn/Show");
    await waitFor(() =>
      expect(screen.getByTestId("sort-path").textContent).toBe("Edited/"),
    );
    expect(lastPreview(api)).toMatchObject({ format: "%sn/Show" });
    expect(screen.getByTestId("sort-sorter").textContent).toContain(
      "The format being edited",
    );
    expect(screen.getByText(/The files keep their names/)).toBeTruthy();
  });

  it("adds a sorter with its categories, kinds and the API opt-in", async () => {
    const api = setup({
      "POST /api/v1/sorters": { ...sorters[0], id: "s3", name: "Anime" },
    });
    await userEvent.click(
      await screen.findByRole("button", { name: "Add sorter" }),
    );
    await userEvent.type(screen.getByLabelText("Name"), "Anime");
    await userEvent.type(screen.getByLabelText("Format"), "%sn/%sn - %0e.%ext");
    await userEvent.click(screen.getByLabelText("Every category"));
    await userEvent.click(screen.getByLabelText("movies"));
    await userEvent.click(screen.getByLabelText(/Dated episodes/));
    await userEvent.click(
      screen.getByLabelText("Also sort jobs added through the API"),
    );
    await userEvent.click(screen.getByRole("button", { name: "Save" }));
    await waitFor(() =>
      expect(
        api.calls.find(
          (c) => c.method === "POST" && c.path === "/api/v1/sorters",
        ),
      ).toBeTruthy(),
    );
    const post = api.calls.find(
      (c) => c.path === "/api/v1/sorters" && c.method === "POST",
    )!;
    expect(JSON.parse(String(post.body))).toEqual({
      name: "Anime",
      format: "%sn/%sn - %0e.%ext",
      enabled: true,
      categories: ["movies"],
      types: ["tv", "date"],
      min_size: 50 * MIB,
      multipart_label: "",
      include_api: true,
    });
  });

  it("shows the server's complaint next to the field", async () => {
    setup({
      "POST /api/v1/sorters": () =>
        new Response(
          JSON.stringify({
            error: "invalid sorter",
            detail: "the format is a path inside the category's folder",
            field: "format",
          }),
          { status: 400, headers: { "Content-Type": "application/json" } },
        ),
    });
    await userEvent.click(
      await screen.findByRole("button", { name: "Add sorter" }),
    );
    await userEvent.type(screen.getByLabelText("Name"), "x");
    await userEvent.type(screen.getByLabelText("Format"), "/abs/%sn");
    await userEvent.click(screen.getByRole("button", { name: "Save" }));
    expect(
      await screen.findByText(/the format is a path inside the category/),
    ).toBeTruthy();
  });

  it("moves a sorter down and switches one off", async () => {
    const api = setup({
      "PUT /api/v1/sorters/order": { sorters: [sorters[1], sorters[0]] },
      "PUT /api/v1/sorters/s1": { ...sorters[0], enabled: false },
    });
    await userEvent.click(
      await screen.findByRole("button", { name: "Move TV shows down" }),
    );
    await waitFor(() =>
      expect(
        api.calls.find((c) => c.path === "/api/v1/sorters/order"),
      ).toBeTruthy(),
    );
    expect(
      JSON.parse(
        String(api.calls.find((c) => c.path === "/api/v1/sorters/order")!.body),
      ),
    ).toEqual({ ids: ["s2", "s1"] });
    await userEvent.click(screen.getByLabelText("Enable TV shows"));
    await waitFor(() =>
      expect(
        api.calls.find((c) => c.path === "/api/v1/sorters/s1"),
      ).toBeTruthy(),
    );
    expect(
      JSON.parse(
        String(api.calls.find((c) => c.path === "/api/v1/sorters/s1")!.body),
      ),
    ).toEqual({ enabled: false });
  });
});
