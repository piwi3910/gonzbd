import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";
import {
  cleanup,
  fireEvent,
  render,
  screen,
  waitFor,
} from "@testing-library/react";
import { setCsrfToken } from "../api/client.ts";
import type { DebridRule } from "../api/types.ts";
import { mockApi } from "../test/helpers.ts";
import { DebridRules } from "./DebridRules.tsx";

beforeEach(() => setCsrfToken("tok"));
afterEach(() => {
  cleanup();
  vi.unstubAllGlobals();
});

const accounts = [
  {
    id: "deb_1",
    name: "Main",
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

const big: DebridRule = {
  id: "rule_a",
  name: "Big packs",
  enabled: true,
  match: { categories: ["tv"], min_size: 10 * 1024 ** 3 },
  accounts: ["deb_1"],
  only_when_cached: true,
};
const small: DebridRule = {
  id: "rule_b",
  name: "Small ones",
  enabled: false,
  match: { max_size: 1024 ** 3 },
  direct: true,
};

function setup(rules: DebridRule[], extra: Record<string, unknown> = {}) {
  let saved = rules;
  const api = mockApi({
    "GET /api/v1/settings/debrid-rules": () => ({
      rules: saved,
      uncached_max_wait: 600,
    }),
    "PUT /api/v1/settings/debrid-rules": ({ init }: { init?: RequestInit }) => {
      const body = JSON.parse(String(init?.body)) as {
        rules: DebridRule[];
        uncached_max_wait: number;
      };
      saved = body.rules.map((r, i) => ({ ...r, id: r.id ?? `rule_new${i}` }));
      return { rules: saved, uncached_max_wait: body.uncached_max_wait };
    },
    "GET /api/v1/settings/debrid-accounts": { accounts, services: [] },
    ...extra,
  });
  vi.stubGlobal("fetch", api.fetch);
  const push = vi.fn();
  render(<DebridRules push={push} />);
  return { api, push };
}

const puts = (api: ReturnType<typeof mockApi>) =>
  api.calls
    .filter(
      (c) => c.method === "PUT" && c.path === "/api/v1/settings/debrid-rules",
    )
    .map(
      (c) =>
        JSON.parse(String(c.body)) as {
          rules: DebridRule[];
          uncached_max_wait: number;
        },
    );

describe("Routing rules for debrid", () => {
  it("lists the rules in order with what each matches and where it sends", async () => {
    // Fails if the rules are not shown in the server's order, a disabled rule is not marked, or a
    // rule's conditions and accounts are missing from its row.
    setup([big, small]);
    expect(await screen.findByText("Big packs")).toBeTruthy();
    const rows = screen.getAllByText(/Big packs|Small ones/);
    expect(rows.map((r) => r.textContent)).toEqual(["Big packs", "Small ones"]);
    expect(screen.getByText(/Categories: tv/)).toBeTruthy();
    expect(screen.getByText(/Main/)).toBeTruthy();
    expect(screen.getByText(/Only when cached/)).toBeTruthy();
    expect(screen.getByText("off")).toBeTruthy();
    expect(screen.getByText(/No debrid account \(direct\)/)).toBeTruthy();
  });

  it("adds a rule with plain fields and sends the whole list", async () => {
    // Fails if the new rule is not appended after the existing ones, or its fields are not sent in
    // bytes, names and ids as the API expects.
    const { api } = setup([big]);
    fireEvent.click(await screen.findByText("Add a rule"));
    fireEvent.change(screen.getByLabelText("Name"), {
      target: { value: "Packs" },
    });
    fireEvent.change(screen.getByLabelText("Smallest size (GiB)"), {
      target: { value: "20" },
    });
    fireEvent.change(screen.getByLabelText("Indexers or feeds"), {
      target: { value: "NZBgeek, other" },
    });
    fireEvent.click(screen.getByLabelText("Magnet link"));
    fireEvent.change(screen.getByLabelText("Send to"), {
      target: { value: "accounts" },
    });
    fireEvent.change(screen.getByLabelText("Account 1"), {
      target: { value: "deb_2" },
    });
    fireEvent.change(screen.getByLabelText("Account 2"), {
      target: { value: "deb_1" },
    });
    fireEvent.click(screen.getByLabelText(/Only when cached/));
    fireEvent.change(screen.getByLabelText(/Longest wait for an uncached/), {
      target: { value: "30" },
    });
    fireEvent.click(screen.getByText("Save rule"));
    await waitFor(() => expect(puts(api)).toHaveLength(1));
    const sent = puts(api)[0]!;
    expect(sent.rules).toHaveLength(2);
    expect(sent.rules[0]!.id).toBe("rule_a");
    expect(sent.rules[1]).toMatchObject({
      name: "Packs",
      enabled: true,
      accounts: ["deb_2", "deb_1"],
      only_when_cached: true,
      direct: false,
      uncached_max_wait: 1800,
      match: {
        min_size: 20 * 1024 ** 3,
        max_size: 0,
        indexers: ["NZBgeek", "other"],
        kinds: ["magnet"],
        categories: [],
      },
    });
    expect(sent.uncached_max_wait).toBe(600);
    expect(await screen.findByText("Packs")).toBeTruthy();
  });

  it("asks for a name and keeps the form when it is missing", async () => {
    // Fails if a rule without a name is sent.
    const { api } = setup([]);
    fireEvent.click(await screen.findByText("Add a rule"));
    fireEvent.click(screen.getByText("Save rule"));
    expect(await screen.findByText("Give the rule a name.")).toBeTruthy();
    expect(puts(api)).toHaveLength(0);
  });

  it("orders the rules: moving one down sends the list in the new order", async () => {
    // Fails if the buttons do not change the order that is saved, or the first rule can move up.
    const { api } = setup([big, small]);
    await screen.findByText("Big packs");
    expect(
      (screen.getByLabelText("Move the rule Big packs up") as HTMLButtonElement)
        .disabled,
    ).toBe(true);
    fireEvent.click(screen.getByLabelText("Move the rule Big packs down"));
    await waitFor(() => expect(puts(api)).toHaveLength(1));
    expect(puts(api)[0]!.rules.map((r) => r.id)).toEqual(["rule_b", "rule_a"]);
    await waitFor(() =>
      expect(
        screen.getAllByText(/Big packs|Small ones/).map((r) => r.textContent),
      ).toEqual(["Small ones", "Big packs"]),
    );
  });

  it("edits and removes a rule", async () => {
    // Fails if editing loses the rule's id or conditions, or removing sends the rule again.
    const { api } = setup([big, small]);
    fireEvent.click(await screen.findByLabelText("Edit the rule Big packs"));
    expect((screen.getByLabelText("Name") as HTMLInputElement).value).toBe(
      "Big packs",
    );
    expect(
      (screen.getByLabelText("Smallest size (GiB)") as HTMLInputElement).value,
    ).toBe("10");
    fireEvent.change(screen.getByLabelText("Name"), {
      target: { value: "Huge packs" },
    });
    fireEvent.click(screen.getByText("Save rule"));
    await waitFor(() => expect(puts(api)).toHaveLength(1));
    expect(puts(api)[0]!.rules[0]).toMatchObject({
      id: "rule_a",
      name: "Huge packs",
      accounts: ["deb_1"],
      match: { min_size: 10 * 1024 ** 3, categories: ["tv"] },
    });
    fireEvent.click(await screen.findByLabelText("Remove the rule Small ones"));
    await waitFor(() => expect(puts(api)).toHaveLength(2));
    expect(puts(api)[1]!.rules.map((r) => r.id)).toEqual(["rule_a"]);
  });

  it("tests a sample download and shows the rule, the accounts and each outcome", async () => {
    // Fails if the sample is not sent in bytes with the tracker list, or the answer does not name the
    // rule that matched and what happens for each answer of the cache check.
    const { api } = setup([big], {
      "POST /api/v1/settings/debrid-rules/test": {
        source: "rule",
        rule: big,
        position: 0,
        category: "tv",
        direct: false,
        accounts: ["deb_1"],
        routes: ["debrid_cached", "torrent"],
        unknown_routes: [],
        outcomes: [
          { cache: "cached", route: "debrid", reason_code: "cached" },
          { cache: "not_cached", route: "torrent", reason_code: "not_cached" },
          {
            cache: "unknown",
            route: "debrid",
            reason_code: "check_failed",
            wait: 1800,
          },
        ],
      },
    });
    await screen.findByText("Big packs");
    fireEvent.change(screen.getByLabelText("Sample category"), {
      target: { value: "tv" },
    });
    fireEvent.change(screen.getByLabelText("Sample size (GiB)"), {
      target: { value: "12" },
    });
    fireEvent.change(screen.getByLabelText("Sample tracker"), {
      target: { value: "a.example, b.example" },
    });
    fireEvent.click(screen.getByText("Test the rules"));
    const out = await screen.findByTestId("debrid-rule-result");
    expect(out.textContent).toContain("Rule 1: Big packs");
    expect(out.textContent).toContain("Accounts: Main");
    expect(out.textContent).toContain("Cached: sent to the debrid service");
    expect(out.textContent).toContain("Not cached: BitTorrent client");
    expect(out.textContent).toContain("waits 30 min at most");
    const call = api.calls.find((c) => c.method === "POST");
    expect(JSON.parse(String(call!.body))).toEqual({
      sample: {
        category: "tv",
        size: 12 * 1024 ** 3,
        indexer: "",
        trackers: ["a.example", "b.example"],
        kind: "magnet",
      },
    });
  });

  it("is hidden when the server has no routing rules", async () => {
    // Fails if the section shows for a server that answers 501.
    const api = mockApi({
      "GET /api/v1/settings/debrid-rules": () =>
        new Response(JSON.stringify({ error: "no" }), { status: 501 }),
      "GET /api/v1/settings/debrid-accounts": { accounts, services: [] },
    });
    vi.stubGlobal("fetch", api.fetch);
    render(<DebridRules push={vi.fn()} />);
    await waitFor(() => expect(api.calls.length).toBeGreaterThan(1));
    expect(screen.queryByText("Routing rules")).toBeNull();
  });
});
