import { afterEach, describe, expect, it, vi } from "vitest";
import { cleanup, render, screen, waitFor } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { mockApi } from "../test/helpers.ts";
import { LoginPage } from "./Login.tsx";
import { b64urlToBuffer, bufferToB64url } from "./webauthn.ts";

afterEach(() => {
  cleanup();
  vi.unstubAllGlobals();
});

const ok = {
  authenticated: true,
  setupRequired: false,
  username: "pascal",
  csrfToken: "tok",
  role: "admin",
};
const bytes = (...n: number[]) => new Uint8Array(n).buffer;
const refused = (body: object) =>
  new Response(JSON.stringify(body), { status: 401 });

function setup(
  routes: Record<string, unknown>,
  session: { passkeysAvailable?: boolean } = {},
) {
  const api = mockApi(routes);
  vi.stubGlobal("fetch", api.fetch);
  const onDone = vi.fn();
  render(<LoginPage onDone={onDone} session={session} />);
  return { api, onDone };
}

const bodyOf = (api: ReturnType<typeof mockApi>, path: string) =>
  JSON.parse(String(api.calls.find((c) => c.path === path)?.body));

describe("sign-in page", () => {
  // A form that drops the remember choice would sign everyone out after a session.
  it("signs in with a password and sends the remember choice", async () => {
    const { api, onDone } = setup({ "POST /api/v1/auth/login": ok });
    await userEvent.type(screen.getByLabelText("Username"), " pascal ");
    await userEvent.type(screen.getByLabelText("Password"), "hunter2hunter2");
    await userEvent.click(
      screen.getByLabelText("Keep me signed in on this device for 30 days"),
    );
    await userEvent.click(screen.getByRole("button", { name: "Sign in" }));
    await waitFor(() => expect(onDone).toHaveBeenCalledWith(ok));
    expect(bodyOf(api, "/api/v1/auth/login")).toEqual({
      username: "pascal",
      password: "hunter2hunter2",
      remember: true,
    });
    expect(
      screen.getByText("Forgot it? Run", { exact: false }).textContent,
    ).toBe("Forgot it? Run gonzbd reset-password in the container.");
  });

  // Offering a passkey the server cannot verify would be a dead button.
  it("shows the passkey button only when the server offers passkeys", () => {
    setup({});
    expect(screen.queryByRole("button", { name: /passkey/ })).toBeNull();
    cleanup();
    setup({}, { passkeysAvailable: true });
    expect(
      screen.getByRole("button", { name: "Sign in with a passkey" }),
    ).toBeTruthy();
    expect(screen.getByText("or with a password")).toBeTruthy();
  });

  it("shows a wrong password without leaving the page", async () => {
    const { onDone } = setup({
      "POST /api/v1/auth/login": () =>
        refused({ error: "invalid username or password" }),
    });
    await userEvent.type(screen.getByLabelText("Username"), "pascal");
    await userEvent.type(screen.getByLabelText("Password"), "nope");
    await userEvent.click(screen.getByRole("button", { name: "Sign in" }));
    expect((await screen.findByRole("alert")).textContent).toBe(
      "invalid username or password",
    );
    expect(onDone).not.toHaveBeenCalled();
  });

  // The password was right but no code was sent: the page must ask for it, then resend everything.
  it("asks for the two-factor code after a right password and sends it", async () => {
    let calls = 0;
    const { api, onDone } = setup({
      "POST /api/v1/auth/login": () =>
        ++calls === 1
          ? refused({ error: "two-factor code required", totpRequired: true })
          : ok,
    });
    await userEvent.type(screen.getByLabelText("Username"), "pascal");
    await userEvent.type(screen.getByLabelText("Password"), "pw-long-enough");
    await userEvent.click(screen.getByRole("button", { name: "Sign in" }));
    const code = await screen.findByLabelText("Two-factor code");
    expect(screen.queryByLabelText("Password")).toBeNull();
    await userEvent.type(code, "123456");
    await userEvent.click(screen.getByRole("button", { name: "Verify" }));
    await waitFor(() => expect(onDone).toHaveBeenCalled());
    const posts = api.calls.filter((c) => c.path === "/api/v1/auth/login");
    expect(JSON.parse(String(posts[1]!.body))).toMatchObject({
      username: "pascal",
      password: "pw-long-enough",
      totp: "123456",
    });
  });

  it("offers a recovery code instead of the authenticator code", async () => {
    let calls = 0;
    const { api } = setup({
      "POST /api/v1/auth/login": () =>
        ++calls === 1 ? refused({ error: "x", totpRequired: true }) : ok,
    });
    await userEvent.type(screen.getByLabelText("Username"), "pascal");
    await userEvent.type(screen.getByLabelText("Password"), "pw-long-enough");
    await userEvent.click(screen.getByRole("button", { name: "Sign in" }));
    await userEvent.click(
      await screen.findByRole("button", { name: "Use a recovery code" }),
    );
    await userEvent.type(screen.getByLabelText("Recovery code"), "abcd-efgh");
    await userEvent.click(screen.getByRole("button", { name: "Verify" }));
    await waitFor(() => expect(calls).toBe(2));
    const second = JSON.parse(String(api.calls[1]!.body));
    expect(second.recoveryCode).toBe("abcd-efgh");
    expect(second.totp).toBeUndefined();
  });

  // The server speaks base64url; the browser wants buffers. A slip here fails every passkey sign-in.
  it("runs the passkey ceremony with buffers and answers in base64url", async () => {
    const get = vi.fn(async (opts: CredentialRequestOptions) => {
      const pk = opts.publicKey!;
      expect(new Uint8Array(pk.challenge as ArrayBuffer)).toEqual(
        new Uint8Array([251, 255, 254]),
      );
      return {
        id: "cred-1",
        type: "public-key",
        rawId: bytes(1, 2, 3),
        response: {
          clientDataJSON: bytes(251, 255),
          authenticatorData: bytes(4),
          signature: bytes(5, 6),
          userHandle: null,
        },
      };
    });
    vi.stubGlobal("PublicKeyCredential", class {});
    Object.defineProperty(navigator, "credentials", {
      value: { get },
      configurable: true,
    });
    const { api, onDone } = setup(
      {
        "POST /api/v1/auth/passkeys/login/begin": {
          publicKey: {
            challenge: "-__-",
            rpId: "nas.lan",
            allowCredentials: [],
          },
        },
        "POST /api/v1/auth/passkeys/login/finish": ok,
      },
      { passkeysAvailable: true },
    );
    await userEvent.click(
      screen.getByRole("button", { name: "Sign in with a passkey" }),
    );
    await waitFor(() => expect(onDone).toHaveBeenCalledWith(ok));
    expect(bodyOf(api, "/api/v1/auth/passkeys/login/finish")).toEqual({
      id: "cred-1",
      rawId: "AQID",
      type: "public-key",
      response: {
        clientDataJSON: "-_8",
        authenticatorData: "BA",
        signature: "BQY",
        userHandle: "",
      },
      remember: false,
    });
  });

  it("converts base64url both ways", () => {
    expect(bufferToB64url(b64urlToBuffer("-__-"))).toBe("-__-");
    expect(new Uint8Array(b64urlToBuffer("AQID"))).toEqual(
      new Uint8Array([1, 2, 3]),
    );
  });
});
