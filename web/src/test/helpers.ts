import { vi } from "vitest";

/** Stand-in for EventSource that tests drive by hand. */
export class FakeEventSource {
  static instances: FakeEventSource[] = [];
  static reset() {
    FakeEventSource.instances = [];
  }
  static get last(): FakeEventSource {
    return FakeEventSource.instances[FakeEventSource.instances.length - 1]!;
  }

  closed = false;
  onerror: (() => void) | null = null;
  private listeners = new Map<string, ((e: MessageEvent<string>) => void)[]>();

  url: string;
  constructor(url: string) {
    this.url = url;
    FakeEventSource.instances.push(this);
  }
  addEventListener(name: string, fn: (e: MessageEvent<string>) => void) {
    this.listeners.set(name, [...(this.listeners.get(name) ?? []), fn]);
  }
  close() {
    this.closed = true;
  }
  /** Delivers a named event with a JSON payload. */
  emit(name: string, data: unknown) {
    const e = { data: JSON.stringify(data) } as MessageEvent<string>;
    for (const fn of this.listeners.get(name) ?? []) fn(e);
  }
  fail() {
    this.onerror?.();
  }
}

export const session = {
  authenticated: true,
  setupRequired: false,
  username: "admin",
  csrfToken: "tok",
};

export type Handler = (req: {
  url: URL;
  init: RequestInit | undefined;
}) => unknown;

export interface Call {
  method: string;
  path: string;
  search: string;
  body: string | FormData | null;
  headers: Record<string, string>;
}

/**
 * A fetch mock routed on "METHOD /path". A handler returns the JSON body, or a
 * Response for a specific status. Unrouted calls answer 404 so a missing
 * endpoint shows up as a test failure instead of hanging.
 */
export function mockApi(routes: Record<string, Handler | unknown>) {
  const calls: Call[] = [];
  const fn = vi.fn(async (input: string | URL, init?: RequestInit) => {
    const url = new URL(String(input), "http://localhost/");
    const method = (init?.method ?? "GET").toUpperCase();
    calls.push({
      method,
      path: url.pathname,
      search: url.search,
      body: (init?.body as string | FormData | undefined) ?? null,
      headers: (init?.headers as Record<string, string>) ?? {},
    });
    const route = routes[`${method} ${url.pathname}`];
    if (route === undefined) {
      return new Response(JSON.stringify({ error: "not routed" }), {
        status: 404,
      });
    }
    const out =
      typeof route === "function" ? (route as Handler)({ url, init }) : route;
    if (out instanceof Response) return out;
    return new Response(JSON.stringify(out), { status: 200 });
  });
  return { fetch: fn, calls };
}
