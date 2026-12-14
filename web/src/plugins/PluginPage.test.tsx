import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";
import {
  act,
  cleanup,
  fireEvent,
  render,
  screen,
  waitFor,
} from "@testing-library/react";
import { setCsrfToken } from "../api/client.ts";
import { mockApi } from "../test/helpers.ts";
import { PluginPage } from "./PluginPage.tsx";
import { PluginPanels } from "./PluginPanels.tsx";
import { menuItems, type PluginInfo } from "./model.ts";
import { hrefFor, parseHash } from "../router.ts";
import { resetPlugins } from "./store.ts";

const plugin = (over: Partial<PluginInfo> = {}): PluginInfo => ({
  id: "hello",
  name: "Hello plugin",
  version: "1.2.0",
  kind: "js",
  capabilities: ["ui", "kv", "job.read"],
  state: "enabled",
  enabled: true,
  ui: {
    menu: [
      { id: "main", icon: "puzzle", label: { en: "Hello" }, page: "main" },
    ],
    pages: [{ id: "main", title: { en: "Hello page" }, entry: "index.html" }],
    panels: [
      {
        id: "side",
        slot: "job-detail",
        title: { en: "Side panel" },
        entry: "panels/side.html",
        height: 150,
      },
    ],
  },
  ...over,
});

let api: ReturnType<typeof mockApi>;
function serve(list: PluginInfo[], extra: Record<string, unknown> = {}) {
  api = mockApi({
    "GET /api/v1/plugins": { plugins: list },
    "POST /api/v1/plugins/hello/bridge": ({ init }: { init?: RequestInit }) => {
      const body = JSON.parse(String(init?.body)) as { op: string };
      return { result: { op: body.op, found: true, value: "stored" } };
    },
    ...extra,
  });
  vi.stubGlobal("fetch", api.fetch);
}

beforeEach(() => {
  setCsrfToken("tok");
  resetPlugins();
  window.location.hash = "";
});
afterEach(() => {
  cleanup();
  vi.unstubAllGlobals();
});

/** The ends of the channels the interface made for the frames: what the page would get as its port. */
const ports = new WeakMap<Window, MessagePort>();
/** What was posted to the window of a frame besides the port (the init message). */
const windowPosts = new WeakMap<Window, unknown[]>();

/**
 * Plays the page: fires the load of the frame (the one the interface asked for), takes the port the
 * interface hands over in its init message and collects everything that comes back on it.
 */
async function attachPage(frame: HTMLIFrameElement): Promise<{
  win: Window;
  replies: unknown[];
}> {
  const win = frame.contentWindow!;
  const replies: unknown[] = [];
  const posts: unknown[] = [];
  windowPosts.set(win, posts);
  vi.spyOn(win, "postMessage").mockImplementation(((
    m: unknown,
    _target?: string,
    transfer?: Transferable[],
  ) => {
    posts.push(m);
    const port = transfer?.[0] as MessagePort | undefined;
    if (port) {
      port.onmessage = (ev: MessageEvent) => replies.push(ev.data);
      ports.set(win, port);
    }
  }) as typeof win.postMessage);
  fireEvent.load(frame);
  await waitFor(() => expect(ports.get(win)).toBeTruthy());
  return { win, replies };
}

/** The page sends a request on its port. */
function send(win: Window, data: unknown): void {
  ports.get(win)!.postMessage(data);
}

/** Someone posts a request to the window of the interface, as a page that has no port would. */
function sendWindow(
  source: Window | null,
  data: unknown,
  origin = "null",
): void {
  act(() => {
    window.dispatchEvent(new MessageEvent("message", { data, origin, source }));
  });
}

async function frameOf(): Promise<{
  frame: HTMLIFrameElement;
  win: Window;
  replies: unknown[];
}> {
  const frame = (await screen.findByTitle(/Hello page/)) as HTMLIFrameElement;
  return { frame, ...(await attachPage(frame)) };
}

const call = (id: string, method: string, params?: unknown) => ({
  gonzbd: 1,
  id,
  method,
  params,
});

const bridgeCalls = () =>
  api.calls.filter((c) => c.path === "/api/v1/plugins/hello/bridge");

describe("PluginPage", () => {
  it("shows a plugin page in a frame that is sandboxed with allow-scripts and nothing else", async () => {
    serve([plugin()]);
    render(<PluginPage param="hello/main" />);
    const { frame } = await frameOf();
    // Fails if the frame gets allow-same-origin (the page would share the origin and the session cookie),
    // allow-top-navigation, forms or popups.
    expect(frame.getAttribute("sandbox")).toBe("allow-scripts");
    expect(frame.getAttribute("sandbox")).not.toContain("allow-same-origin");
    expect(frame.getAttribute("src")).toMatch(
      /plugin-ui\/hello\/index\.html\?v=1\.2\.0$/,
    );
    expect(frame.getAttribute("referrerpolicy")).toBe("no-referrer");
    expect(screen.getByRole("heading", { name: "Hello page" })).toBeTruthy();
    expect(screen.getByText("Hello plugin")).toBeTruthy();
  });

  it("says so when the plugin is off, has no such page, or was removed", async () => {
    serve([plugin({ state: "disabled", enabled: false })]);
    render(<PluginPage param="hello/main" />);
    expect(
      await screen.findByText("This plugin page is not available"),
    ).toBeTruthy();
    expect(document.querySelector("iframe")).toBeNull();
    cleanup();
    resetPlugins();
    serve([plugin()]);
    render(<PluginPage param="hello/nope" />);
    expect(
      await screen.findByText("This plugin page is not available"),
    ).toBeTruthy();
    expect(document.querySelector("iframe")).toBeNull();
  });

  it("does not show a page of a plugin without the ui capability", async () => {
    serve([plugin({ capabilities: ["kv"] })]);
    render(<PluginPage param="hello/main" />);
    expect(
      await screen.findByText("This plugin page is not available"),
    ).toBeTruthy();
  });
});

describe("the bridge", () => {
  async function ready() {
    serve([plugin()]);
    render(<PluginPage param="hello/main" />);
    return frameOf();
  }

  it("answers hello with the plugin's capabilities, the theme and the locale", async () => {
    const { win, replies } = await ready();
    send(win, call("1", "hello"));
    await waitFor(() => expect(replies).toHaveLength(1));
    const r = replies[0] as {
      id: string;
      result: {
        plugin: { id: string };
        capabilities: string[];
        methods: string[];
        theme: string;
        locale: string;
        tokens: object;
      };
    };
    expect(r.id).toBe("1");
    expect(r.result.plugin.id).toBe("hello");
    expect(r.result.capabilities).toEqual(["ui", "kv", "job.read"]);
    expect(r.result.theme).toMatch(/^(light|dark)$/);
    expect(r.result.locale).toBe("en");
    expect(r.result.tokens).toBeTypeOf("object");
    // Only the methods the capabilities allow are offered.
    expect(r.result.methods).toContain("storage.get");
    expect(r.result.methods).toContain("jobs.get");
    expect(r.result.methods).not.toContain("jobs.change");
    expect(r.result.methods).not.toContain("http.fetch");
  });

  it("tells the page when the theme changes, and not when it is set again to what it was", async () => {
    document.documentElement.dataset.theme = "dark";
    const { win, replies } = await ready();
    send(win, call("h", "hello"));
    await waitFor(() => expect(replies).toHaveLength(1));
    // Setting the attribute to the value it has is a mutation but not a change: nothing is pushed.
    document.documentElement.setAttribute("data-theme", "dark");
    await act(async () => {
      await Promise.resolve();
    });
    expect(replies).toHaveLength(1);
    document.documentElement.setAttribute("data-theme", "light");
    await waitFor(() => expect(replies).toHaveLength(2));
    expect(replies[1]).toMatchObject({
      gonzbd: 1,
      event: "theme",
      data: { theme: "light" },
    });
  });

  it("runs an allowed call through the server and returns its result", async () => {
    const { win, replies } = await ready();
    send(win, call("a1", "storage.get", { key: "k" }));
    await waitFor(() => expect(replies).toHaveLength(1));
    expect(replies[0]).toMatchObject({
      gonzbd: 1,
      id: "a1",
      result: { op: "kv.get", found: true, value: "stored" },
    });
    const sent = bridgeCalls();
    expect(sent).toHaveLength(1);
    expect(sent[0]!.method).toBe("POST");
    expect(JSON.parse(String(sent[0]!.body))).toEqual({
      op: "kv.get",
      args: { key: "k" },
    });
  });

  it("refuses a method the plugin has no capability for, without calling the server", async () => {
    const { win, replies } = await ready();
    for (const [i, m] of [
      "jobs.change",
      "http.fetch",
      "storage.set",
    ].entries()) {
      // storage.set is allowed (kv); the other two are not.
      send(win, call(`d${i}`, m, { key: "k" }));
    }
    await waitFor(() => expect(replies).toHaveLength(3));
    const by = Object.fromEntries(
      (
        replies as { id: string; error?: { code: string }; result?: unknown }[]
      ).map((r) => [r.id, r]),
    );
    expect(by.d0!.error?.code).toBe("capability_denied");
    expect(by.d1!.error?.code).toBe("capability_denied");
    expect(by.d2!.result).toBeTruthy();
    expect(bridgeCalls().map((c) => JSON.parse(String(c.body)).op)).toEqual([
      "kv.set",
    ]);
  });

  it("carries a server refusal to the page with its code", async () => {
    serve([plugin()], {
      "POST /api/v1/plugins/hello/bridge": () =>
        new Response(JSON.stringify({ error: "nope", reason: "host_denied" }), {
          status: 403,
        }),
    });
    render(<PluginPage param="hello/main" />);
    const { win, replies } = await frameOf();
    send(win, call("e1", "storage.get", { key: "k" }));
    await waitFor(() => expect(replies).toHaveLength(1));
    expect(replies[0]).toMatchObject({
      id: "e1",
      error: { code: "host_denied", message: "nope" },
    });
  });

  it("answers requests on the port only: a message posted to the window is ignored, whoever posts it", async () => {
    const { win, replies } = await ready();
    const other = document.createElement("iframe");
    document.body.appendChild(other);
    // The frame's own window, another window, the page itself, any origin: nothing is answered.
    for (const origin of [
      "null",
      "https://evil.example",
      window.location.origin,
    ]) {
      sendWindow(win, call("w1", "hello"), origin);
      sendWindow(win, call("w2", "storage.get", { key: "k" }), origin);
    }
    sendWindow(other.contentWindow, call("w3", "hello"));
    sendWindow(window, call("w4", "hello"));
    sendWindow(null, call("w5", "hello"));
    await act(async () => {
      await new Promise((r) => setTimeout(r, 20));
    });
    expect(replies).toEqual([]);
    expect(bridgeCalls()).toHaveLength(0);
    // The init is the one message the window got, and it carries the only port.
    expect(windowPosts.get(win)).toEqual([
      { gonzbd: "gonzbd:init", version: 1 },
    ]);
    // On the port, a request of the wrong shape is ignored without a reply: wrong protocol, no id, an
    // id that is not text or number, an object as id, something that is no object.
    send(win, { ...call("x6", "hello"), gonzbd: 2 });
    send(win, { gonzbd: 1, method: "hello" });
    send(win, { gonzbd: 1, id: { a: 1 }, method: "hello" });
    send(win, "hello");
    send(win, null);
    // The port is still answered after all that.
    send(win, call("ok", "locale.get"));
    await waitFor(() => expect(replies).toHaveLength(1));
    expect(replies[0]).toMatchObject({ id: "ok", result: { locale: "en" } });
    expect(bridgeCalls()).toHaveLength(0);
  });

  it("gives no port to a document the frame navigated to itself, and closes the old one, until the interface sets the address again", async () => {
    const two = plugin();
    two.ui!.pages!.push({
      id: "other",
      title: { en: "Hello page two" },
      entry: "two.html",
    });
    serve([two]);
    const view = render(<PluginPage param="hello/main" />);
    const { frame, win, replies } = await frameOf();
    // The document the interface asked for has its port.
    send(win, call("a", "locale.get"));
    await waitFor(() => expect(replies).toHaveLength(1));
    expect(windowPosts.get(win)).toHaveLength(1);

    // The page navigated its own frame (another plugin's page, a link, a redirect): another load. The
    // new document is sent no port, and the old port is closed: a late request on it is not answered.
    fireEvent.load(frame);
    send(win, call("b", "hello"));
    send(win, call("c", "jobs.get", { id: "1" }));
    sendWindow(win, call("d", "storage.get", { key: "k" }));
    await act(async () => {
      await new Promise((r) => setTimeout(r, 20));
    });
    expect(windowPosts.get(win)).toHaveLength(1); // no second init
    expect(replies).toHaveLength(1);
    expect(bridgeCalls()).toHaveLength(0);
    // Nothing is pushed to it either.
    document.documentElement.setAttribute("data-theme", "light");
    await act(async () => {
      await new Promise((r) => setTimeout(r, 20));
    });
    expect(replies).toHaveLength(1);

    // The interface sets the address (another page): a new port for that document.
    view.rerender(<PluginPage param="hello/other" />);
    const frame2 = (await screen.findByTitle(
      /Hello page two/,
    )) as HTMLIFrameElement;
    const page2 = await attachPage(frame2);
    send(page2.win, call("e", "locale.get"));
    await waitFor(() => expect(page2.replies).toHaveLength(1));
  });

  it("answers an unknown method and bad params with an error, and does not reach the server", async () => {
    const { win, replies } = await ready();
    send(win, call("m1", "settings.get"));
    send(win, call("m2", "storage.get", [1, 2]));
    send(win, call("m3", "__proto__"));
    await waitFor(() => expect(replies).toHaveLength(3));
    const codes = Object.fromEntries(
      (replies as { id: string; error: { code: string } }[]).map((r) => [
        r.id,
        r.error.code,
      ]),
    );
    expect(codes).toEqual({
      m1: "unknown_method",
      m2: "bad_request",
      m3: "unknown_method",
    });
    expect(bridgeCalls()).toHaveLength(0);
  });

  it("opens a screen of the interface for navigate, and nothing else", async () => {
    const { win, replies } = await ready();
    send(win, call("n1", "navigate", { path: "queue" }));
    await waitFor(() => expect(window.location.hash).toBe("#/queue"));
    for (const [i, bad] of [
      "https://evil.example/",
      "//evil.example",
      "javascript:alert(1)",
      "../x",
      "queue/../../x",
      "",
    ].entries()) {
      send(win, call(`n${i + 2}`, "navigate", { path: bad }));
    }
    await waitFor(() => expect(replies).toHaveLength(7));
    const errs = (replies as { id: string; error?: { code: string } }[]).filter(
      (r) => r.id !== "n1",
    );
    expect(errs.every((r) => r.error?.code === "bad_request")).toBe(true);
    expect(window.location.hash).toBe("#/queue");
  });

  it("opens a web address for open, in a tab with no opener, and nothing else", async () => {
    const open = vi.spyOn(window, "open").mockReturnValue(null);
    const { win, replies } = await ready();
    send(
      win,
      call("o1", "open", { url: "https://indexer.example/search?q=a" }),
    );
    await waitFor(() => expect(replies).toHaveLength(1));
    expect(open).toHaveBeenCalledWith(
      "https://indexer.example/search?q=a",
      "_blank",
      "noopener,noreferrer",
    );
    for (const [i, bad] of [
      "javascript:alert(1)",
      "data:text/html,x",
      "//evil.example",
      "https://user:pw@evil.example/",
      "/api/v1/queue",
      "x".repeat(2001),
      "",
    ].entries()) {
      send(win, call(`o${i + 2}`, "open", { url: bad }));
    }
    await waitFor(() => expect(replies).toHaveLength(8));
    const errs = (replies as { id: string; error?: { code: string } }[]).filter(
      (r) => r.id !== "o1",
    );
    expect(errs.every((r) => r.error?.code === "bad_request")).toBe(true);
    expect(open).toHaveBeenCalledTimes(1);
    open.mockRestore();
  });

  it("limits the calls that wait for an answer", async () => {
    let release: () => void = () => {};
    const gate = new Promise<void>((r) => {
      release = r;
    });
    serve([plugin()], {
      "POST /api/v1/plugins/hello/bridge": async () => {
        await gate;
        return { result: {} };
      },
    });
    // mockApi handlers are sync; wrap the stub so the answer waits.
    const slow = vi.fn(async (input: string | URL, init?: RequestInit) => {
      if (String(input).includes("/bridge")) await gate;
      return api.fetch(input, init);
    });
    vi.stubGlobal("fetch", slow);
    render(<PluginPage param="hello/main" />);
    const { win, replies } = await frameOf();
    for (let i = 0; i < 10; i++)
      send(win, call(`p${i}`, "storage.get", { key: "k" }));
    await waitFor(() => expect(replies).toHaveLength(2));
    expect(
      (replies as { error: { code: string } }[]).every(
        (r) => r.error.code === "limit",
      ),
    ).toBe(true);
    release();
    await waitFor(() => expect(replies).toHaveLength(10));
  });
});

describe("panels", () => {
  it("shows the panels of a slot with the plugin's name, tells the plugin which job, and honours resize", async () => {
    serve([plugin()]);
    render(<PluginPanels slot="job-detail" context={{ job: "j-7" }} />);
    const frame = (await screen.findByTitle(/Side panel/)) as HTMLIFrameElement;
    expect(frame.getAttribute("sandbox")).toBe("allow-scripts");
    expect(frame.getAttribute("src")).toMatch(
      /plugin-ui\/hello\/panels\/side\.html/,
    );
    expect(frame.style.height).toBe("150px");
    expect(screen.getByText("Plugin: Hello plugin")).toBeTruthy();
    const { win, replies } = await attachPage(frame);
    send(win, call("h", "hello"));
    send(win, call("r", "resize", { height: 320 }));
    await waitFor(() => expect(replies).toHaveLength(2));
    expect(
      (replies[0] as { result: { context: object } }).result.context,
    ).toEqual({
      job: "j-7",
    });
    await waitFor(() => expect(frame.style.height).toBe("320px"));
    // A page without anything to ask for cannot make a panel taller than the limit.
    send(win, call("r2", "resize", { height: 99999 }));
    await waitFor(() => expect(frame.style.height).toBe("1200px"));
  });

  it("shows nothing for another slot, for a plugin that is off, or without the ui capability", async () => {
    serve([
      plugin({ state: "disabled", enabled: false }),
      plugin({ id: "other", capabilities: ["kv"] }),
    ]);
    const { container } = render(<PluginPanels slot="job-detail" />);
    await waitFor(() => expect(api.calls.length).toBeGreaterThan(0));
    expect(container.querySelector("iframe")).toBeNull();
    cleanup();
    resetPlugins();
    serve([plugin()]);
    const second = render(<PluginPanels slot="dashboard" />);
    await waitFor(() => expect(api.calls.length).toBeGreaterThan(0));
    expect(second.container.querySelector("iframe")).toBeNull();
  });
});

describe("the route", () => {
  it("is #/plugins/<plugin>/<page> and the menu entry opens it", () => {
    // Fails if the address of a plugin page is not the one the manifest documents, or does not round-trip.
    expect(hrefFor("plugin", "hello/main")).toBe("#/plugins/hello/main");
    expect(parseHash("#/plugins/hello/main")).toEqual({
      route: "plugin",
      param: "hello/main",
    });
    expect(menuItems([plugin()]).map((m) => [m.id, m.param])).toEqual([
      ["plugin:hello:main", "hello/main"],
    ]);
    expect(menuItems([plugin({ state: "disabled", enabled: false })])).toEqual(
      [],
    );
    expect(menuItems([plugin({ capabilities: ["kv"] })])).toEqual([]);
  });
});
