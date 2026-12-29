import { afterEach, describe, expect, it, vi } from "vitest";
import { copyText } from "./clipboard";

describe("copyText", () => {
  afterEach(() => {
    vi.unstubAllGlobals();
    vi.restoreAllMocks();
  });

  it("uses the Clipboard API when the page has it", async () => {
    const writeText = vi.fn().mockResolvedValue(undefined);
    vi.stubGlobal("navigator", { clipboard: { writeText } });
    await copyText("key-1");
    expect(writeText).toHaveBeenCalledWith("key-1");
  });

  // Plain HTTP on a LAN address has no navigator.clipboard: the reported bug.
  it("falls back to execCommand when there is no Clipboard API", async () => {
    vi.stubGlobal("navigator", {});
    let copied = "";
    const exec = vi.fn(() => {
      copied = (document.activeElement as HTMLTextAreaElement).value;
      return true;
    });
    Object.defineProperty(document, "execCommand", {
      value: exec,
      configurable: true,
    });
    await copyText("key-2");
    expect(exec).toHaveBeenCalledWith("copy");
    expect(copied).toBe("key-2");
    expect(document.querySelector("textarea")).toBeNull();
  });

  it("falls back when the Clipboard API refuses", async () => {
    vi.stubGlobal("navigator", {
      clipboard: { writeText: vi.fn().mockRejectedValue(new Error("denied")) },
    });
    const exec = vi.fn(() => true);
    Object.defineProperty(document, "execCommand", {
      value: exec,
      configurable: true,
    });
    await copyText("key-3");
    expect(exec).toHaveBeenCalledWith("copy");
  });

  it("rejects when neither way works", async () => {
    vi.stubGlobal("navigator", {});
    Object.defineProperty(document, "execCommand", {
      value: () => false,
      configurable: true,
    });
    await expect(copyText("key-4")).rejects.toThrow();
  });
});
