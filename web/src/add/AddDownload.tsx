import {
  useCallback,
  useEffect,
  useRef,
  useState,
  type ChangeEvent,
} from "react";
import { api, ApiError } from "../api/client.ts";
import type { Category, DebridAccount, StorageDir } from "../api/types.ts";
import {
  Accordion,
  Alert,
  Badge,
  Button,
  Icon,
  IconButton,
  Input,
  Modal,
  Select,
  Switch,
  Textarea,
} from "../ds/index.ts";
import { ProtocolChip } from "../v2/index.ts";
import { formatBytes, formatList } from "../format.ts";
import { t } from "../i18n/index.ts";
import { hrefFor } from "../router.ts";
import type { Incoming } from "../shell/incoming.ts";
import {
  routeReasonText,
  routeText,
  checkDuplicates,
  checkHealth,
  previewTorrent,
  dupBadge,
  detectKind,
  asNzbLink,
  asWebFile,
  dupSentence,
  detectedFromInspect,
  fetchCategories,
  healthText,
  inspectSources,
  isLink,
  kindLabel,
  linkLines,
  MAX_ITEMS,
  MAX_LINK_FILE_BYTES,
  MAX_LINKS,
  postProcessOptions,
  ppWords,
  protocolOf,
  priorityOptions,
  serverOrder,
  smartNote,
  submitAll,
  submitLinks,
  takesPassword,
  type CheckItem,
  type Detected,
  type DupAction,
  type FilesState,
  type HealthItem,
  type InspectItem,
  type InspectRoute,
  type ItemOptions,
  type LinkListResult,
  type Source,
} from "./actions.ts";
import { LinkResults } from "./LinkResults.tsx";
import { ForecastBadge, ForecastReasons } from "../forecast/ForecastView.tsx";
import "./add.css";
import { PathInput } from "../ui/PathInput.tsx";
import { usePrefs } from "../prefs/prefs.tsx";
import { TorrentFiles } from "./TorrentFiles.tsx";
import { rich } from "../dashboard/rich.tsx";

/** What the zone takes: files and pasted items, a saved remote source, or a long list of links. */
type Tab = "items" | "remote" | "links";

interface Entry {
  id: number;
  source: Source;
  /** What it is (NZB, torrent, ...), worked out before anything is sent. */
  kind: Detected;
  /** File name, or the URL with its query dropped. */
  label: string;
  size: number;
  check: CheckItem | null;
  checking: boolean;
  /** Why the duplicate check itself failed; the entry can still be sent. */
  checkError: string;
  /** The sampled availability of the NZB on the servers; null until it is known. */
  health: HealthItem | null;
  /** Own category; "" follows the dialog's. */
  cat: string;
  /** Own priority; "" follows the dialog's. */
  prio: string;
  /** Add although it duplicates a job. */
  force: boolean;
  /** The checksum of a web file, verified before it is published; "" for none. */
  checksum: string;
  /**
   * Send to a debrid account (GONZBD-227): null follows the routing (a torrent goes where its category
   * sends torrents, if anywhere), true and false are the user's choice.
   */
  debrid: boolean | null;
  /** For a torrent downloaded by Gonzo: fetch the pieces in order (GONZBD-228). */
  sequential: boolean;
  /** The file list of a torrent and the files chosen from it (GONZBD-250). */
  files: FilesState;
  /** What the server says the item is and which routes it could take (GONZBD-314); null until it answers or when it cannot. */
  inspect: InspectItem | null;
}

let nextId = 1;

const describe = (e: unknown) =>
  e instanceof ApiError
    ? e.detail
      ? `${e.message}: ${e.detail}`
      : e.message
    : e instanceof Error
      ? e.message
      : t("common.somethingWentWrong");

/** Why the file list of a torrent could not be had, in the words of the dialog. */
function filesFailure(err: unknown): FilesState {
  if (err instanceof ApiError && err.status === 503)
    return {
      state: "failed",
      down: true,
      refused: false,
      message: t("add.files.held", { reason: err.detail || err.message }),
    };
  if (err instanceof ApiError && err.status === 504)
    return {
      state: "failed",
      down: false,
      refused: false,
      message: t("add.files.timeout"),
    };
  return {
    state: "failed",
    down: false,
    // The server read the torrent and refused it: adding it would be refused as well.
    refused:
      err instanceof ApiError && (err.status === 400 || err.status === 422),
    message: t("add.files.failed", { error: describe(err) }),
  };
}

/** A URL as shown in a row: no query string, which may hold the indexer key. */
function urlLabel(u: string): string {
  if (/^magnet:/i.test(u)) {
    // The name or the hash only: the trackers may carry a key.
    const q = new URLSearchParams(u.slice(u.indexOf("?") + 1));
    return "magnet:" + (q.get("dn") ?? q.get("xt") ?? "");
  }
  try {
    const p = new URL(u);
    return p.host + p.pathname;
  } catch {
    return u;
  }
}

/** Badge tone of a health verdict: repairable is a warning, likely to fail a problem. */
const HEALTH_TONE: Record<HealthItem["verdict"], "good" | "warn" | "bad"> = {
  healthy: "good",
  repairable: "warn",
  likely_to_fail: "bad",
  unknown: "good",
};

const duplicates = (e: Entry) =>
  e.check != null &&
  !e.check.error &&
  (e.check.matches.length > 0 || e.check.duplicate_of !== undefined);

export interface AddDownloadProps {
  open: boolean;
  onClose: () => void;
  /** Called after the server accepted the jobs. */
  /** refused: NZBs inside archives left out as duplicates; only passed when there are some. */
  onAdded: (count: number, paused: boolean, refused?: number) => void;
  /** Files dropped or URLs pasted outside the dialog; they are added to its list once. */
  incoming?: Incoming | null;
  onIncomingUsed?: () => void;
}

/**
 * The Add download dialog (AddNzb artboard): files of every kind, links and pasted text are recognised per row, NZBs are checked
 * for duplicates as they come in, then sent in one request with per-file
 * category and priority.
 */
export function AddDownload({
  open,
  onClose,
  onAdded,
  incoming,
  onIncomingUsed,
}: AddDownloadProps) {
  const [tab, setTab] = useState<Tab>("items");
  const [entries, setEntries] = useState<Entry[]>([]);
  const [categories, setCategories] = useState<Category[]>([]);
  /** The duplicate action of each category ("" is the default), from the last check. */
  const [dupActions, setDupActions] = useState<Record<string, DupAction>>({});
  const [accounts, setAccounts] = useState<DebridAccount[]>([]);
  /** The categories and the debrid accounts have answered, so where a torrent goes is known. */
  const [routed, setRouted] = useState({ categories: false, accounts: false });
  /** The debrid account of every entry sent to debrid; "" goes by the category's setting. */
  const [debridAccount, setDebridAccount] = useState("");
  const [category, setCategory] = useState("");
  const [priority, setPriority] = useState<string | null>(null);
  const [pp, setPp] = useState("");
  const [password, setPassword] = useState("");
  const [rename, setRename] = useState("");
  const [outputDir, setOutputDir] = useState("");
  const [completeDir, setCompleteDir] = useState("");
  const [paused, setPaused] = useState(false);
  const [busy, setBusy] = useState(false);
  const [error, setError] = useState("");
  const [dragging, setDragging] = useState(false);
  const [urlText, setUrlText] = useState("");
  const [urlError, setUrlError] = useState("");
  const [linkText, setLinkText] = useState("");
  /** The saved remote sources, loaded when the Remote tab is first opened (GONZBD-226). */
  const [remoteOptions, setRemoteOptions] = useState<
    { id: string; name: string }[] | null
  >(null);
  const [remoteError, setRemoteError] = useState("");
  const [remoteId, setRemoteId] = useState("");
  const [remotePath, setRemotePath] = useState("");
  /** What a share left out or could not use; null when nothing was shared. */
  const [shareNote, setShareNote] = useState<{
    unsupported: number;
    empty: boolean;
  } | null>(null);
  const [linkResult, setLinkResult] = useState<LinkListResult | null>(null);
  const linkFile = useRef<HTMLInputElement>(null);
  const input = useRef<HTMLInputElement>(null);
  // Health checks of the files still running; they stop with the dialog.
  const healthAbort = useRef<AbortController | null>(null);
  const inspectAbort = useRef<AbortController | null>(null);
  // The file lists of torrents still being asked for; they stop with the dialog or when a row goes.
  const lookups = useRef(new Map<number, AbortController>());
  const stopLookup = useCallback((id: number) => {
    lookups.current.get(id)?.abort();
    lookups.current.delete(id);
  }, []);
  useEffect(() => {
    if (open) return;
    healthAbort.current?.abort();
    healthAbort.current = null;
    inspectAbort.current?.abort();
    inspectAbort.current = null;
    for (const id of [...lookups.current.keys()]) stopLookup(id);
  }, [open, stopLookup]);
  useEffect(
    () => () => {
      for (const ctl of lookups.current.values()) ctl.abort();
    },
    [],
  );
  const { prefs, loaded: prefsLoaded } = usePrefs();
  // The instance default for "Start paused" (GONZBD-313) is the box's starting state at each opening.
  useEffect(() => {
    if (!open) return;
    let live = true;
    api<{ start_paused_default?: boolean }>("/api/v1/settings/general").then(
      (g) => {
        if (live) setPaused(g.start_paused_default ?? false);
      },
      () => undefined,
    );
    return () => {
      live = false;
    };
  }, [open]);
  useEffect(() => () => healthAbort.current?.abort(), []);
  useEffect(() => {
    if (open) return;
    setLinkResult(null);
    setLinkText("");
  }, [open]);

  useEffect(() => {
    if (tab !== "remote" || remoteOptions !== null) return;
    api<{ sources?: { id: string; name: string }[] }>(
      "/api/v1/remote-sources",
    ).then(
      (r) => {
        const list = r.sources ?? [];
        setRemoteOptions(list);
        setRemoteId((cur) => cur || list[0]?.id || "");
      },
      // Not an admin, or the build has none: the tab says so instead of listing sources.
      () => {
        setRemoteError(t("add.remote.loadFailed"));
        setRemoteOptions((cur) => cur ?? []);
      },
    );
  }, [tab, remoteOptions]);

  useEffect(() => {
    // Where the custom output folder lives; without it the hint is generic.
    api<{ dirs: StorageDir[] }>("/api/v1/storage").then(
      (r) =>
        setCompleteDir(r.dirs?.find((d) => d.role === "complete")?.path ?? ""),
      () => undefined,
    );
  }, []);

  useEffect(() => {
    // Without the categories endpoint the form still works with the default.
    fetchCategories()
      .then(
        (c) => setCategories(c ?? []),
        () => undefined,
      )
      .finally(() => setRouted((r) => ({ ...r, categories: true })));
  }, []);

  useEffect(() => {
    // Without the debrid endpoint (or without an account) the form has no debrid choice.
    api<{ accounts?: DebridAccount[] }>("/api/v1/settings/debrid-accounts")
      .then(
        (r) => setAccounts(r.accounts ?? []),
        () => undefined,
      )
      .finally(() => setRouted((r) => ({ ...r, accounts: true })));
  }, []);

  const patch = useCallback(
    (id: number, p: Partial<Entry>) =>
      setEntries((es) => es.map((e) => (e.id === id ? { ...e, ...p } : e))),
    [],
  );

  const addSources = useCallback(
    (sources: Source[]) => {
      if (sources.length === 0) return;
      setError("");
      const room = MAX_ITEMS - entries.length;
      if (sources.length > room) {
        setError(
          t("add.dialog.tooMany", { max: MAX_ITEMS, room: Math.max(0, room) }),
        );
        sources = sources.slice(0, Math.max(0, room));
        if (sources.length === 0) return;
      }
      const fresh: Entry[] = sources.map((source) => {
        const kind = detectKind(source);
        return {
          id: nextId++,
          source,
          kind,
          label:
            source.kind === "file"
              ? source.file.name
              : source.kind === "url"
                ? urlLabel(source.url)
                : source.label,
          size: source.kind === "file" ? source.file.size : 0,
          check: null,
          // Every kind with a downloader is checked for duplicates (an NZB by content, a torrent by info
          // hash, a link by address); the picked remote file has no address to check.
          checking: kind.supported && source.kind !== "remote",
          checksum: "",
          debrid: null,
          sequential: false,
          files: { state: "idle" },
          inspect: null,
          checkError: "",
          health: null,
          cat: "",
          prio: "",
          force: false,
        };
      });
      setEntries((es) => [...es, ...fresh]);
      // The server answers in its own order: files, then URLs.
      const ordered = serverOrder(
        fresh.filter((e) => e.kind.supported && e.source.kind !== "remote"),
      );
      // The availability check runs next to the duplicate check; it never
      // holds back the buttons, and a failed one just leaves no health figure.
      // Only an NZB has articles to sample.
      const nzbs = ordered.filter((e) => e.kind.kind === "nzb");
      if (nzbs.length > 0) {
        const ctl = (healthAbort.current ??= new AbortController());
        checkHealth(
          nzbs.map((e) => e.source),
          ctl.signal,
        ).then(
          (items) =>
            setEntries((es) =>
              es.map((e) => {
                const at = nzbs.findIndex((o) => o.id === e.id);
                return at < 0 ? e : { ...e, health: items[at] ?? null };
              }),
            ),
          () => undefined,
        );
      }
      if (ordered.length === 0) return;
      // What each item is and the routes it could take (GONZBD-314/315). The duplicate check below stays the
      // authority on duplicates; a failed inspection just leaves the row as the browser worked it out.
      const ictl = (inspectAbort.current ??= new AbortController());
      inspectSources(
        ordered.map((e) => e.source),
        ictl.signal,
      ).then(
        (items) =>
          setEntries((es) =>
            es.map((e) => {
              const at = ordered.findIndex((o) => o.id === e.id);
              const it = at < 0 ? undefined : items[at];
              if (!it) return e;
              // The server's reading of a link wins over the guess from its name.
              const kind =
                it.status === "ok" && it.kind && e.source.kind !== "remote"
                  ? detectedFromInspect(it.kind, e.kind)
                  : e.kind;
              return { ...e, inspect: it, kind };
            }),
          ),
        () => undefined,
      );
      checkDuplicates(ordered.map((e) => e.source)).then(
        ({ items, duplicate_actions }) => {
          setDupActions(duplicate_actions);
          setEntries((es) =>
            es.map((e) => {
              const at = ordered.findIndex((o) => o.id === e.id);
              if (at < 0) return e;
              return { ...e, checking: false, check: items[at] ?? null };
            }),
          );
        },
        (err: unknown) =>
          setEntries((es) =>
            es.map((e) =>
              ordered.some((o) => o.id === e.id)
                ? { ...e, checking: false, checkError: describe(err) }
                : e,
            ),
          ),
      );
    },
    [entries.length],
  );

  const addFiles = useCallback(
    (files: File[]) =>
      addSources(files.map((file): Source => ({ kind: "file", file }))),
    [addSources],
  );

  // Files dropped and URLs pasted while another page was open arrive here.
  const addSourcesRef = useRef(addSources);
  addSourcesRef.current = addSources;
  const usedRef = useRef(onIncomingUsed);
  usedRef.current = onIncomingUsed;
  useEffect(() => {
    if (!open || !incoming) return;
    const shared = incoming.shared;
    if (shared) {
      // From the share sheet (GONZBD-240): links are put in their fields and
      // wait there; only the files, which are read here, are checked.
      setShareNote({ unsupported: shared.unsupported, empty: shared.empty });
      if (shared.urlText) setUrlText(shared.urlText);
      if (shared.linkText) setLinkText(shared.linkText);
      setTab(
        incoming.files.length === 0 && shared.linkText ? "links" : "items",
      );
      addSourcesRef.current(
        incoming.files.map((file): Source => ({ kind: "file", file })),
      );
      usedRef.current?.();
      return;
    }
    setTab("items");
    addSourcesRef.current([
      ...incoming.files.map((file): Source => ({ kind: "file", file })),
      ...incoming.urls.map((url): Source => ({ kind: "url", url })),
    ]);
    usedRef.current?.();
  }, [open, incoming]);

  // While the dialog is open, files dropped anywhere on the page land here
  // (the queue behind it would otherwise upload them without asking).
  const addFilesRef = useRef(addFiles);
  addFilesRef.current = addFiles;
  useEffect(() => {
    if (!open) return;
    const has = (e: DragEvent) =>
      [...(e.dataTransfer?.types ?? [])].includes("Files");
    const over = (e: DragEvent) => {
      if (!has(e)) return;
      e.preventDefault();
      e.stopPropagation();
      setDragging(true);
    };
    const leave = (e: DragEvent) => {
      if (e.relatedTarget === null) setDragging(false);
    };
    const drop = (e: DragEvent) => {
      if (!has(e)) return;
      e.preventDefault();
      e.stopPropagation();
      setDragging(false);
      setTab("items");
      addFilesRef.current([...(e.dataTransfer?.files ?? [])]);
    };
    window.addEventListener("dragover", over, true);
    window.addEventListener("dragleave", leave, true);
    window.addEventListener("drop", drop, true);
    return () => {
      window.removeEventListener("dragover", over, true);
      window.removeEventListener("dragleave", leave, true);
      window.removeEventListener("drop", drop, true);
    };
  }, [open]);

  function onPick(e: ChangeEvent<HTMLInputElement>) {
    addFiles([...(e.target.files ?? [])]);
    e.target.value = "";
  }

  /** Adds what was pasted or typed: an NZB document as a file, else one link per line. False when it holds nothing usable. */
  function addText(text: string, report: boolean): boolean {
    // An NZB document pasted here is taken as a file, so the box takes any text.
    if (/^\s*<(\?xml|nzb)\b/i.test(text)) {
      addFiles([
        new File([text.trim()], `${t("add.paste.name.placeholder")}.nzb`, {
          type: "application/x-nzb",
        }),
      ]);
      setUrlError("");
      setUrlText("");
      return true;
    }
    const lines = text
      .split(/\r?\n/)
      .map((l) => l.trim())
      .filter(Boolean);
    const bad = lines.find((l) => !isLink(l));
    if (lines.length === 0) {
      if (report) setUrlError(t("add.dialog.urlEmpty"));
      return false;
    }
    if (bad) {
      if (report) setUrlError(t("add.dialog.urlBad", { url: urlLabel(bad) }));
      return false;
    }
    setUrlError("");
    setUrlText("");
    addSources(lines.map((url): Source => ({ kind: "url", url })));
    return true;
  }
  const addUrls = () => void addText(urlText, true);

  // Anything pasted while the dialog is open and no text box has the focus is added at once: links, magnets or an
  // NZB document. A paste into a box stays in the box, with its Add button.
  const addTextRef = useRef(addText);
  addTextRef.current = addText;
  useEffect(() => {
    if (!open) return;
    const on = (e: globalThis.ClipboardEvent) => {
      const el = e.target as HTMLElement | null;
      if (el?.closest?.("input, textarea, [contenteditable='true']")) return;
      const text = e.clipboardData?.getData("text") ?? "";
      if (text.trim() && addTextRef.current(text, false)) e.preventDefault();
    };
    window.addEventListener("paste", on);
    return () => window.removeEventListener("paste", on);
  }, [open]);

  function addRemote() {
    const src = remoteOptions?.find((o) => o.id === remoteId);
    if (!src) return;
    const path = remotePath.trim().replace(/^\/+|\/+$/g, "");
    setRemotePath("");
    setTab("items");
    addSources([
      {
        kind: "remote",
        sourceId: src.id,
        path,
        label: t("add.remote.row", {
          source: src.name,
          path: path || t("add.remote.all"),
        }),
      },
    ]);
  }

  // A .txt file of links is read here, in the browser, into the list's text.
  async function onLinkFile(e: ChangeEvent<HTMLInputElement>) {
    const file = e.target.files?.[0];
    e.target.value = "";
    if (!file) return;
    setError("");
    if (file.size > MAX_LINK_FILE_BYTES) {
      setError(t("add.links.fileTooLarge"));
      return;
    }
    try {
      const text = await file.text();
      setLinkText(
        (cur) => (cur.trim() ? cur.replace(/\s*$/, "\n") : "") + text,
      );
    } catch {
      setError(t("add.links.fileUnreadable"));
    }
  }

  async function submitLinkList(startPaused: boolean) {
    if (links.length === 0 || linksOver || busy) return;
    setBusy(true);
    setError("");
    try {
      const result = await submitLinks(linkText, {
        category,
        priority: priority === null ? undefined : Number(priority),
        post_process: pp === "" ? undefined : Number(pp),
        password,
        output_dir: outputDir.trim(),
        start_paused: startPaused || paused,
      });
      setLinkResult(result);
      if (result.ids.length > 0)
        onAdded(result.ids.length, startPaused || paused);
    } catch (e) {
      setError(describe(e));
    } finally {
      setBusy(false);
    }
  }

  const choices = categories.filter((c) => c.name !== "*");
  const catOptions = (inherit: string) => [
    { value: "", label: inherit },
    ...choices.map((c) => ({ value: c.name, label: c.name })),
  ];
  const guessOf = (e: Entry) => e.check?.category_guess ?? "";
  const effCategory = (e: Entry) => e.cat || category || guessOf(e);
  const dupActionOf = (e: Entry): DupAction | undefined =>
    dupActions[effCategory(e)] ?? dupActions[""];

  // Debrid (GONZBD-227): where an entry goes when it is sent to a debrid account.
  const routeOf = (cat: string): string => {
    const own = categories.find((c) => c.name === cat)?.debrid_account ?? "";
    const dflt = categories.find((c) => c.name === "*")?.debrid_account ?? "";
    const id = own === "" && cat !== "*" ? dflt : own;
    return accounts.some((a) => a.id === id) ? id : "";
  };
  const isTorrent = (e: Entry) => e.kind.kind === "torrent";
  const canDebrid = (e: Entry) =>
    accounts.length > 0 &&
    (isTorrent(e) ||
      (e.source.kind === "url" &&
        e.kind.kind !== "remote" &&
        !e.kind.metalink));
  const debridOn = (e: Entry) =>
    canDebrid(e) &&
    (e.debrid ?? (isTorrent(e) && routeOf(effCategory(e)) !== ""));
  const accountOf = (e: Entry) =>
    debridAccount || routeOf(effCategory(e)) || accounts[0]?.id || "";
  // The routes the server lists for an item (GONZBD-315). A torrent with more than one open route lets the
  // person choose between BitTorrent and a debrid service; the others show the route they will take.
  const availableRoutes = (e: Entry): InspectRoute[] =>
    (e.inspect?.routes ?? []).filter(
      (r) => r.available && r.route !== "refuse",
    );
  const selectedRoute = (e: Entry): InspectRoute | undefined =>
    availableRoutes(e).find((r) => r.selected) ?? availableRoutes(e)[0];
  const routePick = (e: Entry) => canDebrid(e) && availableRoutes(e).length > 1;
  const routeValue = (e: Entry): string => {
    const open = availableRoutes(e);
    if (!debridOn(e))
      return (
        open.find((r) => !r.route.startsWith("debrid"))?.route ??
        open[0]?.route ??
        "torrent"
      );
    return open.find((r) => r.route.startsWith("debrid"))?.route ?? "torrent";
  };
  // An item the server says it would refuse for its kind (kind_not_supported) cannot be added.
  const refusedKind = (e: Entry) =>
    e.inspect?.status === "refused" &&
    e.inspect.reason?.code === "kind_not_supported";
  const usable = (e: Entry) =>
    !refusedKind(e) && (debridOn(e) ? accountOf(e) !== "" : e.kind.supported);
  // A torrent whose file list is shown and has no file chosen cannot be added (GONZBD-250).
  const noFiles = (e: Entry) =>
    isTorrent(e) &&
    !debridOn(e) &&
    e.files.state === "ready" &&
    e.files.selected.length === 0;
  const sendable = (e: Entry) =>
    usable(e) &&
    !noFiles(e) &&
    (debridOn(e)
      ? !duplicates(e) || e.force
      : !e.checking && !e.check?.error && (!duplicates(e) || e.force));

  // The file tree of a torrent (GONZBD-250): asked for once the row is in the list, unless the user turned
  // the choice off, and not for a torrent that goes to debrid (that would show the server's address to the swarm).
  const wantFiles = (e: Entry) =>
    prefsLoaded &&
    routed.categories &&
    routed.accounts &&
    prefs.show_torrent_files &&
    isTorrent(e) &&
    usable(e) &&
    !debridOn(e);
  useEffect(() => {
    for (const e of entries) {
      const want = wantFiles(e);
      if (want && e.files.state === "idle") {
        const ctl = new AbortController();
        lookups.current.set(e.id, ctl);
        patch(e.id, {
          files: {
            state: "loading",
            magnet: e.source.kind === "url" && /^magnet:/i.test(e.source.url),
          },
        });
        previewTorrent(e.source, ctl.signal).then(
          (p) => {
            lookups.current.delete(e.id);
            patch(e.id, {
              files: {
                state: "ready",
                preview: p,
                selected: p.files
                  .filter((f) => !f.unwanted)
                  .map((f) => f.index),
              },
            });
          },
          (err: unknown) => {
            if (ctl.signal.aborted) return;
            lookups.current.delete(e.id);
            patch(e.id, { files: filesFailure(err) });
          },
        );
      } else if (!want && e.files.state === "loading") {
        stopLookup(e.id);
        patch(e.id, { files: { state: "idle" } });
      }
    }
  });

  const dups = entries.filter((e) => duplicates(e) && !e.force);
  const forced = entries.filter((e) => duplicates(e) && e.force);
  const toSend = entries.filter(sendable);
  const checking = entries.some((e) => e.checking);
  const listing = entries.some((e) => e.files.state === "loading");
  const unsupported = entries.filter((e) => !usable(e));
  const totalBytes = entries.reduce(
    (n, e) =>
      n +
      (e.check?.error || !usable(e) || debridOn(e)
        ? 0
        : e.check?.bytes || e.size),
    0,
  );

  const links = linkLines(linkText);
  const linkCount = links.length;
  const linkMode = tab === "links";
  const linksOver = links.length > MAX_LINKS;

  // A password applies to an NZB and to an archive; the field is not shown, and nothing is sent, when no row takes one.
  const passwordApplies =
    linkMode ||
    entries.length === 0 ||
    entries.some((e) => takesPassword(e.kind, e.label, debridOn(e)));
  // The debrid account of the dialog only matters when a row can go to debrid.
  const debridApplies =
    accounts.length > 0 &&
    (linkMode || entries.length === 0 || entries.some(canDebrid));

  const linkDescription = (() => {
    if (linkResult)
      return t("add.links.description.done", {
        added: linkResult.ids.length,
        skipped: linkResult.items.filter((i) => !i.id).length,
      });
    if (busy) return t("add.links.description.working", { count: linkCount });
    return linkCount === 0
      ? t("add.links.description.empty")
      : t("add.links.description.ready", { count: linkCount });
  })();

  const fileDescription = (() => {
    if (entries.length === 0) return t("add.dialog.descriptionEmpty");
    if (checking) return t("add.dialog.checking");
    if (listing) return t("add.files.descriptionWaiting");
    const n = entries.filter((e) => usable(e) && !e.check?.error).length;
    return t("add.dialog.ready", { count: n, size: formatBytes(totalBytes) });
  })();
  const description = linkMode ? linkDescription : fileDescription;

  // The level the post-processing menu calls "category default".
  const ppDefault = (() => {
    const names = new Set(toSend.map(effCategory));
    const only = names.size === 1 ? [...names][0]! : "";
    const c = categories.find((x) => x.name === (only || "*"));
    return c && names.size <= 1
      ? t("add.dialog.categoryDefaultWith", { level: ppWords(c.post_process) })
      : t("add.dialog.categoryDefault");
  })();

  async function submit(startPaused: boolean) {
    if (toSend.length === 0 || busy) return;
    setBusy(true);
    setError("");
    const ordered = serverOrder(toSend);
    const items: ItemOptions[] = ordered.map((e) => {
      const it: ItemOptions = { category: effCategory(e) };
      const prio = e.prio || priority;
      if (prio !== null && prio !== "") it.priority = Number(prio);
      if (e.force && duplicates(e)) it.force_duplicate = true;
      if (debridOn(e)) {
        it.debrid = accountOf(e);
      } else if (isTorrent(e)) {
        if (e.sequential) it.sequential = true;
        if (e.files.state === "ready") it.files = e.files.selected;
      } else if (e.kind.kind === "http") {
        it.kind = "http";
        // A Metalink brings its own hashes.
        if (!e.kind.metalink && e.checksum.trim())
          it.checksum = e.checksum.trim();
      }
      // A pasted remote address is matched to its saved source by the server.
      if (e.kind.kind === "remote" && e.source.kind === "url")
        it.kind = "remote";
      if (ordered.length === 1 && rename.trim()) it.name = rename.trim();
      return it;
    });
    try {
      const result = await submitAll(
        ordered.map((e) => e.source),
        items,
        {
          output_dir: outputDir.trim(),
          post_process: pp === "" ? undefined : Number(pp),
          password: passwordApplies ? password : "",
          start_paused: startPaused || paused,
        },
      );
      // An NZB of an archive that copies a job is skipped by the server.
      const got = result?.items ?? [];
      const skipped = got.filter((i) => i.refused).length;
      const archived = got.length > ordered.length;
      const count = archived ? got.length - skipped : ordered.length;
      if (skipped > 0) onAdded(count, startPaused || paused, skipped);
      else onAdded(count, startPaused || paused);
      onClose();
    } catch (e) {
      setError(describe(e));
      setBusy(false);
    }
  }

  const advancedCount = 3;
  const sources = (
    <>
      {tab === "items" && (
        <>
          <div
            className={"gz2-add-zone" + (dragging ? " gz2-add-zone--over" : "")}
            data-testid="dropzone"
          >
            <Icon name="upload" size={22} />
            <div className="gz2-add-zone__text">
              <b>{t("add.zone.title")}</b>
              <span>{t("add.zone.formats", { count: MAX_ITEMS })}</span>
            </div>
            <Button
              variant="secondary"
              size="sm"
              icon="folder-open"
              onClick={() => input.current?.click()}
            >
              {t("add.dropzone.browse")}
            </Button>
            <input
              ref={input}
              type="file"
              accept=".nzb,.gz,.zip,.7z,.rar,.bz2,.torrent,.meta4,.metalink,application/x-nzb,application/x-bittorrent,text/xml"
              multiple
              hidden
              onChange={onPick}
              aria-label={t("add.dropzone.files.aria")}
            />
          </div>
          <div className="gz-add-pane">
            <Textarea
              label={t("add.url.label")}
              mono
              rows={2}
              placeholder={t("add.zone.placeholder")}
              value={urlText}
              error={urlError || undefined}
              hint={
                urlError
                  ? undefined
                  : `${t("add.url.hint")} ${t("add.url.webHint")}`
              }
              onChange={(e) => setUrlText(e.target.value)}
            />
            <Button
              variant="secondary"
              size="sm"
              icon="link"
              disabled={!urlText.trim()}
              onClick={addUrls}
            >
              {t("add.url.add")}
            </Button>
          </div>
        </>
      )}
      {tab === "remote" && (
        <div className="gz-add-pane">
          {remoteOptions === null ? (
            <p className="gz-set-note" role="status">
              {remoteError || t("add.remote.loading")}
            </p>
          ) : remoteOptions.length === 0 ? (
            <p className="gz-set-note">{t("add.remote.none")}</p>
          ) : (
            <>
              <Select
                label={t("add.remote.source")}
                value={remoteId}
                options={remoteOptions.map((o) => ({
                  value: o.id,
                  label: o.name,
                }))}
                onChange={(e) => setRemoteId(e.target.value)}
              />
              <Input
                label={t("add.remote.path")}
                mono
                value={remotePath}
                hint={t("add.remote.path.hint")}
                placeholder="shows/s01"
                onChange={(e) => setRemotePath(e.target.value)}
              />
              <Button
                variant="secondary"
                size="sm"
                icon="folder-down"
                disabled={!remoteId}
                onClick={addRemote}
              >
                {t("add.remote.add")}
              </Button>
            </>
          )}
        </div>
      )}
      {tab === "links" &&
        (linkResult ? (
          <LinkResults result={linkResult} />
        ) : (
          <div className="gz-add-pane">
            <Textarea
              label={t("add.links.label")}
              mono
              rows={6}
              placeholder="https://indexer.example/getnzb/…"
              value={linkText}
              disabled={busy}
              error={
                linksOver
                  ? t("add.links.tooMany", {
                      count: links.length,
                      max: MAX_LINKS,
                    })
                  : undefined
              }
              hint={
                linksOver ? undefined : t("add.links.hint", { max: MAX_LINKS })
              }
              onChange={(e) => setLinkText(e.target.value)}
            />
            <span className="gz-add-linkbar">
              <Button
                variant="secondary"
                size="sm"
                icon="file-text"
                disabled={busy}
                onClick={() => linkFile.current?.click()}
              >
                {t("add.links.file")}
              </Button>
              <input
                ref={linkFile}
                type="file"
                accept=".txt,text/plain"
                hidden
                onChange={(e) => void onLinkFile(e)}
                aria-label={t("add.links.file.aria")}
              />
              <span className="gz-add-sub" aria-live="polite">
                {t("add.links.count", { count: links.length })}
              </span>
            </span>
          </div>
        ))}
      <div
        className="gz2-add-modes"
        role="group"
        aria-label={t("add.modes.aria")}
      >
        <Button
          variant="ghost"
          size="sm"
          icon="folder-sync"
          aria-pressed={tab === "remote"}
          onClick={() => setTab(tab === "remote" ? "items" : "remote")}
        >
          {t("add.tabs.remote")}
        </Button>
        <Button
          variant="ghost"
          size="sm"
          icon="list"
          aria-pressed={tab === "links"}
          onClick={() => setTab(tab === "links" ? "items" : "links")}
        >
          {t("add.tabs.links")}
        </Button>
      </div>
    </>
  );

  return (
    <Modal
      open={open}
      title={t("add.dialog.title")}
      description={description}
      onClose={busy ? undefined : onClose}
      width={760}
      className="gz-add"
      actions={
        linkMode && linkResult ? (
          <>
            <Button variant="ghost" onClick={() => setLinkResult(null)}>
              {t("add.links.back")}
            </Button>
            <Button icon="check" onClick={onClose}>
              {t("add.links.done")}
            </Button>
          </>
        ) : (
          <>
            <Button variant="ghost" disabled={busy} onClick={onClose}>
              {t("common.cancel")}
            </Button>
            <Button
              variant="secondary"
              icon="pause"
              disabled={
                busy ||
                (linkMode
                  ? links.length === 0 || linksOver
                  : checking || listing || toSend.length === 0)
              }
              onClick={() =>
                void (linkMode ? submitLinkList(true) : submit(true))
              }
            >
              {t("add.dialog.addPaused")}
            </Button>
            <Button
              icon="plus"
              disabled={
                busy ||
                (linkMode
                  ? links.length === 0 || linksOver
                  : checking || listing || toSend.length === 0)
              }
              onClick={() =>
                void (linkMode ? submitLinkList(false) : submit(false))
              }
            >
              {linkMode
                ? busy
                  ? t("add.links.adding")
                  : t("add.links.addCount", { count: links.length })
                : t("add.dialog.addCount", { count: toSend.length })}
            </Button>
          </>
        )
      }
    >
      {sources}

      {!linkMode && entries.length > 0 && (
        <ul className="gz-add-list" aria-label={t("add.list.aria")}>
          {entries.map((e) => (
            <li key={e.id} className="gz-add-row">
              <ProtocolChip
                kind={usable(e) ? protocolOf(e.kind, debridOn(e)) : "nzb"}
                iconOnly
              />
              <span className="gz-add-main">
                <span className="gz-mono gz-add-name" title={e.label}>
                  {(e.check?.name || e.inspect?.name) && e.source.kind === "url"
                    ? e.check?.name || e.inspect?.name
                    : e.label}
                </span>
                <span className="gz-add-sub">
                  <span className="gz-chip gz-add-kind">
                    {debridOn(e)
                      ? t("add.kind.viaDebrid", { kind: kindLabel(e.kind) })
                      : kindLabel(e.kind)}
                  </span>{" "}
                  <span
                    className={
                      e.check?.error || e.checkError ? "gz-add-bad" : undefined
                    }
                  >
                    {!usable(e)
                      ? ""
                      : e.check?.error
                        ? e.check.error
                        : e.checkError
                          ? t("add.row.couldNotCheck", { error: e.checkError })
                          : [
                              e.source.kind === "url"
                                ? e.health?.error
                                  ? t("add.row.healthErrorAdd", {
                                      error: e.health.error,
                                    })
                                  : e.inspect?.size
                                    ? `${formatBytes(e.inspect.size)} · ${t("add.row.fetchedWhenAdded")}`
                                    : t("add.row.fetchedWhenAdded")
                                : [
                                    formatBytes(e.check?.bytes || e.size),
                                    e.check?.entries?.length
                                      ? t("add.row.entries", {
                                          count: e.check.entries.length,
                                        })
                                      : "",
                                  ]
                                    .filter(Boolean)
                                    .join(" · "),
                              e.checking
                                ? t("add.row.checking")
                                : guessOf(e)
                                  ? t("add.row.categoryGuess", {
                                      category: guessOf(e),
                                    })
                                  : t("add.row.noGuess"),
                              // A healthy file needs no comment; any other verdict says why.
                              e.health?.health != null &&
                              e.health.verdict !== "healthy"
                                ? e.health.detail
                                : "",
                            ]
                              .filter(Boolean)
                              .join(" · ")}
                  </span>
                </span>
                {e.source.kind === "url" &&
                  e.kind.supported &&
                  (e.kind.kind === "nzb" || e.kind.kind === "http") &&
                  !e.kind.metalink &&
                  !debridOn(e) && (
                    <span className="gz-add-web">
                      <Switch
                        label={t("add.row.webFile")}
                        hint={t("add.row.webFile.hint")}
                        checked={e.kind.kind === "http"}
                        onChange={(ev) =>
                          patch(e.id, {
                            kind: ev.target.checked ? asWebFile : asNzbLink,
                            // A web file is not checked as an NZB; a link switched back is sent as it is.
                            check: null,
                            checking: false,
                            checkError: "",
                            health: null,
                            force: false,
                          })
                        }
                      />
                      {e.kind.kind === "http" && (
                        <Input
                          size="sm"
                          mono
                          aria-label={t("add.row.checksumFor.aria", {
                            name: e.label,
                          })}
                          placeholder={t("add.row.checksum.placeholder")}
                          value={e.checksum}
                          onChange={(ev) =>
                            patch(e.id, { checksum: ev.target.value })
                          }
                        />
                      )}
                    </span>
                  )}
                {isTorrent(e) && !debridOn(e) && (
                  <span className="gz-add-web">
                    <Switch
                      label={t("add.row.sequential")}
                      hint={t("add.row.sequential.hint")}
                      checked={e.sequential}
                      onChange={(ev) =>
                        patch(e.id, { sequential: ev.target.checked })
                      }
                    />
                  </span>
                )}
                {isTorrent(e) && !debridOn(e) && (
                  <TorrentFiles
                    label={e.label}
                    files={e.files}
                    onSelect={(selected) =>
                      patch(e.id, {
                        files:
                          e.files.state === "ready"
                            ? { ...e.files, selected }
                            : e.files,
                      })
                    }
                    onSkip={() => {
                      stopLookup(e.id);
                      patch(e.id, { files: { state: "skipped" } });
                    }}
                    onRetry={() => patch(e.id, { files: { state: "idle" } })}
                  />
                )}
                {routePick(e) && (
                  <span className="gz-add-web gz-add-route">
                    <Select
                      size="sm"
                      aria-label={t("add.row.routeFor.aria", { name: e.label })}
                      value={routeValue(e)}
                      options={availableRoutes(e).map((r) => ({
                        value: r.route,
                        label: routeText(r),
                      }))}
                      onChange={(ev) =>
                        patch(e.id, {
                          debrid: ev.target.value.startsWith("debrid"),
                        })
                      }
                    />
                    <span className="gz-add-sub">
                      {routeReasonText(
                        availableRoutes(e).find(
                          (r) => r.route === routeValue(e),
                        ),
                      )}
                    </span>
                  </span>
                )}
                {!routePick(e) && usable(e) && selectedRoute(e) && (
                  <span className="gz-add-sub gz-add-route">
                    {t("add.row.route", {
                      route: routeText(selectedRoute(e)!),
                    })}
                  </span>
                )}
                {canDebrid(e) && !routePick(e) && !e.inspect?.routes && (
                  <span className="gz-add-web">
                    <Switch
                      label={t("add.row.debrid")}
                      hint={t("add.row.debrid.hint")}
                      checked={debridOn(e)}
                      onChange={(ev) =>
                        patch(e.id, {
                          debrid: ev.target.checked,
                          // A link sent to debrid is not read as an NZB.
                          ...(ev.target.checked && !isTorrent(e)
                            ? {
                                check: null,
                                checking: false,
                                checkError: "",
                                health: null,
                                force: false,
                              }
                            : {}),
                        })
                      }
                    />
                  </span>
                )}
                <span
                  className="gz-add-pick"
                  hidden={(!!e.check?.error && !debridOn(e)) || !usable(e)}
                >
                  <Select
                    size="sm"
                    aria-label={t("add.row.categoryFor.aria", {
                      name: e.label,
                    })}
                    value={e.cat}
                    options={catOptions(
                      category
                        ? t("add.row.categorySame", { category })
                        : t("add.row.categoryAuto"),
                    )}
                    onChange={(ev) => patch(e.id, { cat: ev.target.value })}
                  />
                  <Select
                    size="sm"
                    aria-label={t("add.row.priorityFor.aria", {
                      name: e.label,
                    })}
                    value={e.prio}
                    options={[
                      { value: "", label: t("add.row.priorityDefault") },
                      ...priorityOptions(),
                    ]}
                    onChange={(ev) => patch(e.id, { prio: ev.target.value })}
                  />
                </span>
                {e.health?.forecast && !e.check?.error && (
                  <div className="gz-fc-inline gz-fc-pre">
                    <ForecastBadge forecast={e.health.forecast} />
                    <ForecastReasons
                      forecast={e.health.forecast}
                      name={e.label}
                    />
                  </div>
                )}
                {e.check?.entries && e.check.entries.length > 0 && (
                  <ul
                    className="gz-add-entries"
                    aria-label={t("add.row.entriesIn.aria", { name: e.label })}
                  >
                    {e.check.entries.map((n, i) => (
                      <li
                        key={i}
                        className={n.error ? "gz-add-bad" : undefined}
                      >
                        <span className="gz-mono" title={n.name}>
                          {n.name}
                        </span>
                        <span className="gz-add-sub">
                          {n.error
                            ? n.error
                            : [
                                formatBytes(n.bytes),
                                n.matches[0] ? t("add.row.entryDuplicate") : "",
                              ]
                                .filter(Boolean)
                                .join(" · ")}
                        </span>
                      </li>
                    ))}
                  </ul>
                )}
                {e.check?.smart && !e.check.error && (
                  <span
                    className="gz-add-smart"
                    data-action={dupActionOf(e) ?? "refuse"}
                  >
                    {(() => {
                      const n = smartNote(e.check.smart, dupActionOf(e));
                      return rich(
                        (p) =>
                          t("add.smart.note", {
                            ...p,
                            detail: n.detail,
                            where: n.where,
                            action: n.actionText,
                          }),
                        {
                          job: (
                            <a href={hrefFor("job", e.check.smart.job.id)}>
                              {e.check.smart.job.name}
                            </a>
                          ),
                        },
                      );
                    })()}
                  </span>
                )}
              </span>
              {!usable(e) ? (
                <Badge tone="warn" icon="circle-x">
                  {t("add.kind.notSupported")}
                </Badge>
              ) : debridOn(e) ? null : e.checking ? (
                <Badge tone="neutral">{t("add.badge.checking")}</Badge>
              ) : e.check?.error ? (
                <Badge tone="bad" icon="circle-x">
                  {t("add.badge.notNzb")}
                </Badge>
              ) : duplicates(e) && e.force ? (
                <Badge tone="info" icon="copy">
                  {t("add.badge.addingAgain")}
                </Badge>
              ) : duplicates(e) ? (
                <Badge tone="warn" icon="copy">
                  {e.check?.matches[0]
                    ? dupBadge(e.check.matches[0])
                    : t("add.badge.repeated")}
                </Badge>
              ) : e.health?.health != null ? (
                <Badge tone={HEALTH_TONE[e.health.verdict]} icon="shield-check">
                  {t("add.badge.health", {
                    pct: healthText(e.health.health),
                  })}
                </Badge>
              ) : (
                <Badge tone="good" icon="shield-check">
                  {e.kind.kind === "nzb"
                    ? t("add.badge.valid")
                    : t("add.badge.ready")}
                </Badge>
              )}
              <IconButton
                icon="x"
                label={t("add.row.remove.aria", { name: e.label })}
                disabled={busy}
                onClick={() => {
                  stopLookup(e.id);
                  setEntries((es) => es.filter((x) => x.id !== e.id));
                }}
              />
            </li>
          ))}
        </ul>
      )}

      {!linkMode && dups.length > 0 && (
        <Alert
          tone="warn"
          title={t("add.dups.title", { count: dups.length })}
          action={
            <Button
              size="sm"
              variant="secondary"
              onClick={() =>
                setEntries((es) =>
                  es.map((e) => (duplicates(e) ? { ...e, force: true } : e)),
                )
              }
            >
              {t("add.dups.addAnyway")}
            </Button>
          }
        >
          {dups.map((e) => (
            <span key={e.id} className="gz-add-dup">
              {e.check?.matches[0]
                ? dupSentence(e.check.name || e.label, e.check.matches[0])
                : t("add.dups.twice", { name: e.label })}
              {dups.length === 1 && ` ${t("add.dups.skippedOne")}`}
            </span>
          ))}
          {dups.length > 1 && (
            <span className="gz-add-dup">{t("add.dups.skippedMany")}</span>
          )}
        </Alert>
      )}
      {!linkMode && dups.length === 0 && forced.length > 0 && (
        <Alert
          tone="info"
          title={t("add.forced.title", { count: forced.length })}
          action={
            <Button
              size="sm"
              variant="secondary"
              onClick={() =>
                setEntries((es) => es.map((e) => ({ ...e, force: false })))
              }
            >
              {t("add.forced.skip")}
            </Button>
          }
        >
          {t("add.forced.body")}
        </Alert>
      )}
      {!linkMode && unsupported.length > 0 && (
        <Alert tone="warn" title={t("add.kind.notSupported")}>
          {t("add.kind.unsupportedNote", {
            kinds: formatList([
              ...new Set(unsupported.map((e) => kindLabel(e.kind))),
            ]),
          })}
        </Alert>
      )}
      {shareNote && (
        <Alert tone="info" title={t("add.share.title")}>
          {t("add.share.body")}
          {shareNote.unsupported > 0 && (
            <> {t("add.share.unsupported", { count: shareNote.unsupported })}</>
          )}
          {shareNote.empty && <> {t("add.share.empty")}</>}
        </Alert>
      )}
      {error && (
        <Alert tone="bad" title={t("add.dialog.couldNotAdd")}>
          {error}
        </Alert>
      )}

      {!(linkMode && linkResult) && (
        <>
          <div className="gz-add-grid">
            <Select
              label={t("add.form.category")}
              options={[
                { value: "", label: t("add.form.categoryAuto") },
                ...choices.map((c) => ({ value: c.name, label: c.name })),
              ]}
              value={category}
              hint={t("add.form.categoryHint")}
              onChange={(e) => setCategory(e.target.value)}
            />
            <Select
              label={t("add.form.priority")}
              options={priorityOptions()}
              value={priority ?? "0"}
              onChange={(e) => setPriority(e.target.value)}
            />
            <Select
              label={t("add.form.postProcessing")}
              options={[
                { value: "", label: ppDefault },
                ...postProcessOptions(),
              ]}
              value={pp}
              onChange={(e) => setPp(e.target.value)}
            />
            {debridApplies && (
              <Select
                label={t("add.form.debrid")}
                options={[
                  { value: "", label: t("add.form.debrid.byCategory") },
                  ...accounts.map((a) => ({ value: a.id, label: a.name })),
                ]}
                value={debridAccount}
                hint={t("add.form.debrid.hint")}
                onChange={(e) => setDebridAccount(e.target.value)}
              />
            )}
          </div>
          {passwordApplies && (
            <Input
              label={t("add.form.password")}
              type="password"
              autoComplete="off"
              placeholder={t("add.form.password.placeholder")}
              hint={t("add.form.password.hint", { tag: "{{password}}" })}
              value={password}
              onChange={(e) => setPassword(e.target.value)}
            />
          )}
          <Accordion
            items={[
              {
                id: "adv",
                title: t("add.advanced.title"),
                icon: "sliders-horizontal",
                meta: t("add.advanced.meta", { count: advancedCount }),
                content: (
                  <div className="gz-add-adv">
                    <Input
                      label={t("add.advanced.rename")}
                      value={rename}
                      disabled={linkMode || toSend.length > 1}
                      hint={
                        linkMode || toSend.length > 1
                          ? t("add.advanced.renameMany")
                          : t("add.advanced.renameOne")
                      }
                      onChange={(e) => setRename(e.target.value)}
                    />
                    <PathInput
                      label={t("add.advanced.outputDir")}
                      base={completeDir || undefined}
                      value={outputDir}
                      placeholder={t("add.advanced.outputDir.placeholder")}
                      hint={
                        completeDir
                          ? t("add.advanced.outputDirUnder", {
                              dir: completeDir,
                            })
                          : t("add.advanced.outputDirUnderComplete")
                      }
                      onChange={(e) => setOutputDir(e.target.value)}
                    />
                    <Switch
                      label={t("add.advanced.startPaused")}
                      hint={t("add.advanced.startPaused.hint")}
                      checked={paused}
                      onChange={(e) => setPaused(e.target.checked)}
                    />
                  </div>
                ),
              },
            ]}
          />
        </>
      )}
    </Modal>
  );
}
