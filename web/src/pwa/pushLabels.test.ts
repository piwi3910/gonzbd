import { afterEach, describe, expect, it, vi } from "vitest";
import source from "../../public/sw.js?raw";
import { pushLabels, syncPushLabels } from "./pushLabels.ts";

/** The label keys the worker knows, read from its DEFAULT_LABELS table. */
function workerKeys(): string[] {
  const block = /const DEFAULT_LABELS = \{([\s\S]*?)\n\};/.exec(source)![1]!;
  return [...block.matchAll(/"(push\.[A-Za-z.]+)":/g)].map((m) => m[1]!);
}

describe("push labels", () => {
  afterEach(() => vi.unstubAllGlobals());

  it("sends exactly the texts the service worker looks up, with {name} left for it to fill", () => {
    const labels = pushLabels();
    expect(Object.keys(labels).sort()).toEqual(workerKeys().sort());
    expect(labels["push.result.retry"]).toContain("{name}");
    expect(labels["push.result.remove"]).toContain("{name}");
    for (const v of Object.values(labels)) expect(v.trim()).not.toBe("");
  });

  it("posts them to the active worker", async () => {
    const postMessage = vi.fn();
    vi.stubGlobal("navigator", {
      serviceWorker: {
        getRegistration: async () => ({ active: { postMessage } }),
      },
    });
    await syncPushLabels();
    expect(postMessage).toHaveBeenCalledWith({
      type: "PUSH_LABELS",
      labels: pushLabels(),
    });
  });

  it("does nothing where there is no service worker", async () => {
    vi.stubGlobal("navigator", {});
    await expect(syncPushLabels()).resolves.toBeUndefined();
  });
});
