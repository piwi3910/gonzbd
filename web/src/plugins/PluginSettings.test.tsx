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
import { Settings } from "../settings/Settings.tsx";
import { baseRoutes } from "../settings/testFixtures.ts";
import { mockApi } from "../test/helpers.ts";
import { setCatalogueForTest } from "../i18n/index.ts";
import { en } from "../i18n/en/index.ts";
import type { PluginInfo, PluginSettingsView } from "./model.ts";
import { resetPlugins } from "./store.ts";

const plugin: PluginInfo = {
  id: "chatty",
  name: "Chatty",
  version: "1.0.0",
  description: "Posts finished jobs to a chat.",
  kind: "js",
  capabilities: ["kv", "events"],
  state: "enabled",
  enabled: true,
  settings: {
    fields: [
      {
        key: "webhook",
        type: "text",
        label: { en: "Webhook address", nl: "Webhookadres" },
        help: {
          en: "Where the message goes.",
          nl: "Waar het bericht heen gaat.",
        },
        required: true,
        pattern: "https://.+",
      },
      {
        key: "token",
        type: "secret",
        label: { en: "Token" },
        help: { en: "Sent as the bearer token." },
      },
      {
        key: "retries",
        type: "number",
        label: { en: "Retries" },
        integer: true,
        min: 0,
        max: 5,
        default: 2,
      },
      { key: "loud", type: "boolean", label: { en: "Loud" } },
      {
        key: "mode",
        type: "select",
        label: { en: "Mode", nl: "Modus" },
        options: [
          { value: "short", label: { en: "Short", nl: "Kort" } },
          { value: "long", label: { en: "Long", nl: "Lang" } },
        ],
      },
      { key: "tags", type: "list", label: { en: "Tags" }, max_items: 3 },
    ],
  },
};

let view: PluginSettingsView;
let api: ReturnType<typeof mockApi>;

function serve(list: PluginInfo[] = [plugin]) {
  api = mockApi({
    ...baseRoutes(),
    "GET /api/v1/plugins": { plugins: list },
    "GET /api/v1/plugins/chatty/settings": () => view,
    "PUT /api/v1/plugins/chatty/settings": ({
      init,
    }: {
      init?: RequestInit;
    }) => {
      const body = JSON.parse(String(init?.body)) as {
        values: Record<string, unknown>;
      };
      if (body.values.retries === 4)
        return new Response(
          JSON.stringify({
            error: "invalid setting",
            detail: "must be at most 3",
            field: "retries",
          }),
          { status: 400 },
        );
      const next = { ...view.values };
      const secrets = new Set(view.secrets_set);
      for (const [k, v] of Object.entries(body.values)) {
        if (k === "token") {
          if (v === null) secrets.delete(k);
          else secrets.add(k);
        } else next[k] = v;
      }
      view = { values: next, secrets_set: [...secrets] };
      return view;
    },
  });
  vi.stubGlobal("fetch", api.fetch);
}

const puts = () => api.calls.filter((c) => c.method === "PUT");

beforeEach(() => {
  setCsrfToken("tok");
  resetPlugins();
  view = {
    values: { webhook: "https://chat.example/hook", retries: 2, loud: false },
    secrets_set: ["token"],
  };
  serve();
});
afterEach(() => {
  cleanup();
  vi.unstubAllGlobals();
  setCatalogueForTest("en", en);
});

describe("Plugin settings", () => {
  it("lists one pane per plugin in a Plugin settings group of the settings navigation", async () => {
    serve([
      plugin,
      { ...plugin, id: "quiet", name: "Quiet", settings: undefined },
      {
        ...plugin,
        id: "second",
        name: "Second",
        state: "disabled",
        enabled: false,
      },
    ]);
    render(<Settings route="settings" param="general" />);
    const nav = await screen.findByRole("navigation", { name: /settings/i });
    await within(nav).findByRole("button", { name: /Chatty/ });
    expect(within(nav).getByText("Plugin settings")).toBeTruthy();
    expect(within(nav).getByRole("button", { name: /Second/ })).toBeTruthy();
    // A plugin without a form has no pane.
    expect(within(nav).queryByRole("button", { name: /Quiet/ })).toBeNull();
  });

  it("draws the form with gonzbd's own controls and saves the changed fields", async () => {
    const user = userEvent.setup();
    render(<Settings route="settings" param="plugin.chatty" />);
    const webhook = await screen.findByRole("textbox", {
      name: /Webhook address/,
    });
    expect((webhook as HTMLInputElement).value).toBe(
      "https://chat.example/hook",
    );
    expect(screen.getByText("Where the message goes.")).toBeTruthy();
    // The secret is not shown: the field says a value is saved.
    const token = screen.getByLabelText("Token") as HTMLInputElement;
    expect(token.type).toBe("password");
    expect(token.value).toBe("");
    expect(token.placeholder).toMatch(/saved/i);
    expect(
      (screen.getByRole("spinbutton", { name: "Retries" }) as HTMLInputElement)
        .value,
    ).toBe("2");

    await user.clear(webhook);
    await user.type(webhook, "https://chat.example/new");
    await user.click(screen.getByRole("switch", { name: "Loud" }));
    await user.selectOptions(
      screen.getByRole("combobox", { name: "Mode" }),
      "long",
    );
    await user.type(screen.getByRole("textbox", { name: "Tags" }), "a{Enter}b");
    await user.click(screen.getByRole("button", { name: "Save settings" }));

    await waitFor(() => expect(puts()).toHaveLength(1));
    // Only what changed is sent; the secret is not in it.
    expect(JSON.parse(String(puts()[0]!.body))).toEqual({
      values: {
        webhook: "https://chat.example/new",
        loud: true,
        mode: "long",
        tags: ["a", "b"],
      },
    });
    expect(await screen.findByText("Plugin settings saved")).toBeTruthy();
  });

  it("sends a secret only when it is typed, replaces it, and clears it on request", async () => {
    const user = userEvent.setup();
    render(<Settings route="settings" param="plugin.chatty" />);
    const token = (await screen.findByLabelText("Token")) as HTMLInputElement;
    await user.type(token, "new-token-value");
    await user.click(screen.getByRole("button", { name: "Save settings" }));
    await waitFor(() => expect(puts()).toHaveLength(1));
    expect(JSON.parse(String(puts()[0]!.body))).toEqual({
      values: { token: "new-token-value" },
    });
    // The value is not shown again: the field is empty and nothing of it is in the page.
    await waitFor(() =>
      expect((screen.getByLabelText("Token") as HTMLInputElement).value).toBe(
        "",
      ),
    );
    expect(document.body.textContent).not.toContain("new-token-value");
    expect(document.body.innerHTML).not.toContain("new-token-value");

    await user.click(screen.getByRole("button", { name: "Clear" }));
    await user.click(screen.getByRole("button", { name: "Save settings" }));
    await waitFor(() => expect(puts()).toHaveLength(2));
    expect(JSON.parse(String(puts()[1]!.body))).toEqual({
      values: { token: null },
    });
    await waitFor(() =>
      expect(
        (screen.getByLabelText("Token") as HTMLInputElement).placeholder,
      ).toBe(""),
    );
  });

  it("checks the fields before it saves, and shows a refusal of the server next to its field", async () => {
    const user = userEvent.setup();
    render(<Settings route="settings" param="plugin.chatty" />);
    const webhook = await screen.findByRole("textbox", {
      name: /Webhook address/,
    });
    await user.clear(webhook);
    await user.type(webhook, "not a url");
    await user.click(screen.getByRole("button", { name: "Save settings" }));
    expect(
      await screen.findByText("This does not have the expected form."),
    ).toBeTruthy();
    expect(puts()).toHaveLength(0);

    await user.clear(webhook);
    await user.click(screen.getByRole("button", { name: "Save settings" }));
    expect(await screen.findByText("This field is required.")).toBeTruthy();
    expect(puts()).toHaveLength(0);

    await user.type(webhook, "https://chat.example/ok");
    const retries = screen.getByRole("spinbutton", { name: "Retries" });
    await user.clear(retries);
    await user.type(retries, "7");
    await user.click(screen.getByRole("button", { name: "Save settings" }));
    expect(await screen.findByText("At most 5.")).toBeTruthy();
    expect(puts()).toHaveLength(0);

    // A server-side rule the form does not know shows beside its field.
    await user.clear(retries);
    await user.type(retries, "4");
    await user.click(screen.getByRole("button", { name: "Save settings" }));
    expect(await screen.findByText(/must be at most 3/)).toBeTruthy();
    expect(puts()).toHaveLength(1);
  });

  it("shows the labels and help in the language in force, English where there is no translation", async () => {
    const { nl } = await import("../i18n/nl/index.ts").then((m) => ({
      nl: m.default,
    }));
    setCatalogueForTest("nl", nl);
    render(<Settings route="settings" param="plugin.chatty" />);
    expect(
      await screen.findByRole("textbox", { name: /Webhookadres/ }),
    ).toBeTruthy();
    expect(screen.getByText("Waar het bericht heen gaat.")).toBeTruthy();
    expect(screen.getByRole("combobox", { name: "Modus" })).toBeTruthy();
    expect(screen.getByRole("option", { name: "Kort" })).toBeTruthy();
    // No Dutch label: English.
    expect(screen.getByLabelText("Token")).toBeTruthy();
    expect(
      screen.getByRole("button", { name: "Instellingen opslaan" }),
    ).toBeTruthy();
  });

  it("explains that a plugin that is off can still be set up", async () => {
    serve([{ ...plugin, state: "disabled", enabled: false }]);
    render(<Settings route="settings" param="plugin.chatty" />);
    expect(await screen.findByText("This plugin is switched off")).toBeTruthy();
    expect(screen.getByRole("button", { name: "Save settings" })).toBeTruthy();
  });

  it("says so when the pane belongs to a plugin that is gone", async () => {
    serve([]);
    render(<Settings route="settings" param="plugin.gone" />);
    expect(await screen.findByText("This plugin has no settings")).toBeTruthy();
  });
});
