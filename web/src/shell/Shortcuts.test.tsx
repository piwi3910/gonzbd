import { fireEvent, render } from "@testing-library/react";
import { afterEach, describe, expect, it } from "vitest";
import { type ShortcutHandlers, useShortcuts } from "./Shortcuts.tsx";

const handlers: ShortcutHandlers = {
  openPalette: () => {},
  addNzb: () => {},
  togglePause: () => {},
  toggleTorrents: () => {},
  pauseFor: () => {},
  toggleTheme: () => {},
  showShortcuts: () => {},
  blocked: false,
};

function Probe() {
  useShortcuts(handlers);
  return null;
}

const press = (...keys: string[]) =>
  keys.forEach((key) => fireEvent.keyDown(window, { key }));

describe("go-to shortcuts", () => {
  afterEach(() => {
    window.location.hash = "";
  });

  it("goes to Overview on G O and to Downloads on G D", () => {
    render(<Probe />);
    press("g", "o");
    expect(window.location.hash).toBe("#/overview");
    press("g", "d");
    expect(window.location.hash).toBe("#/downloads");
  });

  it("keeps G Q as an alias for Downloads", () => {
    render(<Probe />);
    press("g", "o");
    press("g", "q");
    expect(window.location.hash).toBe("#/downloads");
  });
});
