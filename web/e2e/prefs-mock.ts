// Mock of the preferences, setup state and search endpoints (GONZBD-140).

export interface MockReply {
  body: unknown;
  status: number;
}

const ok = (body: unknown): MockReply => ({ body, status: 200 });

const defaultCards = [
  { id: "speed", width: "s", hidden: false },
  { id: "remaining", width: "s", hidden: false },
  { id: "downloads", width: "s", hidden: false },
  { id: "throughput", width: "m", hidden: false },
  { id: "storage", width: "s", hidden: false },
  { id: "protocol-volume", width: "m", hidden: false },
  { id: "postprocessing", width: "s", hidden: false },
  { id: "queue", width: "l", hidden: false },
  { id: "recent", width: "s", hidden: false },
  { id: "connections", width: "s", hidden: false },
  { id: "servers", width: "s", hidden: false },
  { id: "server-volume", width: "m", hidden: false },
  { id: "torrent-peers", width: "s", hidden: false },
  { id: "torrent-upload", width: "s", hidden: false },
  { id: "torrent-ratio", width: "s", hidden: false },
  { id: "torrent-seeding", width: "s", hidden: false },
  { id: "debrid-conversions", width: "s", hidden: false },
  { id: "debrid-usage", width: "s", hidden: false },
  { id: "web-transfers", width: "s", hidden: false },
  { id: "web-sources", width: "s", hidden: false },
];

const stepLabels: [string, string][] = [
  ["account", "Admin account"],
  ["protocols", "Protocols chosen"],
  ["server", "A server added and tested"],
  ["torrent", "BitTorrent set up"],
  ["debrid", "A debrid account added"],
  ["remote", "A remote source added"],
  ["web", "Web sites set up"],
  ["storage", "Storage folders checked"],
  ["categories", "Categories"],
  ["apps", "An app connected"],
];
const stepOf: Record<string, string> = {
  nzb: "server",
  torrent: "torrent",
  debrid: "debrid",
  remote: "remote",
  http: "web",
};

/** Only the steps of the protocols chosen are listed, as the server does. */
function setupState(done: string[], protocols: string[]) {
  const wanted = new Set([
    "account",
    "protocols",
    "storage",
    "categories",
    "apps",
    ...protocols.map((p) => stepOf[p]!),
  ]);
  const steps = stepLabels
    .filter(([id]) => wanted.has(id))
    .map(([id, label]) => ({
      id,
      label,
      done: done.includes(id),
      skipped: false,
    }));
  const current = steps.find((s) => !s.done)?.id ?? "";
  // The wizard only opens by itself on a fresh install; the screens that are
  // not the wizard must not be redirected to it.
  return {
    steps,
    current,
    complete: current === "",
    dismissed: false,
    show: false,
    protocols,
  };
}

const searchHits = [
  {
    kind: "action",
    id: "action:pause_all",
    title: "Pause all downloads",
    hint: "P",
    icon: "pause",
  },
  {
    kind: "action",
    id: "action:pause_postprocessing",
    title: "Pause post-processing",
    icon: "wrench",
  },
  {
    kind: "action",
    id: "action:pause_1h",
    title: "Pause for 1 hour",
    icon: "timer",
  },
  {
    kind: "job",
    id: "job:2",
    title: "Podcast.Archive.2026.W49",
    hint: "Paused · 18%",
    icon: "download",
    href: "#/job/2",
  },
  {
    kind: "history",
    id: "job:20",
    title: "Pause.Menu.Sounds.Pack",
    hint: "Completed · 2.5 GB",
    icon: "history",
    href: "#/job/20",
  },
  {
    kind: "setting",
    id: "setting:users:Password and sign-in",
    title: "Password and sign-in",
    hint: "Users",
    icon: "key",
    href: "#/settings/users",
  },
  {
    kind: "setting",
    id: "setting:integrations:Path mapping",
    title: "Path mapping",
    hint: "API access",
    icon: "folder-open",
    href: "#/settings/integrations",
  },
];

/** One mock per page, so a saved layout does not leak into the next test. */
export function createPrefsMock() {
  let prefs: Record<string, unknown> = {
    theme: "system",
    density: "comfortable",
    speed_units: "bytes",
    language: "auto",
    time_range: "1h",
    show_resources: true,
    show_torrent_files: true,
    dashboard: { cards: defaultCards },
  };
  let done = ["account"];
  let protocols: string[] = [];
  return (
    method: string,
    path: string,
    url: URL,
    body: string | null,
  ): MockReply | null => {
    switch (`${method} ${path}`) {
      case "GET /api/v1/me/preferences":
        return ok(prefs);
      case "PUT /api/v1/me/preferences":
        prefs = { ...prefs, ...(JSON.parse(body ?? "{}") as object) };
        return ok(prefs);
      case "GET /api/v1/setup/state":
        return ok(setupState(done, protocols));
      case "PUT /api/v1/setup/state": {
        const b = JSON.parse(body ?? "{}") as {
          protocols?: string[];
          confirmed?: string[];
        };
        if (b.protocols) {
          protocols = b.protocols;
          done = [...new Set([...done, "protocols"])];
        }
        if (b.confirmed) done = [...new Set([...done, ...b.confirmed])];
        return ok(setupState(done, protocols));
      }
      case "POST /api/v1/servers/test":
        done = [...new Set([...done, "server"])];
        return null; // the shared mock answers the test itself
      case "GET /api/v1/search": {
        const q = (url.searchParams.get("q") ?? "").toLowerCase();
        const text = (s: string) => s.toLowerCase().replaceAll(".", " ");
        return ok({
          q,
          results: q
            ? searchHits.filter(
                (h) =>
                  text(h.title).includes(q) || text(h.hint ?? "").includes(q),
              )
            : [],
        });
      }
    }
    return null;
  };
}
