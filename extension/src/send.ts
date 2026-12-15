// Sending links to gonzbd and turning the answer into a message for the user.

import { ApiError, GonzbdClient, type Fetch, type SendResult } from "./api.ts";
import { classifyLink } from "./classify.ts";
import { hasHostPermission } from "./permissions.ts";
import { isConfigured, type Settings } from "./settings.ts";

/** A message of _locales and its substitutions. */
export interface Outcome {
  ok: boolean;
  key: string;
  subs: string[];
}

function fromResult(r: SendResult): Outcome {
  if (r.added > 0) return { ok: true, key: "sent", subs: [String(r.added)] };
  if (r.unsupported > 0) return { ok: false, key: "unsupported", subs: [] };
  if (r.duplicates > 0) return { ok: false, key: "duplicate", subs: [] };
  return { ok: false, key: "invalid", subs: [r.reason] };
}

export function fromError(e: unknown): Outcome {
  if (e instanceof ApiError) {
    switch (e.code) {
      case "address":
        return { ok: false, key: "errAddress", subs: [e.message] };
      case "network":
        return { ok: false, key: "errNetwork", subs: [] };
      case "unauthorized":
        return { ok: false, key: "errUnauthorized", subs: [] };
      case "forbidden":
        return { ok: false, key: "errForbidden", subs: [] };
      case "bad_response":
        return { ok: false, key: "errBadResponse", subs: [] };
      default:
        return {
          ok: false,
          key: "errServer",
          subs: [String(e.status), e.message],
        };
    }
  }
  return { ok: false, key: "errNetwork", subs: [] };
}

/**
 * submitLinks sends links to gonzbd. Links that are not http(s) or magnet are
 * dropped; nothing else of the page is read or sent.
 */
export async function submitLinks(
  links: string[],
  category: string | undefined,
  settings: Settings,
  fetchImpl?: Fetch,
): Promise<Outcome> {
  if (!isConfigured(settings))
    return { ok: false, key: "notConfigured", subs: [] };
  const usable = links
    .map((l) => classifyLink(l))
    .filter((c) => c.kind !== "unsupported");
  if (usable.length === 0) return { ok: false, key: "nothingToSend", subs: [] };
  try {
    if (!(await hasHostPermission(settings.address))) {
      return { ok: false, key: "noPermission", subs: [] };
    }
    const client = new GonzbdClient(settings.address, settings.key, fetchImpl);
    return fromResult(
      await client.send(
        usable.map((c) => c.url),
        category,
      ),
    );
  } catch (e) {
    return fromError(e);
  }
}
