import { afterEach, describe, expect, it } from "vitest";
import { cleanup, render, screen } from "@testing-library/react";
import type { Protocol } from "../api/types.ts";
import { ProtocolBadge } from "./ProtocolBadge.tsx";
import { PROTOCOL_ICONS, PROTOCOLS } from "./protocols.ts";

afterEach(cleanup);

const NAMES: Record<Protocol, string> = {
  nzb: "Usenet",
  torrent: "BitTorrent",
  debrid: "Debrid",
  http: "HTTP",
  remote: "Remote files",
};

describe("ProtocolBadge", () => {
  // GONZBD-274: one badge for every kind, an icon of its own and the name as its text.
  it.each(PROTOCOLS)("renders the %s kind with its icon and name", (kind) => {
    const { container } = render(<ProtocolBadge kind={kind} />);
    expect(screen.getByText(NAMES[kind])).toBeTruthy();
    expect(
      container.querySelector(`i.icon-${PROTOCOL_ICONS[kind]}`),
    ).toBeTruthy();
    expect(container.querySelector(`[data-protocol=${kind}]`)).toBeTruthy();
  });

  it("gives each kind a different icon", () => {
    expect(new Set(Object.values(PROTOCOL_ICONS)).size).toBe(PROTOCOLS.length);
  });

  it("takes a job without a kind (an older server) for an NZB", () => {
    const { container } = render(<ProtocolBadge />);
    expect(screen.getByText("Usenet")).toBeTruthy();
    expect(container.querySelector("[data-protocol=nzb]")).toBeTruthy();
  });

  it("keeps the icon out of the accessibility tree so the name is read once", () => {
    const { container } = render(<ProtocolBadge kind="torrent" />);
    expect(container.querySelector("i")?.getAttribute("aria-hidden")).toBe(
      "true",
    );
  });
});
