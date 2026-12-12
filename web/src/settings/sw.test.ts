import { describe, expect, it, vi } from "vitest";
import source from "../../public/sw.js?raw";

type Listener = (e: unknown) => void;

/** Runs the service worker script against a stand-in for its global scope. */
function load(scope = "https://gonzbd.lan/app/") {
  const listeners = new Map<string, Listener>();
  const shown: { title: string; opts: Record<string, unknown> }[] = [];
  const opened: string[] = [];
  const windows: {
    url: string;
    focus: () => Promise<unknown>;
    navigate: (u: string) => Promise<unknown>;
  }[] = [];
  const self = {
    registration: {
      scope,
      showNotification: vi.fn(
        async (title: string, opts: Record<string, unknown>) => {
          shown.push({ title, opts });
        },
      ),
    },
    clients: {
      claim: vi.fn(async () => undefined),
      matchAll: vi.fn(async () => windows),
      openWindow: vi.fn(async (u: string) => {
        opened.push(u);
      }),
    },
    skipWaiting: vi.fn(),
    addEventListener: (name: string, fn: Listener) => listeners.set(name, fn),
  };
  new Function("self", source)(self);
  const fire = async (name: string, e: Record<string, unknown>) => {
    let wait: Promise<unknown> = Promise.resolve();
    listeners.get(name)!({
      ...e,
      waitUntil: (p: Promise<unknown>) => (wait = p),
    });
    await wait;
  };
  return { self, fire, shown, opened, windows };
}

const pushData = (d: unknown) => ({ json: () => d, text: () => String(d) });

describe("service worker", () => {
  it("shows a pushed message with the click target in its data", async () => {
    const w = load();
    await w.fire("push", {
      data: pushData({
        title: "Elephants.Dream failed",
        body: "Verify: 1.7% short",
        url: "#/job/j1",
        tag: "job-j1",
      }),
    });
    expect(w.shown).toEqual([
      {
        title: "Elephants.Dream failed",
        opts: {
          body: "Verify: 1.7% short",
          tag: "job-j1",
          data: { url: "#/job/j1" },
        },
      },
    ]);
  });

  it("copes with a push that has no JSON", async () => {
    const w = load();
    await w.fire("push", {
      data: {
        json: () => {
          throw new Error("not json");
        },
        text: () => "plain",
      },
    });
    expect(w.shown[0]!.title).toBe("gonzbd");
    expect(w.shown[0]!.opts.body).toBe("plain");
    await w.fire("push", {});
    expect(w.shown[1]!.title).toBe("gonzbd");
  });

  it("opens the job in a new window when the app is not open", async () => {
    const w = load();
    const close = vi.fn();
    await w.fire("notificationclick", {
      notification: { close, data: { url: "#/job/j1" } },
    });
    expect(close).toHaveBeenCalled();
    expect(w.opened).toEqual(["https://gonzbd.lan/app/#/job/j1"]);
  });

  it("focuses and navigates a window of the app that is already open", async () => {
    const w = load();
    const win = {
      url: "https://gonzbd.lan/app/#/queue",
      focus: vi.fn(async () => win),
      navigate: vi.fn(async () => undefined),
    };
    w.windows.push(win);
    await w.fire("notificationclick", {
      notification: { close: vi.fn(), data: { url: "#/job/j9" } },
    });
    expect(win.focus).toHaveBeenCalled();
    expect(win.navigate).toHaveBeenCalledWith(
      "https://gonzbd.lan/app/#/job/j9",
    );
    expect(w.opened).toEqual([]);
  });

  it("falls back to a new window when navigating fails, and never leaves the app", async () => {
    const w = load();
    const win = {
      url: "https://gonzbd.lan/app/",
      focus: vi.fn(async () => win),
      navigate: vi.fn(async () => {
        throw new Error("not controlled");
      }),
    };
    w.windows.push(win);
    await w.fire("notificationclick", {
      notification: { close: vi.fn(), data: { url: "#/activity" } },
    });
    expect(w.opened).toEqual(["https://gonzbd.lan/app/#/activity"]);
    await w.fire("notificationclick", {
      notification: { close: vi.fn(), data: { url: "https://evil.example/x" } },
    });
    expect(w.opened[1]).toBe("https://gonzbd.lan/app/");
  });
});
