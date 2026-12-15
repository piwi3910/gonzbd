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
import { ClientKeysBox } from "./ClientKeysBox.tsx";
import { useToasts } from "../ui/toasts.tsx";
import { UsersPane } from "./UsersPane.tsx";

// The user role (GONZBD-241, GONZBD-ADR-20) in the settings: roles, the categories a user may use
// and the per-app keys a user owns.

beforeEach(() => setCsrfToken("tok"));
afterEach(() => {
  cleanup();
  vi.unstubAllGlobals();
});

const iso = (msAgo: number) => new Date(Date.now() - msAgo).toISOString();
const DAY = 86_400_000;

const adminSession = {
  authenticated: true,
  setupRequired: false,
  username: "pascal",
  csrfToken: "tok",
  role: "admin",
  userId: 1,
  totp: false,
  passkeys: 0,
  passkeysAvailable: true,
  passwordChangedAt: iso(41 * DAY),
};

const person = (id: number, username: string, role: string, extra = {}) => ({
  id,
  username,
  email: "",
  role,
  totp: false,
  passkeys: 0,
  createdAt: iso(60 * DAY),
  lastSeenAt: iso(DAY),
  ...extra,
});

const users = [
  person(1, "pascal", "admin"),
  person(2, "lhams", "viewer"),
  person(4, "bob", "user", { allowedCategories: ["*"] }),
];

const categories = { categories: [{ name: "*" }, { name: "tv" }] };

function routes(over: Record<string, unknown> = {}) {
  return {
    "GET /api/v1/auth/session": adminSession,
    "GET /api/v1/users": { users },
    "GET /api/v1/apikeys": { keys: [], clients: [] },
    "GET /api/v1/categories": categories,
    "GET /api/v1/auth/passkeys": { passkeys: [] },
    "GET /api/v1/sessions": { sessions: [] },
    "GET /api/v1/auth/idle-timeout": { idleTimeout: "1d" },
    ...over,
  };
}

const sent = (api: ReturnType<typeof mockApi>, method: string, path: string) =>
  JSON.parse(
    String(api.calls.find((c) => c.method === method && c.path === path)?.body),
  );

const created = (body: object) => () =>
  new Response(JSON.stringify(body), { status: 201 });

describe("Users: the user role", () => {
  it("invites a user with the categories it may use", async () => {
    const api = mockApi(routes({ "POST /api/v1/users": created({ id: 5 }) }));
    vi.stubGlobal("fetch", api.fetch);
    render(<UsersPane />);
    await userEvent.click(
      await screen.findByRole("button", { name: "Invite user" }),
    );
    const dlg = screen.getByRole("dialog", { name: "Invite user" });
    await userEvent.type(within(dlg).getByLabelText("Username"), "alice");
    await userEvent.selectOptions(within(dlg).getByLabelText("Role"), "user");
    await userEvent.type(
      within(dlg).getByLabelText("Initial password"),
      "long-enough-pw",
    );
    // The default category starts allowed: add tv, drop the default.
    await userEvent.click(
      await within(dlg).findByRole("checkbox", { name: "tv" }),
    );
    await userEvent.click(
      within(dlg).getByRole("checkbox", { name: "No category (the default)" }),
    );
    await userEvent.click(
      within(dlg).getByRole("button", { name: "Create user" }),
    );
    await waitFor(() =>
      expect(sent(api, "POST", "/api/v1/users")).toEqual({
        username: "alice",
        role: "user",
        password: "long-enough-pw",
        allowedCategories: ["tv"],
      }),
    );
  });

  it("shows the role and the number of categories, and changes the categories", async () => {
    const api = mockApi(
      routes({
        "PATCH /api/v1/users/4": () =>
          new Response(JSON.stringify(users[2]), { status: 200 }),
      }),
    );
    vi.stubGlobal("fetch", api.fetch);
    render(<UsersPane />);
    const row = (await screen.findByText("bob")).closest("tr")!;
    expect(within(row).getByText("User")).toBeTruthy();
    expect(within(row).getByText("1 category")).toBeTruthy();
    await userEvent.click(screen.getByRole("button", { name: "Edit bob" }));
    const dlg = screen.getByRole("dialog", { name: "Edit bob" });
    await userEvent.click(
      await within(dlg).findByRole("checkbox", { name: "tv" }),
    );
    await userEvent.click(within(dlg).getByRole("button", { name: "Save" }));
    await waitFor(() =>
      expect(sent(api, "PATCH", "/api/v1/users/4")).toEqual({
        allowedCategories: ["*", "tv"],
      }),
    );
  });

  it("shows a user only its own sign-in: not the user list", async () => {
    const api = mockApi(
      routes({
        "GET /api/v1/auth/session": {
          ...adminSession,
          role: "user",
          userId: 4,
        },
      }),
    );
    vi.stubGlobal("fetch", api.fetch);
    render(<UsersPane />);
    expect(await screen.findByText("Your sign-in")).toBeTruthy();
    expect(screen.queryByRole("button", { name: "Invite user" })).toBeNull();
    expect(api.calls.some((c) => c.path === "/api/v1/users")).toBe(false);
  });
});

function KeysOnly() {
  const t = useToasts();
  return (
    <>
      <ClientKeysBox push={t.push} />
      {t.node}
    </>
  );
}

describe("Keys: a key a user owns", () => {
  it("is given to a user, with the scopes that act on jobs", async () => {
    const api = mockApi(
      routes({
        "POST /api/v1/apikeys": created({
          id: "k9",
          name: "bob-sonarr",
          key: "bob-sonarr-secret",
        }),
      }),
    );
    vi.stubGlobal("fetch", api.fetch);
    render(<KeysOnly />);
    await userEvent.click(
      await screen.findByRole("button", { name: /new key/i }),
    );
    const dlg = await screen.findByRole("dialog");
    await userEvent.type(within(dlg).getByLabelText("App"), "bob-sonarr");
    const owner = await within(dlg).findByLabelText("Belongs to");
    // Only a user of the user role can own a key.
    expect(within(owner).queryByRole("option", { name: "lhams" })).toBeNull();
    expect(within(owner).getByRole("option", { name: "bob" })).toBeTruthy();
    const scope = within(dlg).getByLabelText("Can");
    expect(
      within(scope).queryByRole("option", { name: /full/i }),
    ).not.toBeNull();
    await userEvent.selectOptions(owner, "bob");
    expect(within(scope).queryByRole("option", { name: /full/i })).toBeNull();
    await userEvent.click(
      within(dlg).getByRole("button", { name: "Create key" }),
    );
    await waitFor(() =>
      expect(sent(api, "POST", "/api/v1/apikeys")).toMatchObject({
        name: "bob-sonarr",
        ownerId: 4,
      }),
    );
  });

  it("names its owner in the list", async () => {
    const api = mockApi(
      routes({
        "GET /api/v1/apikeys": {
          keys: [],
          clients: [
            {
              id: "c1",
              name: "Sonarr",
              scope: "own_jobs_only",
              prefix: "sonarr-4f1c",
              createdAt: iso(DAY),
              lastUsedAt: null,
              lastClient: "",
              enabled: true,
              ownerId: 4,
              owner: "bob",
            },
          ],
        },
      }),
    );
    vi.stubGlobal("fetch", api.fetch);
    render(<KeysOnly />);
    expect(await screen.findByText("Belongs to bob")).toBeTruthy();
  });
});
