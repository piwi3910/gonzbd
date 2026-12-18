import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";
import { cleanup, render, screen } from "@testing-library/react";
import { setCsrfToken } from "../api/client.ts";
import { mockApi } from "../test/helpers.ts";
import { DscpCard } from "./DscpCard.tsx";

beforeEach(() => setCsrfToken("tok"));
afterEach(() => {
  cleanup();
  vi.unstubAllGlobals();
});

const cls = (id: string, dscp: string, over: Record<string, unknown> = {}) => ({
  class: id,
  dscp,
  value: dscp ? 8 : -1,
  on: false,
  effect: "off",
  marked: 0,
  refused: 0,
  ...over,
});

describe("DscpCard", () => {
  it("shows per class whether marking is on and whether it took effect", async () => {
    vi.stubGlobal(
      "fetch",
      mockApi({
        "GET /api/v1/settings/network/dscp": {
          enabled: true,
          classes: [
            cls("usenet", "CS1", { on: true, effect: "ok", marked: 9 }),
            cls("download", "CS1", { on: true, effect: "pending" }),
            cls("api", ""),
            cls("web", "EF", {
              on: true,
              effect: "refused",
              error: "operation not permitted",
              refused: 2,
            }),
          ],
        },
      }).fetch,
    );
    render(<DscpCard />);
    const usenet = await screen.findByTestId("dscp-usenet");
    expect(usenet.textContent).toContain("Marked");
    expect(usenet.textContent).toContain("9 marked, 0 refused");
    expect(screen.getByTestId("dscp-download").textContent).toContain(
      "Waiting for a connection",
    );
    expect(screen.getByTestId("dscp-api").textContent).toContain("Off");
    const web = screen.getByTestId("dscp-web").textContent ?? "";
    expect(web).toContain("Refused by the system");
    expect(web).toContain("operation not permitted");
  });

  it("says marking is off, and is absent from a server without the setting", async () => {
    vi.stubGlobal("fetch", mockApi({}).fetch);
    const { container } = render(<DscpCard />);
    await new Promise((r) => setTimeout(r, 20));
    expect(container.textContent).toBe("");
    cleanup();
    vi.stubGlobal(
      "fetch",
      mockApi({
        "GET /api/v1/settings/network/dscp": {
          enabled: false,
          classes: [cls("usenet", "CS1")],
        },
      }).fetch,
    );
    render(<DscpCard />);
    expect(await screen.findByText(/Marking is off/)).not.toBeNull();
  });
});
