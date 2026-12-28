import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";
import { cleanup, render, screen, within } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { setCsrfToken } from "../api/client.ts";
import { mockApi } from "../test/helpers.ts";
import { baseRoutes } from "../settings/testFixtures.ts";
import { Sources } from "./Sources.tsx";
import { SetupProvider, type SetupState } from "./setup.tsx";

const routes = () => ({
  ...baseRoutes(),
  "GET /api/v1/servers": [],
  "GET /api/v1/accounts": { accounts: [] },
  "GET /api/v1/indexers": { indexers: [] },
  "GET /api/v1/settings/debrid-accounts": {
    accounts: [],
    services: [{ id: "rd", label: "Real-Debrid" }],
  },
  "GET /api/v1/remote-sources": { sources: [], kinds: ["sftp"] },
  "GET /api/v1/settings/http-sites": { sites: [] },
  "GET /api/v1/settings/torrent-network": {
    mode: "direct",
    interface: "",
    proxy: "",
    port_mapping: false,
    port: 0,
    interfaces: [],
    status: { state: "direct", running: false },
  },
  "GET /api/v1/settings/downloads": { cancel_policy: "retain" },
});

function show(param: string, state: SetupState = {}) {
  vi.stubGlobal("fetch", mockApi(routes()).fetch);
  render(
    <SetupProvider value={state}>
      <Sources param={param} />
    </SetupProvider>,
  );
}

beforeEach(() => {
  setCsrfToken("tok");
  window.location.hash = "#/sources";
});
afterEach(() => {
  cleanup();
  vi.unstubAllGlobals();
});

const NAMES = ["Usenet", "BitTorrent", "Debrid", "Remote sources", "Web sites"];

describe("Sources page (GONZBD-288)", () => {
  // Fails when a protocol loses its tab, the order changes, or the not-set-up mark stays off the tab.
  it("has a tab per protocol in a fixed order, with the not-set-up mark on the tab", async () => {
    show("debrid", { usenet: true, bittorrent: false, debrid: false });
    const list = screen.getByRole("tablist", { name: "Protocols" });
    const tabs = within(list).getAllByRole("tab");
    expect(tabs.map((x) => x.textContent?.replace("Not set up", ""))).toEqual(
      NAMES,
    );
    expect(within(tabs[0]!).queryByText("Not set up")).toBeNull();
    expect(within(tabs[1]!).getByText("Not set up")).toBeTruthy();
    expect(within(tabs[2]!).getByText("Not set up")).toBeTruthy();
    // Unknown is not "not set up".
    expect(within(tabs[3]!).queryByText("Not set up")).toBeNull();
    await screen.findByRole("heading", { level: 1, name: "Debrid" });
  });

  it("renders the page of the tab in a tabpanel labelled by it, and only that one", async () => {
    show("bittorrent");
    const panel = await screen.findByRole("tabpanel", { name: "BitTorrent" });
    expect(
      await within(panel).findByRole("heading", { name: "Torrent network" }),
    ).toBeTruthy();
    expect(
      screen
        .getByRole("tab", { name: "BitTorrent" })
        .getAttribute("aria-selected"),
    ).toBe("true");
    expect(
      screen.getByRole("tab", { name: "Debrid" }).getAttribute("aria-selected"),
    ).toBe("false");
    expect(
      screen.queryByRole("heading", { name: "Debrid accounts" }),
    ).toBeNull();
  });

  it("opens the first protocol that is set up when the address has no tab, Usenet when none is", async () => {
    show("", { usenet: false, bittorrent: false, debrid: true });
    expect(
      (await screen.findByRole("tab", { name: /^Debrid/ })).getAttribute(
        "aria-selected",
      ),
    ).toBe("true");
    cleanup();
    show("", {});
    expect(
      screen.getByRole("tab", { name: "Usenet" }).getAttribute("aria-selected"),
    ).toBe("true");
    cleanup();
    show("nonsense", { debrid: true });
    expect(
      screen
        .getByRole("tab", { name: /^Debrid/ })
        .getAttribute("aria-selected"),
    ).toBe("true");
  });

  it("moves between the tabs with the arrow keys, Home and End, and only the selected tab is in the tab order", async () => {
    show("usenet");
    const tab = (n: string) => screen.getByRole("tab", { name: n });
    expect(tab("Usenet").tabIndex).toBe(0);
    expect(tab("Debrid").tabIndex).toBe(-1);
    tab("Usenet").focus();
    await userEvent.keyboard("{ArrowRight}");
    expect(window.location.hash).toBe("#/sources/bittorrent");
    expect(document.activeElement).toBe(tab("BitTorrent"));
    await userEvent.keyboard("{ArrowLeft}{ArrowLeft}");
    // Wraps from the first to the last.
    expect(window.location.hash).toBe("#/sources/web-sites");
    await userEvent.keyboard("{Home}");
    expect(window.location.hash).toBe("#/sources/usenet");
    await userEvent.keyboard("{End}");
    expect(window.location.hash).toBe("#/sources/web-sites");
  });

  it("opens a tab on click", async () => {
    show("usenet");
    await userEvent.click(screen.getByRole("tab", { name: "Remote sources" }));
    expect(window.location.hash).toBe("#/sources/remote-sources");
  });
});
