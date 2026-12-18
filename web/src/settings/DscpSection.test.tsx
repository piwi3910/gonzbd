import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";
import { cleanup, render, screen, waitFor } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { setCsrfToken } from "../api/client.ts";
import { mockApi } from "../test/helpers.ts";
import { DscpSection } from "./DscpSection.tsx";
import type { DscpClass, DscpSettings } from "./dscp.ts";

beforeEach(() => setCsrfToken("tok"));
afterEach(() => {
  cleanup();
  vi.unstubAllGlobals();
});

const cls = (
  id: DscpClass["class"],
  dscp: string,
  over: Partial<DscpClass> = {},
): DscpClass => ({
  class: id,
  dscp,
  value: dscp === "" ? -1 : 8,
  on: false,
  effect: "off",
  marked: 0,
  refused: 0,
  ...over,
});

const fresh = (): DscpSettings => ({
  enabled: false,
  classes: [
    cls("usenet", "CS1"),
    cls("download", "CS1"),
    cls("api", ""),
    cls("web", ""),
  ],
});

function setup(initial: DscpSettings = fresh()) {
  let state = initial;
  const api = mockApi({
    "GET /api/v1/settings/network/dscp": () => state,
    "PUT /api/v1/settings/network/dscp": ({ init }: { init?: RequestInit }) => {
      const b = JSON.parse(String(init?.body)) as {
        enabled: boolean;
        classes: Record<string, string>;
      };
      state = {
        enabled: b.enabled,
        classes: state.classes.map((c) => ({
          ...c,
          dscp: b.classes[c.class] ?? c.dscp,
          on: b.enabled && (b.classes[c.class] ?? c.dscp) !== "",
          effect: b.enabled ? "pending" : "off",
        })),
      };
      return state;
    },
  });
  vi.stubGlobal("fetch", api.fetch);
  const push = vi.fn();
  render(<DscpSection push={push} />);
  return { api, push };
}

describe("DscpSection", () => {
  it("is off by default, suggests CS1 for the downloads and leaves the classes disabled", async () => {
    setup();
    const sw = (await screen.findByRole("switch", {
      name: "Mark traffic",
    })) as HTMLInputElement;
    expect(sw.checked).toBe(false);
    const usenet = screen.getByRole("combobox", {
      name: "Usenet downloads",
    }) as HTMLSelectElement;
    expect(usenet.value).toBe("CS1");
    expect(usenet.disabled).toBe(true);
    expect(
      (
        screen.getByRole("combobox", {
          name: "Other outbound downloads",
        }) as HTMLSelectElement
      ).value,
    ).toBe("CS1");
    expect(
      (
        screen.getByRole("combobox", {
          name: "Indexer and integration calls",
        }) as HTMLSelectElement
      ).value,
    ).toBe("");
    // The choices are the named classes and a number.
    const names = Array.from(usenet.options).map((o) => o.value);
    expect(names).toEqual(
      expect.arrayContaining(["", "CS0", "CS7", "AF11", "AF43", "EF", "LE"]),
    );
    expect(names).toContain("number");
  });

  it("saves the switch and the value of each class", async () => {
    const { api, push } = setup();
    const sw = await screen.findByRole("switch", { name: "Mark traffic" });
    await userEvent.click(sw);
    await userEvent.selectOptions(
      screen.getByRole("combobox", { name: "Web UI and API responses" }),
      "AF21",
    );
    await userEvent.selectOptions(
      screen.getByRole("combobox", { name: "Usenet downloads" }),
      "LE",
    );
    await userEvent.click(
      screen.getByRole("button", { name: "Save traffic marking" }),
    );
    await waitFor(() => {
      const put = api.calls.find((c) => c.method === "PUT");
      expect(JSON.parse(String(put?.body))).toEqual({
        enabled: true,
        classes: { usenet: "LE", download: "CS1", api: "", web: "AF21" },
      });
    });
    await waitFor(() =>
      expect(push).toHaveBeenCalledWith(
        expect.objectContaining({ title: "Traffic marking saved" }),
      ),
    );
  });

  it("takes a number from 0 to 63 and refuses one outside it before saving", async () => {
    const { api } = setup();
    await userEvent.click(
      await screen.findByRole("switch", { name: "Mark traffic" }),
    );
    await userEvent.selectOptions(
      screen.getByRole("combobox", { name: "Indexer and integration calls" }),
      "number",
    );
    const input = screen.getByRole("textbox", {
      name: /Indexer and integration calls: DSCP number/,
    });
    await userEvent.clear(input);
    await userEvent.type(input, "64");
    await userEvent.click(
      screen.getByRole("button", { name: "Save traffic marking" }),
    );
    expect(
      await screen.findByText("Enter a whole number from 0 to 63"),
    ).not.toBeNull();
    expect(api.calls.some((c) => c.method === "PUT")).toBe(false);

    await userEvent.clear(input);
    await userEvent.type(input, "37");
    await userEvent.click(
      screen.getByRole("button", { name: "Save traffic marking" }),
    );
    await waitFor(() => {
      const put = api.calls.find((c) => c.method === "PUT");
      expect(JSON.parse(String(put?.body)).classes.api).toBe("37");
    });
  });

  it("shows per class whether the mark took effect and what the system said when it refused", async () => {
    setup({
      enabled: true,
      classes: [
        cls("usenet", "CS1", { on: true, effect: "ok", marked: 12 }),
        cls("download", "CS1", { on: true, effect: "pending" }),
        cls("api", "", {}),
        cls("web", "EF", {
          on: true,
          effect: "refused",
          error: "operation not permitted",
          refused: 3,
        }),
      ],
    });
    expect(await screen.findByText("Marked")).not.toBeNull();
    expect(screen.getByText("Waiting for a connection")).not.toBeNull();
    expect(screen.getByText("Refused by the system")).not.toBeNull();
    expect(screen.getByTestId("dscp-error-web").textContent).toContain(
      "operation not permitted",
    );
  });
});
