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
import { AddDownload } from "./AddDownload.tsx";

const accounts = [
  {
    id: "deb_1",
    name: "Main RD",
    service: "realdebrid",
    token: "********",
    created_at: "",
  },
  {
    id: "deb_2",
    name: "Spare",
    service: "torbox",
    token: "********",
    created_at: "",
  },
];

function setup(debridAccounts = accounts, tvRoute = "deb_1") {
  const onAdded = vi.fn();
  const api = mockApi({
    "GET /api/v1/categories": {
      categories: [
        { name: "*", dir: "", priority: 0, post_process: 3 },
        {
          name: "tv",
          dir: "tv",
          priority: 0,
          post_process: 3,
          debrid_account: tvRoute,
        },
      ],
    },
    "GET /api/v1/storage": { dirs: [] },
    "GET /api/v1/settings/debrid-accounts": {
      accounts: debridAccounts,
      services: [],
    },
    "POST /api/v1/jobs/check-health": { items: [] },
    "POST /api/v1/jobs/check-duplicates": ({
      init,
    }: {
      init?: RequestInit;
    }) => {
      const urls = ((init?.body ?? new FormData()) as FormData)
        .getAll("url")
        .map(String);
      return {
        items: urls.map((u, index) => ({
          index,
          name: u,
          bytes: 1,
          hash: u,
          category_guess: "",
          matches: [],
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
  render(<AddDownload open onClose={() => undefined} onAdded={onAdded} />);
  return { ...api, onAdded };
}

const rowOf = (text: string) =>
  within(screen.getByRole("list", { name: "Files to add" }))
    .getAllByRole("listitem")
    .find((li) => li.textContent?.includes(text))!;

async function addLinks(text: string) {
  await userEvent.click(screen.getByRole("tab", { name: "From URL" }));
  await userEvent.click(screen.getByLabelText("URLs and magnet links"));
  await userEvent.paste(text);
  await userEvent.click(screen.getByRole("button", { name: "Add URLs" }));
  await screen.findByRole("list", { name: "Files to add" });
}

beforeEach(() => setCsrfToken("tok"));
afterEach(() => {
  cleanup();
  vi.unstubAllGlobals();
});

describe("Add download: debrid", () => {
  it("sends a torrent to the account its category names and a hoster link when the row says so", async () => {
    // Fails if a magnet link stays "not supported" although its category sends torrents to an account,
    // is sent without that account, or a hoster link is sent to debrid without the switch of its row.
    const { calls, onAdded } = setup();
    await screen.findByRole("option", { name: "tv" });
    await userEvent.selectOptions(screen.getByLabelText("Category"), "tv");
    await addLinks(
      "magnet:?xt=urn:btih:abc&dn=Show\nhttps://hoster.example/file/1",
    );
    const magnet = rowOf("magnet:");
    expect(within(magnet).getByText("Torrent via debrid")).toBeTruthy();
    expect(within(magnet).queryByText("Not supported yet")).toBeNull();
    // The hoster link is an NZB link until the row says otherwise.
    const hoster = rowOf("hoster.example");
    await userEvent.click(
      within(hoster).getByRole("switch", { name: /Send to a debrid service/ }),
    );
    expect(within(hoster).getByText(/via debrid/)).toBeTruthy();
    await waitFor(() =>
      expect(
        (screen.getByRole("button", { name: /^Add 2/ }) as HTMLButtonElement)
          .disabled,
      ).toBe(false),
    );
    await userEvent.click(screen.getByRole("button", { name: /^Add 2/ }));
    await waitFor(() => expect(onAdded).toHaveBeenCalled());
    const post = calls.find(
      (c) => c.method === "POST" && c.path === "/api/v1/jobs",
    )!;
    const sent = post.body as FormData;
    const items = JSON.parse(String(sent.get("items"))) as {
      debrid?: string;
      kind?: string;
    }[];
    expect(items.map((i) => i.debrid)).toEqual(["deb_1", "deb_1"]);
    expect(items.some((i) => i.kind !== undefined)).toBe(false);
  });

  it("sends to the account chosen in the dialog, and keeps a torrent a plain torrent without any route", async () => {
    // Fails if the dialog's account choice is ignored, or a torrent that no setting routes is sent to debrid.
    const { calls } = setup(accounts, "");
    await screen.findByRole("option", { name: "tv" });
    await addLinks("magnet:?xt=urn:btih:abc");
    const magnet = rowOf("magnet:");
    expect(within(magnet).queryByText("Not supported yet")).toBeNull();
    expect(
      within(magnet).getByRole("switch", { name: /Download in order/ }),
    ).toBeTruthy();
    await userEvent.selectOptions(
      screen.getByLabelText("Debrid account"),
      "deb_2",
    );
    await userEvent.click(
      within(magnet).getByRole("switch", { name: /Send to a debrid service/ }),
    );
    expect(within(magnet).queryByText("Not supported yet")).toBeNull();
    expect(
      within(magnet).queryByRole("switch", { name: /Download in order/ }),
    ).toBeNull();
    await userEvent.click(screen.getByRole("button", { name: /^Add 1/ }));
    await waitFor(() =>
      expect(
        calls.some((c) => c.path === "/api/v1/jobs" && c.method === "POST"),
      ).toBe(true),
    );
    const post = calls.find(
      (c) => c.method === "POST" && c.path === "/api/v1/jobs",
    )!;
    const items = JSON.parse(String((post.body as FormData).get("items"))) as {
      debrid?: string;
    }[];
    expect(items[0]!.debrid).toBe("deb_2");
  });

  it("offers no debrid choice without an account", async () => {
    // Fails if the switch or the account choice shows although no account exists.
    setup([]);
    await screen.findByRole("option", { name: "tv" });
    await addLinks("magnet:?xt=urn:btih:abc");
    expect(
      screen.queryByRole("switch", { name: /Send to a debrid service/ }),
    ).toBeNull();
    expect(screen.queryByLabelText("Debrid account")).toBeNull();
    expect(
      within(rowOf("magnet:")).queryByText("Not supported yet"),
    ).toBeNull();
  });
});
