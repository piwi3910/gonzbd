// The client for gonzbd's native API (/api/v1). It sends the key in the
// X-Api-Key header and never in a URL.

import { classifyLink } from "./classify.ts";

export type Fetch = typeof fetch;

export interface Category {
  name: string;
}

export type ErrorCode =
  | "address" // the configured address is not usable
  | "network" // gonzbd could not be reached
  | "unauthorized" // 401: the key is unknown
  | "forbidden" // 403: the key's scope does not allow the call
  | "server" // another HTTP error
  | "bad_response"; // an answer that is not what the API documents

export class ApiError extends Error {
  readonly code: ErrorCode;
  readonly status: number;
  constructor(code: ErrorCode, message: string, status = 0) {
    super(message);
    this.name = "ApiError";
    this.code = code;
    this.status = status;
  }
}

/** The outcome of sending one or more links. */
export interface SendResult {
  /** Links that became a job. */
  added: number;
  duplicates: number;
  /** Links gonzbd cannot take yet (magnet and .torrent). */
  unsupported: number;
  invalid: number;
  /** The first reason gonzbd gave for a link that was not added. */
  reason: string;
}

export interface ConnectionInfo {
  /** The key may list categories (an NZB-only key may not). */
  canListCategories: boolean;
  categories: string[];
}

/**
 * normalizeBase checks the configured address: http or https, no credentials,
 * no query. A path (gonzbd behind a reverse proxy at /gonzbd) is kept; the
 * trailing slash is dropped. Returns the address and its origin.
 */
export function normalizeBase(input: string): { base: string; origin: string } {
  let u: URL;
  try {
    u = new URL(input.trim());
  } catch {
    throw new ApiError("address", "not a valid address");
  }
  if (u.protocol !== "http:" && u.protocol !== "https:") {
    throw new ApiError(
      "address",
      "the address must start with http:// or https://",
    );
  }
  if (u.username || u.password) {
    throw new ApiError(
      "address",
      "the address must not contain a user name or password",
    );
  }
  const path = u.pathname.replace(/\/+$/, "");
  return { base: u.origin + path, origin: u.origin };
}

interface ErrorBody {
  error?: string;
  detail?: string;
  reason?: string;
}

export class GonzbdClient {
  private readonly base: string;
  private readonly key: string;
  private readonly fetchImpl: Fetch;

  constructor(
    address: string,
    key: string,
    fetchImpl: Fetch = fetch.bind(globalThis),
  ) {
    this.base = normalizeBase(address).base;
    this.key = key;
    this.fetchImpl = fetchImpl;
  }

  private async call(path: string, init: RequestInit): Promise<Response> {
    const headers = new Headers(init.headers);
    headers.set("X-Api-Key", this.key);
    headers.set("Accept", "application/json");
    let res: Response;
    try {
      res = await this.fetchImpl(this.base + path, {
        ...init,
        headers,
        credentials: "omit",
        redirect: "error",
      });
    } catch {
      throw new ApiError("network", "gonzbd could not be reached");
    }
    return res;
  }

  private static async errorOf(res: Response): Promise<ApiError> {
    let body: ErrorBody = {};
    try {
      body = (await res.json()) as ErrorBody;
    } catch {
      // not JSON: the status decides
    }
    const text =
      body.error || body.detail || res.statusText || `HTTP ${res.status}`;
    if (res.status === 401) return new ApiError("unauthorized", text, 401);
    if (res.status === 403) return new ApiError("forbidden", text, 403);
    return new ApiError("server", text, res.status);
  }

  /**
   * test checks the address and the key. POST /jobs/check-duplicates is an add
   * endpoint that stores nothing, so an NZB-only key passes it; the category
   * list then tells whether the key can also read (it can with an add-only
   * key and cannot with an NZB-only key, which sees a 403).
   */
  async test(): Promise<ConnectionInfo> {
    const form = new FormData();
    form.append("url", "https://example.invalid/gonzbd-connection-test.nzb");
    const res = await this.call("/api/v1/jobs/check-duplicates", {
      method: "POST",
      body: form,
    });
    if (!res.ok) throw await GonzbdClient.errorOf(res);
    try {
      return {
        canListCategories: true,
        categories: await this.listCategories(),
      };
    } catch (e) {
      if (e instanceof ApiError && e.code === "forbidden") {
        return { canListCategories: false, categories: [] };
      }
      throw e;
    }
  }

  /** The category names, without the default category ("*"). */
  async listCategories(): Promise<string[]> {
    const res = await this.call("/api/v1/categories", { method: "GET" });
    if (!res.ok) throw await GonzbdClient.errorOf(res);
    const body = (await res.json().catch(() => null)) as {
      categories?: { name?: unknown }[];
    } | null;
    if (!body || !Array.isArray(body.categories)) {
      throw new ApiError(
        "bad_response",
        "unexpected answer to the category list",
      );
    }
    return body.categories
      .map((c) => (typeof c.name === "string" ? c.name : ""))
      .filter((n) => n !== "" && n !== "*");
  }

  /** One NZB link through the add endpoint of POST /jobs. */
  async addUrl(url: string, category?: string): Promise<SendResult> {
    const form = new FormData();
    form.append("url", url);
    if (category) form.append("category", category);
    const res = await this.call("/api/v1/jobs", { method: "POST", body: form });
    if (res.status === 409) {
      const e = await GonzbdClient.errorOf(res);
      return {
        added: 0,
        duplicates: 1,
        unsupported: 0,
        invalid: 0,
        reason: e.message,
      };
    }
    if (!res.ok) throw await GonzbdClient.errorOf(res);
    return { added: 1, duplicates: 0, unsupported: 0, invalid: 0, reason: "" };
  }

  /** Several links (and magnet or .torrent links, which gonzbd answers as unsupported) through POST /jobs/links. */
  async addLinks(links: string[], category?: string): Promise<SendResult> {
    const body: { links: string[]; category?: string } = { links };
    if (category) body.category = category;
    const res = await this.call("/api/v1/jobs/links", {
      method: "POST",
      headers: { "Content-Type": "application/json" },
      body: JSON.stringify(body),
    });
    if (!res.ok) throw await GonzbdClient.errorOf(res);
    const out = (await res.json().catch(() => null)) as {
      items?: { status?: string; reason?: string }[];
      added?: number;
      duplicates?: number;
      invalid?: number;
      unsupported?: number;
    } | null;
    if (!out || !Array.isArray(out.items)) {
      throw new ApiError("bad_response", "unexpected answer to the link list");
    }
    return {
      added: out.added ?? 0,
      duplicates: out.duplicates ?? 0,
      unsupported: out.unsupported ?? 0,
      invalid: out.invalid ?? 0,
      reason:
        out.items.find((i) => i.status !== "added" && i.reason)?.reason ?? "",
    };
  }

  /**
   * send submits links the way the API intends: a single NZB or plain http
   * link through the URL add endpoint, everything else (several links,
   * magnet, .torrent) through the link list.
   */
  async send(links: string[], category?: string): Promise<SendResult> {
    const first = links[0];
    if (links.length === 1 && first !== undefined) {
      const kind = classifyLink(first).kind;
      if (kind === "nzb" || kind === "http")
        return this.addUrl(first, category);
    }
    return this.addLinks(links, category);
  }
}
