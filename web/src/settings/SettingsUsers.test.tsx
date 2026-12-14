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
import { ago, changedLabel, signInLabel } from "./users.ts";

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
  passkeys: 1,
  passkeysAvailable: true,
  passwordChangedAt: iso(41 * DAY),
};

const users = [
  {
    id: 1,
    username: "pascal",
    email: "pascal@watteel.com",
    role: "admin",
    totp: false,
    passkeys: 2,
    createdAt: iso(90 * DAY),
    lastSeenAt: iso(1000),
  },
  {
    id: 2,
    username: "lhams",
    email: "lhams@watteel.com",
    role: "viewer",
    totp: true,
    passkeys: 0,
    createdAt: iso(60 * DAY),
    lastSeenAt: iso(2 * DAY),
  },
];

const client = (id: string, name: string, over: object = {}) => ({
  id,
  name,
  scope: "full",
  prefix: `${name.toLowerCase()}-4f1c`,
  createdAt: iso(30 * DAY),
  lastUsedAt: iso(60_000 * 60 * 30),
  lastClient: `${name} 4.0.11`,
  enabled: true,
  ...over,
});

const clients = [
  client("c1", "Sonarr"),
  client("c2", "Lidarr", {
    scope: "own_jobs_only",
    lastUsedAt: null,
    lastClient: "",
    enabled: false,
  }),
];

const sessions = [
  {
    id: "s1",
    device: "Firefox on macOS",
    ip: "10.0.4.21",
    createdAt: iso(DAY),
    lastSeenAt: iso(1000),
    current: true,
    remember: true,
  },
  {
    id: "s2",
    device: "Safari on iPhone",
    ip: "10.0.4.55",
    createdAt: iso(5 * DAY),
    lastSeenAt: iso(2 * DAY),
    current: false,
    remember: false,
  },
];

function routes(over: Record<string, unknown> = {}) {
  return {
    "GET /api/v1/auth/session": adminSession,
    "GET /api/v1/users": { users },
    "GET /api/v1/apikeys": { keys: [], clients },
    "GET /api/v1/auth/passkeys": {
      passkeys: [
        {
          id: "p1",
          name: "MacBook Pro",
          createdAt: iso(DAY),
          lastUsedAt: null,
        },
        { id: "p2", name: "iPhone", createdAt: iso(DAY), lastUsedAt: null },
      ],
    },
    "GET /api/v1/sessions": { sessions },
    "GET /api/v1/auth/idle-timeout": { idleTimeout: "1d" },
    ...over,
  };
}

function setup(over: Record<string, unknown> = {}) {
  const api = mockApi(routes(over));
  vi.stubGlobal("fetch", api.fetch);
  render(<UsersPane />);
  return api;
}

// The per-app keys live on the API access pane; render them alone here.
function KeysOnly() {
  const t = useToasts();
  return (
    <>
      <ClientKeysBox push={t.push} />
      {t.node}
    </>
  );
}

function setupKeys(over: Record<string, unknown> = {}) {
  const api = mockApi(routes(over));
  vi.stubGlobal("fetch", api.fetch);
  render(<KeysOnly />);
  return api;
}

const sent = (api: ReturnType<typeof mockApi>, method: string, path: string) =>
  JSON.parse(
    String(api.calls.find((c) => c.method === method && c.path === path)?.body),
  );

const refuse = (status: number, error: string) => () =>
  new Response(JSON.stringify({ error }), { status });

describe("Users: users", () => {
  it("lists the users with role, sign-in method and last activity", async () => {
    setup();
    const row = (await screen.findByText("lhams")).closest("tr")!;
    expect(within(row).getByText("Viewer")).toBeTruthy();
    expect(within(row).getByText("Password + TOTP")).toBeTruthy();
    expect(within(row).getByText("2 d ago")).toBeTruthy();
    const me = screen.getByText("pascal").closest("tr")!;
    expect(within(me).getByText("Passkey · 2 devices")).toBeTruthy();
    expect(within(me).getByText("Admin")).toBeTruthy();
  });

  it("invites a user with a role and an initial password", async () => {
    const api = setup({
      "POST /api/v1/users": () =>
        new Response(JSON.stringify({ id: 3 }), { status: 201 }),
    });
    await userEvent.click(
      await screen.findByRole("button", { name: "Invite user" }),
    );
    const dlg = screen.getByRole("dialog", { name: "Invite user" });
    await userEvent.type(within(dlg).getByLabelText("Username"), "kiosk");
    await userEvent.type(within(dlg).getByLabelText("Email"), "k@x.lan");
    await userEvent.type(
      within(dlg).getByLabelText("Initial password"),
      "long-enough-pw",
    );
    await userEvent.click(
      within(dlg).getByRole("button", { name: "Create user" }),
    );
    await waitFor(() =>
      expect(sent(api, "POST", "/api/v1/users")).toEqual({
        username: "kiosk",
        email: "k@x.lan",
        role: "viewer",
        password: "long-enough-pw",
      }),
    );
    expect(await screen.findByText("kiosk was invited")).toBeTruthy();
  });

  // Hiding the server's refusal would leave an admin guessing why Save did nothing.
  it("shows the server's refusal to demote the last admin", async () => {
    setup({
      "PATCH /api/v1/users/1": refuse(409, "the last admin cannot be demoted"),
    });
    await userEvent.click(
      await screen.findByRole("button", { name: "Edit pascal" }),
    );
    const dlg = screen.getByRole("dialog", { name: "Edit pascal" });
    await userEvent.selectOptions(within(dlg).getByLabelText("Role"), "viewer");
    await userEvent.click(within(dlg).getByRole("button", { name: "Save" }));
    expect((await within(dlg).findByRole("alert")).textContent).toBe(
      "the last admin cannot be demoted",
    );
  });

  it("edits only what changed and can reset two-factor", async () => {
    const api = setup({ "PATCH /api/v1/users/2": { id: 2 } });
    await userEvent.click(
      await screen.findByRole("button", { name: "Edit lhams" }),
    );
    const dlg = screen.getByRole("dialog", { name: "Edit lhams" });
    await userEvent.click(within(dlg).getByLabelText(/Reset two-factor/));
    await userEvent.click(within(dlg).getByRole("button", { name: "Save" }));
    await waitFor(() =>
      expect(sent(api, "PATCH", "/api/v1/users/2")).toEqual({
        resetTotp: true,
      }),
    );
  });

  it("asks before deleting and shows the last-admin refusal", async () => {
    const api = setup({
      "DELETE /api/v1/users/1": refuse(409, "the last admin cannot be deleted"),
    });
    await userEvent.click(
      await screen.findByRole("button", { name: "More for pascal" }),
    );
    await userEvent.click(
      screen.getByRole("menuitem", { name: "Delete user" }),
    );
    const dlg = screen.getByRole("dialog", { name: "Delete pascal?" });
    expect(api.calls.some((c) => c.method === "DELETE")).toBe(false);
    await userEvent.click(
      within(dlg).getByRole("button", { name: "Delete user" }),
    );
    expect((await within(dlg).findByRole("alert")).textContent).toBe(
      "the last admin cannot be deleted",
    );
  });
});

describe("Users: API keys per app", () => {
  it("lists a key per app with its scope and last use, and has no per-row copy", async () => {
    setupKeys();
    const row = (await screen.findByText("Sonarr")).closest("tr")!;
    expect(within(row).getByText("sonarr-4f1c…")).toBeTruthy();
    expect(
      within(row).getByText("Full: add, queue, history, remove"),
    ).toBeTruthy();
    expect(within(row).getByText(/Sonarr 4.0.11 · /)).toBeTruthy();
    const lidarr = screen.getByText("Lidarr").closest("tr")!;
    expect(within(lidarr).getByText("never used")).toBeTruthy();
    expect(
      (within(lidarr).getByLabelText("Enable Lidarr") as HTMLInputElement)
        .checked,
    ).toBe(false);
    // Only a hash is stored, so a key cannot be copied after it was made.
    expect(screen.queryByRole("button", { name: /Copy key/ })).toBeNull();
  });

  // A key that cannot be copied once is useless: it must be on screen exactly then.
  it("shows a new key once, with a copy button", async () => {
    const write = vi.fn(async () => undefined);
    Object.defineProperty(navigator, "clipboard", {
      value: { writeText: write },
      configurable: true,
    });
    const api = setupKeys({
      "POST /api/v1/apikeys": () =>
        new Response(
          JSON.stringify({
            ...client("c9", "Radarr"),
            key: "radarr-secret-key",
          }),
          { status: 201 },
        ),
    });
    await userEvent.click(
      await screen.findByRole("button", { name: "New key" }),
    );
    const dlg = screen.getByRole("dialog", { name: "New key" });
    await userEvent.type(within(dlg).getByLabelText("App"), "Radarr");
    await userEvent.selectOptions(
      within(dlg).getByLabelText("Can"),
      "add_only",
    );
    await userEvent.click(
      within(dlg).getByRole("button", { name: "Create key" }),
    );
    await waitFor(() =>
      expect(sent(api, "POST", "/api/v1/apikeys")).toEqual({
        name: "Radarr",
        scope: "add_only",
      }),
    );
    const shown = await screen.findByRole("dialog", { name: "Key for Radarr" });
    expect(
      (within(shown).getByLabelText("API key") as HTMLInputElement).value,
    ).toBe("radarr-secret-key");
    await userEvent.click(
      within(shown).getByRole("button", { name: "Copy key" }),
    );
    expect(write).toHaveBeenCalledWith("radarr-secret-key");
    await userEvent.click(within(shown).getByRole("button", { name: "Done" }));
    expect(screen.queryByDisplayValue("radarr-secret-key")).toBeNull();
  });

  it("rotates after a confirmation and shows the new key once", async () => {
    const api = setupKeys({
      "POST /api/v1/apikeys/c1/rotate": { ...clients[0], key: "rotated-key-1" },
    });
    await userEvent.click(
      await screen.findByRole("button", { name: "Rotate Sonarr" }),
    );
    const ask = screen.getByRole("dialog", {
      name: "Rotate the key for Sonarr?",
    });
    expect(api.calls.some((c) => c.path.endsWith("/rotate"))).toBe(false);
    await userEvent.click(
      within(ask).getByRole("button", { name: "Rotate key" }),
    );
    const shown = await screen.findByRole("dialog", {
      name: "New key for Sonarr",
    });
    expect(within(shown).getByDisplayValue("rotated-key-1")).toBeTruthy();
  });

  it("revokes only after a confirmation", async () => {
    const api = setupKeys({ "POST /api/v1/apikeys/c1/revoke": { ok: true } });
    await userEvent.click(
      await screen.findByRole("button", { name: "Revoke Sonarr" }),
    );
    expect(api.calls.some((c) => c.path.endsWith("/revoke"))).toBe(false);
    await userEvent.click(screen.getByRole("button", { name: "Revoke key" }));
    expect(
      await screen.findByText("The key for Sonarr was revoked"),
    ).toBeTruthy();
  });

  it("the On switch patches enabled", async () => {
    const api = setupKeys({
      "PATCH /api/v1/apikeys/c2": { ...clients[1], enabled: true },
    });
    await userEvent.click(await screen.findByLabelText("Enable Lidarr"));
    await waitFor(() =>
      expect(sent(api, "PATCH", "/api/v1/apikeys/c2")).toEqual({
        enabled: true,
      }),
    );
  });
});

describe("Users: your sign-in", () => {
  it("lists passkeys, the password age, and active sessions with the current one marked", async () => {
    setup();
    expect(await screen.findByText("MacBook Pro")).toBeTruthy();
    expect(screen.getByText("iPhone")).toBeTruthy();
    expect(screen.getByText(/Changed 41 days ago/)).toBeTruthy();
    const list = screen.getByRole("list", { name: "Active sessions" });
    const current = within(list).getByText("Firefox on macOS").closest("li")!;
    expect(within(current).getByText("Current")).toBeTruthy();
    expect(within(current).queryByRole("button")).toBeNull();
    const idle = screen.getByLabelText("Idle timeout") as HTMLSelectElement;
    await waitFor(() => expect(idle.disabled).toBe(false));
    expect(idle.value).toBe("1d");
    expect(Array.from(idle.options).map((o) => o.textContent)).toEqual([
      "1 day",
      "7 days",
      "30 days",
      "Never",
    ]);
  });

  it("saves the idle timeout an admin picks and shows the stored one", async () => {
    const api = setup({
      "GET /api/v1/auth/idle-timeout": { idleTimeout: "7d" },
      "PUT /api/v1/auth/idle-timeout": { idleTimeout: "never" },
    });
    const idle = (await screen.findByLabelText(
      "Idle timeout",
    )) as HTMLSelectElement;
    await waitFor(() => expect(idle.value).toBe("7d"));
    await userEvent.selectOptions(idle, "never");
    await waitFor(() =>
      expect(sent(api, "PUT", "/api/v1/auth/idle-timeout")).toEqual({
        idleTimeout: "never",
      }),
    );
    expect(await screen.findByText("Idle timeout saved")).toBeTruthy();
  });

  it("shows the idle timeout read-only to a viewer", async () => {
    setup({
      "GET /api/v1/auth/session": { ...adminSession, role: "viewer" },
      "GET /api/v1/auth/idle-timeout": { idleTimeout: "30d" },
    });
    const idle = (await screen.findByLabelText(
      "Idle timeout",
    )) as HTMLSelectElement;
    await waitFor(() => expect(idle.value).toBe("30d"));
    expect(idle.disabled).toBe(true);
  });

  it("signs another session out and removes a passkey", async () => {
    const api = setup({
      "DELETE /api/v1/sessions/s2": { ok: true },
      "DELETE /api/v1/auth/passkeys/p2": { ok: true },
    });
    await userEvent.click(
      await screen.findByRole("button", { name: "Sign out Safari on iPhone" }),
    );
    await waitFor(() =>
      expect(
        api.calls.some((c) => c.method === "DELETE" && c.path.endsWith("/s2")),
      ).toBe(true),
    );
    await userEvent.click(
      screen.getByRole("button", { name: "Remove passkey iPhone" }),
    );
    // Removing a way to sign in asks for the password again.
    const dlg = screen.getByRole("dialog", {
      name: "Remove the passkey iPhone?",
    });
    expect(api.calls.some((c) => c.path.endsWith("/p2"))).toBe(false);
    await userEvent.type(
      within(dlg).getByLabelText("Current password"),
      "my-password",
    );
    await userEvent.click(
      within(dlg).getByRole("button", { name: "Remove passkey" }),
    );
    await waitFor(() =>
      expect(sent(api, "DELETE", "/api/v1/auth/passkeys/p2")).toEqual({
        password: "my-password",
      }),
    );
  });

  it("asks for the password before adding a passkey, and the code when two-factor is on", async () => {
    const api = setup({
      "GET /api/v1/auth/session": { ...adminSession, totp: true },
      "POST /api/v1/auth/passkeys/register/begin": { error: "stop here" },
    });
    await userEvent.click(
      await screen.findByRole("button", { name: "Add passkey" }),
    );
    const dlg = screen.getByRole("dialog", { name: "Add a passkey" });
    const create = within(dlg).getByRole("button", { name: "Create passkey" });
    expect((create as HTMLButtonElement).disabled).toBe(true);
    await userEvent.type(
      within(dlg).getByLabelText("Current password"),
      "my-password",
    );
    expect((create as HTMLButtonElement).disabled).toBe(true);
    await userEvent.type(
      within(dlg).getByLabelText("Two-factor code"),
      "123456",
    );
    await userEvent.click(create);
    await waitFor(() =>
      expect(sent(api, "POST", "/api/v1/auth/passkeys/register/begin")).toEqual(
        { password: "my-password", totp: "123456" },
      ),
    );
  });

  it("changes the password with the current one", async () => {
    const api = setup({ "POST /api/v1/auth/password": { ok: true } });
    await userEvent.click(
      await screen.findByRole("button", { name: "Change" }),
    );
    const dlg = screen.getByRole("dialog", { name: "Change password" });
    await userEvent.type(
      within(dlg).getByLabelText("Current password"),
      "old-pw-1234",
    );
    await userEvent.type(
      within(dlg).getByLabelText("New password"),
      "new-pw-12345",
    );
    await userEvent.type(
      within(dlg).getByLabelText("Confirm new password"),
      "new-pw-12345",
    );
    await userEvent.click(
      within(dlg).getByRole("button", { name: "Change password" }),
    );
    await waitFor(() =>
      expect(sent(api, "POST", "/api/v1/auth/password")).toEqual({
        currentPassword: "old-pw-1234",
        newPassword: "new-pw-12345",
      }),
    );
  });

  // Recovery codes are shown once: the flow must end on them and never reuse them.
  it("turns two-factor on: secret, confirm code, then the recovery codes once", async () => {
    const codes = Array.from({ length: 10 }, (_, i) => `rc-${i}-aaaa`);
    const api = setup({
      "POST /api/v1/auth/totp/enrol": {
        secret: "JBSWY3DPEHPK3PXP",
        otpauthUrl: "otpauth://totp/gonzbd:pascal?secret=JBSWY3DPEHPK3PXP",
      },
      "POST /api/v1/auth/totp/confirm": { recoveryCodes: codes },
    });
    await userEvent.click(
      await screen.findByRole("switch", { name: "Two-factor" }),
    );
    const dlg = screen.getByRole("dialog", { name: "Turn on two-factor" });
    await userEvent.type(
      within(dlg).getByLabelText("Current password"),
      "my-password",
    );
    await userEvent.click(within(dlg).getByRole("button", { name: "Start" }));
    expect(
      await within(dlg).findByDisplayValue("JBSWY3DPEHPK3PXP"),
    ).toBeTruthy();
    await userEvent.type(
      within(dlg).getByLabelText("Code from the app"),
      "123456",
    );
    await userEvent.click(
      within(dlg).getByRole("button", { name: "Confirm code" }),
    );
    const saved = await screen.findByRole("dialog", {
      name: "Save your recovery codes",
    });
    expect(within(saved).getAllByRole("listitem")).toHaveLength(10);
    expect(sent(api, "POST", "/api/v1/auth/totp/enrol")).toEqual({
      password: "my-password",
    });
    expect(sent(api, "POST", "/api/v1/auth/totp/confirm")).toEqual({
      code: "123456",
    });
    await userEvent.click(
      within(saved).getByRole("button", { name: "I saved them" }),
    );
    expect(screen.queryByText("rc-0-aaaa")).toBeNull();
  });

  it("turning two-factor off asks for the password", async () => {
    const api = setup({
      "GET /api/v1/auth/session": { ...adminSession, totp: true },
      "POST /api/v1/auth/totp/disable": { ok: true },
    });
    const sw = await screen.findByRole("switch", { name: "Two-factor" });
    await waitFor(() => expect((sw as HTMLInputElement).checked).toBe(true));
    await userEvent.click(sw);
    const dlg = screen.getByRole("dialog", { name: "Turn off two-factor?" });
    await userEvent.type(within(dlg).getByLabelText("Password"), "my-password");
    await userEvent.click(
      within(dlg).getByRole("button", { name: "Turn off" }),
    );
    await waitFor(() =>
      expect(sent(api, "POST", "/api/v1/auth/totp/disable")).toEqual({
        password: "my-password",
      }),
    );
  });

  it("disables Add passkey with a hint when the server has no public URL", async () => {
    setup({
      "GET /api/v1/auth/session": { ...adminSession, passkeysAvailable: false },
      "GET /api/v1/auth/passkeys": { passkeys: [] },
    });
    expect(
      (
        (await screen.findByRole("button", {
          name: "Add passkey",
        })) as HTMLButtonElement
      ).disabled,
    ).toBe(true);
    expect(screen.getByText(/GONZBD_PUBLIC_URL/)).toBeTruthy();
  });
});

describe("Users: a viewer", () => {
  // The lists answer 403 to a viewer; asking for them would only show errors.
  it("sees only their own sign-in and sessions", async () => {
    const api = setup({
      "GET /api/v1/auth/session": { ...adminSession, role: "viewer" },
      "GET /api/v1/users": refuse(403, "forbidden"),
      "GET /api/v1/apikeys": refuse(403, "forbidden"),
    });
    expect(await screen.findByText("Your sign-in")).toBeTruthy();
    expect(await screen.findByText("Active sessions")).toBeTruthy();
    expect(screen.queryByText("API keys per app")).toBeNull();
    expect(screen.queryByRole("button", { name: "Invite user" })).toBeNull();
    expect(api.calls.some((c) => c.path === "/api/v1/users")).toBe(false);
    expect(api.calls.some((c) => c.path === "/api/v1/apikeys")).toBe(false);
  });

  it("does not crash when the lists are refused", async () => {
    setup({
      "GET /api/v1/auth/session": refuse(500, "boom"),
      "GET /api/v1/users": refuse(403, "forbidden"),
      "GET /api/v1/apikeys": refuse(403, "forbidden"),
    });
    expect(
      (await screen.findAllByText(/Could not load/)).length,
    ).toBeGreaterThan(0);
    expect(screen.getByText("Your sign-in")).toBeTruthy();
  });
});

describe("Users: wording", () => {
  it("words times and sign-in methods as the artboard does", () => {
    const now = new Date("2026-12-13T15:00:00");
    expect(ago(null)).toBe("never");
    expect(ago("2026-12-13T14:59:30", now)).toBe("now");
    expect(ago("2026-12-11T10:00:00", now)).toBe("2 d ago");
    expect(ago("2026-12-12T20:00:00", now)).toBe("yesterday");
    expect(signInLabel({ passkeys: 1, totp: false })).toBe(
      "Passkey · 1 device",
    );
    expect(signInLabel({ passkeys: 0, totp: false })).toBe("Password");
    expect(changedLabel("2026-11-02T10:00:00", now)).toBe(
      "Changed 41 days ago",
    );
    expect(changedLabel("", now)).toBe("Never changed");
  });
});

const kiosk = {
  id: 3,
  username: "Kiosk",
  email: "",
  role: "viewer",
  totp: false,
  passkeys: 0,
  createdAt: iso(30 * DAY),
  lastSeenAt: iso(3 * 3_600_000),
  tokenOnly: true,
  hasToken: true,
  lastSignInAt: iso(3 * 3_600_000),
};

describe("Users: token-only kiosk", () => {
  const withKiosk = { "GET /api/v1/users": { users: [...users, kiosk] } };

  it("lists a kiosk as Token only with its last sign-in time", async () => {
    setup(withKiosk);
    const row = (await screen.findByText("Kiosk")).closest("tr")!;
    expect(within(row).getByText("Viewer")).toBeTruthy();
    expect(within(row).getByText("Token only")).toBeTruthy();
    expect(
      within(row).getByText(/^\d\d:\d\d$|^\d+ min ago$|^yesterday$/),
    ).toBeTruthy();
    expect(signInLabel({ passkeys: 0, totp: false, tokenOnly: true })).toBe(
      "Token only",
    );
  });

  // The token cannot be shown again, so it must be on screen once, as a link.
  it("creates a kiosk without a password and shows its link once", async () => {
    const write = vi.fn(async () => undefined);
    Object.defineProperty(navigator, "clipboard", {
      value: { writeText: write },
      configurable: true,
    });
    const api = setup({
      ...withKiosk,
      "POST /api/v1/users": () =>
        new Response(
          JSON.stringify({
            ...kiosk,
            id: 4,
            username: "Lobby",
            token: "4.secret",
            signInPath: "/login?token=4.secret",
          }),
          { status: 201 },
        ),
    });
    await userEvent.click(
      await screen.findByRole("button", { name: "Invite user" }),
    );
    const dlg = screen.getByRole("dialog", { name: "Invite user" });
    await userEvent.type(within(dlg).getByLabelText("Username"), "Lobby");
    await userEvent.selectOptions(
      within(dlg).getByLabelText("Sign-in"),
      "token",
    );
    // No password field, and the role is fixed to viewer.
    expect(within(dlg).queryByLabelText("Initial password")).toBeNull();
    expect(
      (within(dlg).getByLabelText("Role") as HTMLSelectElement).disabled,
    ).toBe(true);
    await userEvent.click(
      within(dlg).getByRole("button", { name: "Create kiosk" }),
    );
    await waitFor(() =>
      expect(sent(api, "POST", "/api/v1/users")).toEqual({
        username: "Lobby",
        role: "viewer",
        signIn: "token",
      }),
    );
    const shown = await screen.findByRole("dialog", {
      name: "Sign-in link for Lobby",
    });
    const link = within(shown).getByLabelText(
      "Sign-in link",
    ) as HTMLInputElement;
    expect(link.value).toMatch(/\/login\?token=4\.secret$/);
    await userEvent.click(
      within(shown).getByRole("button", { name: "Copy link" }),
    );
    expect(write).toHaveBeenCalledWith(link.value);
    await userEvent.click(within(shown).getByRole("button", { name: "Done" }));
    expect(screen.queryByDisplayValue(/4\.secret/)).toBeNull();
  });

  it("rotates a token after confirming and shows the new link once", async () => {
    const api = setup({
      ...withKiosk,
      "POST /api/v1/users/3/token": {
        ...kiosk,
        token: "3.fresh",
        signInPath: "/login?token=3.fresh",
      },
    });
    await userEvent.click(
      await screen.findByRole("button", { name: "More for Kiosk" }),
    );
    await userEvent.click(
      screen.getByRole("menuitem", { name: "Rotate token" }),
    );
    const dlg = screen.getByRole("dialog", {
      name: "Rotate the token of Kiosk?",
    });
    expect(api.calls.some((c) => c.path === "/api/v1/users/3/token")).toBe(
      false,
    );
    await userEvent.click(
      within(dlg).getByRole("button", { name: "Rotate token" }),
    );
    const shown = await screen.findByRole("dialog", {
      name: "New sign-in link for Kiosk",
    });
    expect(
      (within(shown).getByLabelText("Sign-in link") as HTMLInputElement).value,
    ).toMatch(/token=3\.fresh$/);
  });

  it("revokes a token after confirming", async () => {
    const api = setup({
      ...withKiosk,
      "DELETE /api/v1/users/3/token": { ...kiosk, hasToken: false },
    });
    await userEvent.click(
      await screen.findByRole("button", { name: "More for Kiosk" }),
    );
    await userEvent.click(
      screen.getByRole("menuitem", { name: "Revoke token" }),
    );
    const dlg = screen.getByRole("dialog", {
      name: "Revoke the token of Kiosk?",
    });
    await userEvent.click(
      within(dlg).getByRole("button", { name: "Revoke token" }),
    );
    await waitFor(() =>
      expect(
        api.calls.some(
          (c) => c.method === "DELETE" && c.path === "/api/v1/users/3/token",
        ),
      ).toBe(true),
    );
  });

  // A kiosk never becomes an admin and has no password to reset.
  it("keeps a kiosk a viewer and offers no password", async () => {
    setup(withKiosk);
    await userEvent.click(
      await screen.findByRole("button", { name: "Edit Kiosk" }),
    );
    const dlg = screen.getByRole("dialog", { name: "Edit Kiosk" });
    expect(
      (within(dlg).getByLabelText("Role") as HTMLSelectElement).disabled,
    ).toBe(true);
    expect(within(dlg).queryByLabelText("Reset password")).toBeNull();
  });
});
