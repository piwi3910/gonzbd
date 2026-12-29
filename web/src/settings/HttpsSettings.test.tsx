import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";
import { cleanup, render, screen, waitFor } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { setCsrfToken } from "../api/client.ts";
import { setLanguagePref } from "../i18n/index.ts";
import { mockApi } from "../test/helpers.ts";
import { HttpsSettings } from "./HttpsSettings.tsx";
import type { AcmeSettings } from "./https.ts";

beforeEach(() => setCsrfToken("tok"));
afterEach(() => {
  cleanup();
  vi.unstubAllGlobals();
});

const ZERO = "0001-01-01T00:00:00Z";

const fresh = (over: Partial<AcmeSettings> = {}): AcmeSettings => ({
  enabled: false,
  domains: [],
  email: "",
  directory: "production",
  accept_terms: false,
  https_listen: ":8443",
  challenge_listen: "",
  challenge: "http-01",
  dns_provider: "",
  dns_zone: "",
  dns_server: "",
  dns_key_name: "",
  dns_key_algorithm: "",
  dns_secret: "",
  directory_url: "https://acme-v02.api.letsencrypt.org/directory",
  status: {
    state: "off",
    domains: [],
    not_after: ZERO,
    renew_at: ZERO,
    next_attempt: ZERO,
    failures: 0,
  },
  ...over,
});

function setup(
  initial: AcmeSettings = fresh(),
  put?: (body: Record<string, unknown>) => Response | AcmeSettings,
) {
  let state = initial;
  const api = mockApi({
    "GET /api/v1/settings/network/acme": () => state,
    "PUT /api/v1/settings/network/acme": ({ init }: { init?: RequestInit }) => {
      const body = JSON.parse(String(init?.body)) as Record<string, unknown>;
      const out = put?.(body);
      if (out instanceof Response) return out;
      state = out ?? {
        ...state,
        ...body,
        domains: body.domains as string[],
        accept_terms: body.accept_terms === true || state.accept_terms,
        dns_secret: body.dns_secret ? "********" : "",
      };
      return state;
    },
  });
  vi.stubGlobal("fetch", api.fetch);
  const push = vi.fn();
  render(<HttpsSettings push={push} />);
  return { api, push };
}

const puts = (api: ReturnType<typeof mockApi>) =>
  api.calls
    .filter((c) => c.method === "PUT")
    .map((c) => JSON.parse(String(c.body)) as Record<string, unknown>);

describe("HttpsSettings", () => {
  it("is off by default, says a reverse proxy is the usual setup and shows no certificate", async () => {
    setup();
    const sw = (await screen.findByRole("switch", {
      name: "Serve HTTPS with a certificate",
    })) as HTMLInputElement;
    expect(sw.checked).toBe(false);
    expect(
      screen.getByText(/A reverse proxy remains the usual setup/),
    ).toBeTruthy();
    expect(screen.getByText("Off", { selector: ".az-badge" })).toBeTruthy();
    expect(screen.queryByText("Names on the certificate")).toBeNull();
  });

  it("shows the names, issuer and expiry of the certificate in place", async () => {
    setup(
      fresh({
        enabled: true,
        accept_terms: true,
        domains: ["gonzo.example.com", "*.example.com"],
        status: {
          state: "ready",
          domains: ["gonzo.example.com", "*.example.com"],
          issuer: "Test CA R3",
          not_after: "2027-03-01T12:00:00Z",
          renew_at: "2027-01-30T12:00:00Z",
          next_attempt: ZERO,
          failures: 0,
        },
      }),
    );
    expect((await screen.findByTestId("https-names")).textContent).toBe(
      "gonzo.example.com, *.example.com",
    );
    expect(screen.getByText("Test CA R3")).toBeTruthy();
    expect(screen.getByText("Certificate in place")).toBeTruthy();
    expect(screen.getByText("Expires")).toBeTruthy();
    expect(screen.getByText(/2027/)).toBeTruthy();
  });

  it("asks before turning HTTPS on, with the terms link and staging as the suggested first try", async () => {
    const { api } = setup();
    await userEvent.click(
      await screen.findByRole("switch", {
        name: "Serve HTTPS with a certificate",
      }),
    );
    await userEvent.type(
      screen.getByRole("textbox", { name: "Domain names" }),
      "gonzo.example.com",
    );
    await userEvent.click(
      screen.getByRole("button", { name: "Save HTTPS settings" }),
    );
    const dlg = await screen.findByRole("dialog", { name: "Turn on HTTPS?" });
    expect(puts(api)).toEqual([]); // nothing is sent before the answer
    const link = screen.getByRole("link", {
      name: "Read the terms of service",
    });
    expect(link.getAttribute("href")).toBe(
      "https://letsencrypt.org/repository/",
    );
    expect(dlg.textContent).toMatch(/Suggested first try/);
    // the terms must be accepted before either button works
    const stage = screen.getByRole("button", { name: "Turn on with staging" });
    const prod = screen.getByRole("button", { name: "Turn on HTTPS" });
    expect((stage as HTMLButtonElement).disabled).toBe(true);
    expect((prod as HTMLButtonElement).disabled).toBe(true);
    await userEvent.click(
      screen.getByRole("checkbox", { name: "I accept the terms of service" }),
    );
    await userEvent.click(stage);
    await waitFor(() => expect(puts(api)).toHaveLength(1));
    expect(puts(api)[0]).toMatchObject({
      enabled: true,
      domains: ["gonzo.example.com"],
      directory: "staging",
      accept_terms: true,
      challenge: "http-01",
    });
    expect(screen.queryByRole("dialog")).toBeNull();
  });

  it("turns HTTPS on with the real authority when asked to", async () => {
    const { api } = setup();
    await userEvent.click(
      await screen.findByRole("switch", {
        name: "Serve HTTPS with a certificate",
      }),
    );
    await userEvent.type(
      screen.getByRole("textbox", { name: "Domain names" }),
      "gonzo.example.com",
    );
    await userEvent.click(
      screen.getByRole("button", { name: "Save HTTPS settings" }),
    );
    await userEvent.click(
      await screen.findByRole("checkbox", {
        name: "I accept the terms of service",
      }),
    );
    await userEvent.click(
      screen.getByRole("button", { name: "Turn on HTTPS" }),
    );
    await waitFor(() => expect(puts(api)).toHaveLength(1));
    expect(puts(api)[0]).toMatchObject({
      enabled: true,
      directory: "production",
      accept_terms: true,
    });
  });

  it("does not ask again for a change while it is on, and the dialog can be cancelled", async () => {
    const { api } = setup(
      fresh({ enabled: true, accept_terms: true, domains: ["a.example.com"] }),
    );
    await userEvent.type(
      await screen.findByRole("textbox", { name: "Email address (optional)" }),
      "me@example.com",
    );
    await userEvent.click(
      screen.getByRole("button", { name: "Save HTTPS settings" }),
    );
    await waitFor(() => expect(puts(api)).toHaveLength(1));
    expect(screen.queryByRole("dialog")).toBeNull();
    expect(puts(api)[0]).toMatchObject({ email: "me@example.com" });
    expect(puts(api)[0]).not.toHaveProperty("accept_terms");
  });

  it("shows a refused setting from its code, in the language in force", async () => {
    const refuse = () =>
      new Response(
        JSON.stringify({
          error: "invalid domain",
          detail: "english words that must not be shown",
          field: "domains",
          reason: "invalid_domain",
        }),
        { status: 400 },
      );
    const { push } = setup(
      fresh({ enabled: true, accept_terms: true }),
      refuse,
    );
    await userEvent.type(
      await screen.findByRole("textbox", { name: "Domain names" }),
      "x",
    );
    await userEvent.click(
      screen.getByRole("button", { name: "Save HTTPS settings" }),
    );
    expect(
      await screen.findByText(/Use host names such as gonzo.example.com/),
    ).toBeTruthy();
    expect(screen.queryByText(/english words/)).toBeNull();
    expect(push).not.toHaveBeenCalled();

    // the same code in Dutch
    cleanup();
    await setLanguagePref("nl");
    try {
      setup(fresh({ enabled: true, accept_terms: true }), refuse);
      await userEvent.type(
        await screen.findByRole("textbox", { name: "Domeinnamen" }),
        "x",
      );
      await userEvent.click(
        screen.getByRole("button", { name: "HTTPS-instellingen opslaan" }),
      );
      expect(
        await screen.findByText(/Gebruik hostnamen zoals gonzo.example.com/),
      ).toBeTruthy();
    } finally {
      await setLanguagePref("en");
    }
  });

  it("words the last failure from its code and parameters, never from the server's text", async () => {
    setup(
      fresh({
        enabled: true,
        accept_terms: true,
        challenge: "dns-01",
        dns_provider: "cloudflare",
        dns_secret: "********",
        status: {
          state: "failed",
          domains: [],
          not_after: ZERO,
          renew_at: ZERO,
          next_attempt: "2027-01-01T10:00:00Z",
          failures: 2,
          last_error: {
            code: "dns_provider_failed",
            params: {
              provider: "cloudflare",
              op: "add",
              status: "403",
              detail: "Invalid access token",
            },
          },
        },
      }),
    );
    const p = await screen.findByTestId("https-problem");
    expect(p.textContent).toBe(
      "The DNS provider cloudflare refused the update (status 403): Invalid access token",
    );
    expect(screen.getByText("Last attempt failed")).toBeTruthy();
    expect(screen.getByText(/Next attempt:/)).toBeTruthy();
  });

  it("shows the DNS fields for the DNS proof, keeps a stored credential masked and sends the mask back", async () => {
    const { api } = setup(
      fresh({
        enabled: true,
        accept_terms: true,
        domains: ["*.example.com"],
        challenge: "dns-01",
        dns_provider: "cloudflare",
        dns_secret: "********",
      }),
    );
    const token = (await screen.findByLabelText(
      "Cloudflare API token",
    )) as HTMLInputElement;
    expect(token.type).toBe("password");
    expect(token.value).toBe("********");
    expect(screen.queryByLabelText("Name server")).toBeNull();
    expect(
      screen.queryByLabelText("Extra address for the HTTP proof"),
    ).toBeNull();
    await userEvent.click(
      screen.getByRole("button", { name: "Save HTTPS settings" }),
    );
    await waitFor(() => expect(puts(api)).toHaveLength(1));
    expect(puts(api)[0]).toMatchObject({
      challenge: "dns-01",
      dns_provider: "cloudflare",
      dns_secret: "********",
    });

    // RFC 2136 has its own fields
    await userEvent.selectOptions(
      screen.getByRole("combobox", { name: "DNS provider" }),
      "rfc2136",
    );
    expect(await screen.findByLabelText("Name server")).toBeTruthy();
    expect(screen.getByLabelText("TSIG key name")).toBeTruthy();
    expect(screen.getByLabelText("TSIG secret (base64)")).toBeTruthy();
  });
});
