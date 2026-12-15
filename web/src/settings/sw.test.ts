import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";
import source from "../../public/sw.js?raw";

type Listener = (e: unknown) => void;

/** Runs the service worker script against a stand-in for its global scope. */
function load(
  scope = "https://gonzbd.lan/app/",
  opts: { maxActions?: number } = {},
) {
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
    fetch: vi.fn<(u: URL, init: RequestInit) => Promise<unknown>>(),
    // Notification.maxActions is what a browser with notification actions has.
    Notification: opts.maxActions ? { maxActions: opts.maxActions } : undefined,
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

/** A stand-in for the Cache API that keeps what the worker puts in it. */
function fakeCaches() {
  const stores = new Map<string, Map<string, string>>();
  return {
    open: async (name: string) => {
      const m = stores.get(name) ?? new Map<string, string>();
      stores.set(name, m);
      return {
        put: async (url: string, res: Response) => {
          m.set(url, await res.text());
        },
        match: async (url: string) =>
          m.has(url)
            ? { json: async () => JSON.parse(m.get(url)!) }
            : undefined,
      };
    },
  };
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

/** What the server pushes for a failed job: the message plus its buttons (GONZBD-239). */
const failedPush = {
  title: "Elephants.Dream failed",
  body: "Verify: 1.7% short",
  url: "#/job/j1",
  tag: "job-j1",
  actions: [{ action: "retry", token: "v1.retry-token" }, { action: "open" }],
};

describe("notification actions", () => {
  beforeEach(() => {
    vi.stubGlobal("caches", fakeCaches());
  });
  afterEach(() => {
    vi.unstubAllGlobals();
  });

  const click = (w: ReturnType<typeof load>, action: string, data: unknown) =>
    w.fire("notificationclick", {
      action,
      notification: { close: vi.fn(), tag: "job-j1", data },
    });

  /** Pushes failedPush and returns what the browser was told to show. */
  async function shownFailed(w: ReturnType<typeof load>) {
    await w.fire("push", { data: pushData(failedPush) });
    return w.shown.at(-1)!;
  }

  it("shows the buttons with their labels and keeps the tokens in the data only", async () => {
    const w = load(undefined, { maxActions: 2 });
    const n = await shownFailed(w);
    expect(n.opts.actions).toEqual([
      { action: "retry", title: "Retry" },
      { action: "open", title: "Open" },
    ]);
    expect(n.opts.data).toEqual({
      url: "#/job/j1",
      actions: { retry: "v1.retry-token" },
    });
    expect(JSON.stringify(n.opts.actions)).not.toContain("token");
  });

  it("shows no buttons where the browser has none, and a tap opens the job", async () => {
    // Safari and iOS have no Notification.maxActions.
    const w = load();
    const n = await shownFailed(w);
    expect(n.opts.actions).toBeUndefined();
    expect(n.opts.data).toEqual({ url: "#/job/j1" });
    await click(w, "", n.opts.data);
    expect(w.self.fetch).not.toHaveBeenCalled();
    expect(w.opened).toEqual(["https://gonzbd.lan/app/#/job/j1"]);
  });

  it("shows no more buttons than the browser allows", async () => {
    const w = load(undefined, { maxActions: 1 });
    const n = await shownFailed(w);
    expect(n.opts.actions).toEqual([{ action: "retry", title: "Retry" }]);
  });

  it("shows Resume on a held job only when the server sent it, and names the job when it resumes (GONZBD-256)", async () => {
    const w = load(undefined, { maxActions: 2 });
    // A job held for a missing password: Resume and Open.
    await w.fire("push", {
      data: pushData({
        title: "Show.S01E01 is held",
        body: "the archive needs a password",
        url: "#/job/j7",
        tag: "job-j7",
        event: "job.held",
        actions: [
          { action: "resume", token: "v1.held-token" },
          { action: "open" },
        ],
      }),
    });
    const held = w.shown.at(-1)!;
    expect(held.opts.actions).toEqual([
      { action: "resume", title: "Resume" },
      { action: "open", title: "Open" },
    ]);
    expect(held.opts.data).toEqual({
      url: "#/job/j7",
      actions: { resume: "v1.held-token" },
    });
    w.self.fetch.mockResolvedValue({
      ok: true,
      json: async () => ({
        action: "resume",
        target: "j7",
        name: "Show.S01E01",
        state: "queued",
      }),
    });
    await click(w, "resume", held.opts.data);
    expect(JSON.parse(String(w.self.fetch.mock.calls[0]![1].body))).toEqual({
      token: "v1.held-token",
    });
    expect(w.shown.at(-1)!.opts.body).toBe("Show.S01E01 is resumed.");

    // A disk-full or quota hold, and a summary, come with no buttons: a tap opens the app.
    await w.fire("push", {
      data: pushData({
        title: "Movie is held",
        body: "only 1 GB free on /downloads",
        url: "#/job/j8",
        tag: "job-j8",
        event: "job.held",
      }),
    });
    const full = w.shown.at(-1)!;
    expect(full.opts.actions).toBeUndefined();
    await click(w, "", full.opts.data);
    expect(w.self.fetch).toHaveBeenCalledTimes(1);
    expect(w.opened.at(-1)).toBe("https://gonzbd.lan/app/#/job/j8");

    // The server refusing (the hold changed since the push) opens the job instead.
    w.self.fetch.mockResolvedValue({ ok: false, status: 409 });
    await click(w, "resume", held.opts.data);
    expect(w.opened.at(-1)).toBe("https://gonzbd.lan/app/#/job/j7");
  });

  it("ignores buttons it does not know and buttons without a token", async () => {
    const w = load(undefined, { maxActions: 3 });
    await w.fire("push", {
      data: pushData({
        ...failedPush,
        actions: [
          { action: "wipe", token: "t" },
          { action: "retry" },
          { action: "resume", token: "x".repeat(2000) },
          "retry",
          null,
          { action: "remove", token: "v1.ok" },
        ],
      }),
    });
    expect(w.shown[0]!.opts.actions).toEqual([
      { action: "remove", title: "Remove from history" },
    ]);
  });

  it("posts the token without cookies and shows the answer as a follow-up that replaces the notification", async () => {
    const w = load(undefined, { maxActions: 2 });
    const n = await shownFailed(w);
    w.self.fetch.mockResolvedValue({
      ok: true,
      status: 200,
      json: async () => ({
        action: "retry",
        target: "j1",
        name: "Elephants.Dream",
      }),
    });
    await click(w, "retry", n.opts.data);
    expect(w.self.fetch).toHaveBeenCalledTimes(1);
    const [u, init] = w.self.fetch.mock.calls[0]!;
    expect(String(u)).toBe("https://gonzbd.lan/app/api/v1/push/actions");
    expect(init.method).toBe("POST");
    expect(init.credentials).toBe("omit");
    expect(JSON.parse(String(init.body))).toEqual({ token: "v1.retry-token" });
    const follow = w.shown.at(-1)!;
    expect(follow.title).toBe("gonzbd");
    expect(follow.opts.body).toBe("Elephants.Dream is queued again.");
    expect(follow.opts.tag).toBe("job-j1");
    // The follow-up opens the job when it is tapped.
    expect(follow.opts.data).toEqual({
      url: "https://gonzbd.lan/app/#/job/j1",
    });
    expect(w.opened).toEqual([]);
  });

  it("opens the job instead when the server refuses the token", async () => {
    const w = load(undefined, { maxActions: 2 });
    const n = await shownFailed(w);
    for (const status of [401, 403, 409, 410]) {
      w.self.fetch.mockResolvedValue({
        ok: false,
        status,
        json: async () => ({}),
      });
      w.opened.length = 0;
      const before = w.shown.length;
      await click(w, "retry", n.opts.data);
      expect(w.opened, `status ${status}`).toEqual([
        "https://gonzbd.lan/app/#/job/j1",
      ]);
      expect(w.shown.length).toBe(before); // no "done" notification for a refusal
    }
  });

  it("says so when the server cannot be reached", async () => {
    const w = load(undefined, { maxActions: 2 });
    const n = await shownFailed(w);
    w.self.fetch.mockRejectedValue(new TypeError("Failed to fetch"));
    await click(w, "retry", n.opts.data);
    expect(w.shown.at(-1)!.opts.body).toBe(
      "Could not reach gonzbd. Open the app to try again.",
    );
    expect(w.opened).toEqual([]);
  });

  it("opens the job for the Open button and for a tap on the body, without posting", async () => {
    const w = load(undefined, { maxActions: 2 });
    const n = await shownFailed(w);
    await click(w, "open", n.opts.data);
    await click(w, "", n.opts.data);
    expect(w.self.fetch).not.toHaveBeenCalled();
    expect(w.opened).toEqual([
      "https://gonzbd.lan/app/#/job/j1",
      "https://gonzbd.lan/app/#/job/j1",
    ]);
  });

  it("does not post a token for an action the notification has none for", async () => {
    const w = load(undefined, { maxActions: 2 });
    const n = await shownFailed(w);
    await click(w, "remove", n.opts.data);
    expect(w.self.fetch).not.toHaveBeenCalled();
    expect(w.opened).toEqual(["https://gonzbd.lan/app/#/job/j1"]);
  });

  it("names remove and resume results, and posts under a base path", async () => {
    const w = load("https://nas.lan/gonzbd/", { maxActions: 2 });
    await w.fire("push", {
      data: pushData({
        title: "Show done",
        url: "#/job/j2",
        tag: "job-j2",
        actions: [{ action: "open" }, { action: "remove", token: "t-rm" }],
      }),
    });
    w.self.fetch.mockResolvedValue({
      ok: true,
      json: async () => ({ action: "remove", target: "j2", name: "Show" }),
    });
    await click(w, "remove", w.shown[0]!.opts.data);
    expect(String(w.self.fetch.mock.calls[0]![0])).toBe(
      "https://nas.lan/gonzbd/api/v1/push/actions",
    );
    expect(w.shown.at(-1)!.opts.body).toBe(
      "Show was removed from the history. Its files are kept.",
    );
    await w.fire("push", {
      data: pushData({
        title: "Queue paused",
        url: "#/queue",
        actions: [{ action: "resume", token: "t-rs" }, { action: "open" }],
      }),
    });
    w.self.fetch.mockResolvedValue({
      ok: true,
      json: async () => ({ action: "resume", target: "queue" }),
    });
    await click(w, "resume", w.shown.at(-1)!.opts.data);
    expect(w.shown.at(-1)!.opts.body).toBe("Downloads resumed.");
  });

  it("uses the texts of the page's language once it has sent them", async () => {
    const w = load(undefined, { maxActions: 2 });
    await w.fire("message", {
      data: {
        type: "PUSH_LABELS",
        labels: {
          "push.action.retry": "Opnieuw",
          "push.action.open": "Openen",
          "push.result.retry": "{name} staat weer in de wachtrij.",
          "push.action.wipe": "ignored",
          "push.result.resume": 5,
        },
      },
    });
    const n = await shownFailed(w);
    expect(n.opts.actions).toEqual([
      { action: "retry", title: "Opnieuw" },
      { action: "open", title: "Openen" },
    ]);
    w.self.fetch.mockResolvedValue({
      ok: true,
      json: async () => ({ name: "Elephants.Dream" }),
    });
    await click(w, "retry", n.opts.data);
    expect(w.shown.at(-1)!.opts.body).toBe(
      "Elephants.Dream staat weer in de wachtrij.",
    );
  });
});
