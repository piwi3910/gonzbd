import {
  useCallback,
  useEffect,
  useMemo,
  useRef,
  useState,
  type ChangeEvent,
} from "react";
import { api, ApiError } from "../api/client.ts";
import type { Category, StorageDir } from "../api/types.ts";
import {
  Accordion,
  Alert,
  Badge,
  Button,
  Icon,
  IconButton,
  Input,
  Modal,
  SegmentedControl,
  Select,
  Switch,
  Tabs,
  Textarea,
} from "../ds/index.ts";
import { formatBytes } from "../format.ts";
import { hrefFor } from "../router.ts";
import type { Incoming } from "../shell/incoming.ts";
import {
  checkDuplicates,
  checkHealth,
  dupBadge,
  dupSentence,
  fetchCategories,
  healthText,
  MAX_ITEMS,
  POST_PROCESS,
  ppWords,
  PRIORITY_OPTIONS,
  serverOrder,
  smartNote,
  submitAll,
  type CheckItem,
  type DupAction,
  type HealthItem,
  type ItemOptions,
  type Source,
} from "./actions.ts";
import "./add.css";
import { PathInput } from "../ui/PathInput.tsx";

type Tab = "upload" | "url" | "paste";

interface Entry {
  id: number;
  source: Source;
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
}

let nextId = 1;

const describe = (e: unknown) =>
  e instanceof ApiError
    ? e.detail
      ? `${e.message}: ${e.detail}`
      : e.message
    : e instanceof Error
      ? e.message
      : "Something went wrong";

/** A URL as shown in a row: no query string, which may hold the indexer key. */
function urlLabel(u: string): string {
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

const isHttp = (u: string) => /^https?:\/\/\S+$/i.test(u);

const duplicates = (e: Entry) =>
  e.check != null &&
  !e.check.error &&
  (e.check.matches.length > 0 || e.check.duplicate_of !== undefined);

const sendable = (e: Entry) =>
  !e.checking && !e.check?.error && (!duplicates(e) || e.force);

export interface AddNzbProps {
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
 * The Add NZB dialog (AddNzb artboard): files, URLs or pasted NZBs are checked
 * for duplicates as they come in, then sent in one request with per-file
 * category and priority.
 */
export function AddNzb({
  open,
  onClose,
  onAdded,
  incoming,
  onIncomingUsed,
}: AddNzbProps) {
  const [tab, setTab] = useState<Tab>("upload");
  const [entries, setEntries] = useState<Entry[]>([]);
  const [categories, setCategories] = useState<Category[]>([]);
  /** The duplicate action of each category ("" is the default), from the last check. */
  const [dupActions, setDupActions] = useState<Record<string, DupAction>>({});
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
  const [pasteName, setPasteName] = useState("");
  const [pasteText, setPasteText] = useState("");
  const input = useRef<HTMLInputElement>(null);
  // Health checks of the files still running; they stop with the dialog.
  const healthAbort = useRef<AbortController | null>(null);
  useEffect(() => {
    if (open) return;
    healthAbort.current?.abort();
    healthAbort.current = null;
  }, [open]);
  useEffect(() => () => healthAbort.current?.abort(), []);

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
    fetchCategories().then(
      (c) => setCategories(c ?? []),
      () => undefined,
    );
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
          `A request takes at most ${MAX_ITEMS} files and URLs; ${Math.max(0, room)} more fit.`,
        );
        sources = sources.slice(0, Math.max(0, room));
        if (sources.length === 0) return;
      }
      const fresh: Entry[] = sources.map((source) => ({
        id: nextId++,
        source,
        label: source.kind === "file" ? source.file.name : urlLabel(source.url),
        size: source.kind === "file" ? source.file.size : 0,
        check: null,
        checking: true,
        checkError: "",
        health: null,
        cat: "",
        prio: "",
        force: false,
      }));
      setEntries((es) => [...es, ...fresh]);
      // The server answers in its own order: files, then URLs.
      const ordered = serverOrder(fresh);
      // The availability check runs next to the duplicate check; it never
      // holds back the buttons, and a failed one just leaves no health figure.
      if (ordered.length > 0) {
        const ctl = (healthAbort.current ??= new AbortController());
        checkHealth(
          ordered.map((e) => e.source),
          ctl.signal,
        ).then(
          (items) =>
            setEntries((es) =>
              es.map((e) => {
                const at = ordered.findIndex((o) => o.id === e.id);
                return at < 0 ? e : { ...e, health: items[at] ?? null };
              }),
            ),
          () => undefined,
        );
      }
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
    setTab(incoming.files.length > 0 ? "upload" : "url");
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
      setTab("upload");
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

  function addUrls() {
    const lines = urlText
      .split(/\r?\n/)
      .map((l) => l.trim())
      .filter(Boolean);
    const bad = lines.find((l) => !isHttp(l));
    if (lines.length === 0) {
      setUrlError("Enter one http or https URL per line");
      return;
    }
    if (bad) {
      setUrlError(`Not an http or https URL: ${urlLabel(bad)}`);
      return;
    }
    setUrlError("");
    setUrlText("");
    addSources(lines.map((url): Source => ({ kind: "url", url })));
  }

  function addPasted() {
    const text = pasteText.trim();
    if (!text) return;
    const name = (pasteName.trim() || "pasted").replace(/[\\/]/g, "_");
    setPasteText("");
    setPasteName("");
    addFiles([new File([text], `${name}.nzb`, { type: "application/x-nzb" })]);
  }

  const dups = entries.filter((e) => duplicates(e) && !e.force);
  const forced = entries.filter((e) => duplicates(e) && e.force);
  const toSend = entries.filter(sendable);
  const checking = entries.some((e) => e.checking);
  const totalBytes = entries.reduce(
    (n, e) => n + (e.check?.error ? 0 : e.check?.bytes || e.size),
    0,
  );

  const description = useMemo(() => {
    if (entries.length === 0) return "Add NZB files, URLs or a pasted NZB";
    if (checking) return "Checking for duplicates…";
    const n = entries.filter((e) => !e.check?.error).length;
    return `${n} ${n === 1 ? "file" : "files"} ready · ${formatBytes(totalBytes)}`;
  }, [entries, checking, totalBytes]);

  const choices = categories.filter((c) => c.name !== "*");
  const catOptions = (inherit: string) => [
    { value: "", label: inherit },
    ...choices.map((c) => ({ value: c.name, label: c.name })),
  ];
  const guessOf = (e: Entry) => e.check?.category_guess ?? "";
  const effCategory = (e: Entry) => e.cat || category || guessOf(e);
  const dupActionOf = (e: Entry): DupAction | undefined =>
    dupActions[effCategory(e)] ?? dupActions[""];

  // The level the post-processing menu calls "category default".
  const ppDefault = (() => {
    const names = new Set(toSend.map(effCategory));
    const only = names.size === 1 ? [...names][0]! : "";
    const c = categories.find((x) => x.name === (only || "*"));
    return c && names.size <= 1
      ? `Category default: ${ppWords(c.post_process)}`
      : "Category default";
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
          password,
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
      <Tabs
        items={[
          { id: "upload", label: "Upload" },
          { id: "url", label: "From URL" },
          { id: "paste", label: "Paste NZB" },
        ]}
        value={tab}
        onChange={(id) => setTab(id as Tab)}
      />
      {tab === "upload" && (
        <div
          className={"gz-add-drop" + (dragging ? " gz-add-drop--over" : "")}
          data-testid="dropzone"
        >
          <Icon name="upload" size={28} />
          <b>Drop .nzb, .nzb.gz, .zip, .7z or .rar files</b>
          <span>
            or{" "}
            <button
              type="button"
              className="gz-add-link"
              onClick={() => input.current?.click()}
            >
              browse
            </button>{" "}
            · up to {MAX_ITEMS} files at once
          </span>
          <input
            ref={input}
            type="file"
            accept=".nzb,.gz,.zip,.7z,.rar,.bz2,application/x-nzb,text/xml"
            multiple
            hidden
            onChange={onPick}
            aria-label="NZB files"
          />
        </div>
      )}
      {tab === "url" && (
        <div className="gz-add-pane">
          <Textarea
            label="NZB URLs"
            mono
            rows={4}
            placeholder="https://indexer.example/getnzb/…"
            value={urlText}
            error={urlError || undefined}
            hint={
              urlError
                ? undefined
                : "One http or https URL per line. The NZB is fetched when the job is added, so duplicates are matched by name only."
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
            Add URLs
          </Button>
        </div>
      )}
      {tab === "paste" && (
        <div className="gz-add-pane">
          <Input
            label="Name"
            placeholder="pasted"
            value={pasteName}
            onChange={(e) => setPasteName(e.target.value)}
          />
          <Textarea
            label="NZB document"
            mono
            rows={5}
            placeholder='<?xml version="1.0"?><nzb …'
            value={pasteText}
            onChange={(e) => setPasteText(e.target.value)}
          />
          <Button
            variant="secondary"
            size="sm"
            icon="clipboard"
            disabled={!pasteText.trim()}
            onClick={addPasted}
          >
            Add pasted NZB
          </Button>
        </div>
      )}
    </>
  );

  return (
    <Modal
      open={open}
      title="Add NZBs"
      description={description}
      onClose={busy ? undefined : onClose}
      width={640}
      className="gz-add"
      actions={
        <>
          <Button variant="ghost" disabled={busy} onClick={onClose}>
            Cancel
          </Button>
          <Button
            variant="secondary"
            icon="pause"
            disabled={busy || checking || toSend.length === 0}
            onClick={() => void submit(true)}
          >
            Add paused
          </Button>
          <Button
            icon="plus"
            disabled={busy || checking || toSend.length === 0}
            onClick={() => void submit(false)}
          >
            {toSend.length === 1 ? "Add 1 NZB" : `Add ${toSend.length} NZBs`}
          </Button>
        </>
      }
    >
      {sources}

      {entries.length > 0 && (
        <ul className="gz-add-list" aria-label="Files to add">
          {entries.map((e) => (
            <li key={e.id} className="gz-add-row">
              <Icon
                name={e.source.kind === "url" ? "link" : "file-text"}
                size={16}
              />
              <span className="gz-add-main">
                <span className="gz-mono gz-add-name" title={e.label}>
                  {e.check?.name && e.source.kind === "url"
                    ? e.check.name
                    : e.label}
                </span>
                <span className="gz-add-sub">
                  <span
                    className={
                      e.check?.error || e.checkError ? "gz-add-bad" : undefined
                    }
                  >
                    {e.check?.error
                      ? e.check.error
                      : e.checkError
                        ? `Could not check: ${e.checkError}`
                        : [
                            e.source.kind === "url"
                              ? e.health?.error
                                ? `${e.health.error}. You can still add it.`
                                : "fetched when added"
                              : [
                                  formatBytes(e.check?.bytes || e.size),
                                  e.check?.entries?.length
                                    ? `${e.check.entries.length} NZBs, one job each`
                                    : "",
                                ]
                                  .filter(Boolean)
                                  .join(" · "),
                            e.checking
                              ? "checking…"
                              : guessOf(e)
                                ? `category guess: ${guessOf(e)}`
                                : "no category guess",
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
                <span className="gz-add-pick" hidden={!!e.check?.error}>
                  <Select
                    size="sm"
                    aria-label={`Category for ${e.label}`}
                    value={e.cat}
                    options={catOptions(
                      category ? `Same (${category})` : "Auto",
                    )}
                    onChange={(ev) => patch(e.id, { cat: ev.target.value })}
                  />
                  <Select
                    size="sm"
                    aria-label={`Priority for ${e.label}`}
                    value={e.prio}
                    options={[
                      { value: "", label: "Default" },
                      ...PRIORITY_OPTIONS,
                    ]}
                    onChange={(ev) => patch(e.id, { prio: ev.target.value })}
                  />
                </span>
                {e.check?.entries && e.check.entries.length > 0 && (
                  <ul
                    className="gz-add-entries"
                    aria-label={`NZBs in ${e.label}`}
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
                                n.matches[0]
                                  ? "duplicate of a job in the queue or history"
                                  : "",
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
                      return (
                        <>
                          {n.lead}{" "}
                          <a href={hrefFor("job", e.check.smart.job.id)}>
                            {n.original}
                          </a>{" "}
                          {n.rest}
                        </>
                      );
                    })()}
                  </span>
                )}
              </span>
              {e.checking ? (
                <Badge tone="neutral">Checking</Badge>
              ) : e.check?.error ? (
                <Badge tone="bad" icon="circle-x">
                  Not an NZB
                </Badge>
              ) : duplicates(e) && e.force ? (
                <Badge tone="info" icon="copy">
                  Adding again
                </Badge>
              ) : duplicates(e) ? (
                <Badge tone="warn" icon="copy">
                  {e.check?.matches[0]
                    ? dupBadge(e.check.matches[0])
                    : "Repeated in this list"}
                </Badge>
              ) : e.health?.health != null ? (
                <Badge tone={HEALTH_TONE[e.health.verdict]} icon="shield-check">
                  Health {healthText(e.health.health)}
                </Badge>
              ) : (
                <Badge tone="good" icon="shield-check">
                  Valid NZB
                </Badge>
              )}
              <IconButton
                icon="x"
                label={`Remove file ${e.label}`}
                disabled={busy}
                onClick={() =>
                  setEntries((es) => es.filter((x) => x.id !== e.id))
                }
              />
            </li>
          ))}
        </ul>
      )}

      {dups.length > 0 && (
        <Alert
          tone="warn"
          title={
            dups.length === 1 ? "1 duplicate" : `${dups.length} duplicates`
          }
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
              Add anyway
            </Button>
          }
        >
          {dups.map((e) => (
            <span key={e.id} className="gz-add-dup">
              {e.check?.matches[0]
                ? dupSentence(e.check.name || e.label, e.check.matches[0])
                : `${e.label} is in this list twice.`}
              {dups.length === 1 &&
                " It will be skipped unless you add anyway."}
            </span>
          ))}
          {dups.length > 1 && (
            <span className="gz-add-dup">
              They will be skipped unless you add anyway.
            </span>
          )}
        </Alert>
      )}
      {dups.length === 0 && forced.length > 0 && (
        <Alert
          tone="info"
          title={
            forced.length === 1
              ? "1 duplicate will be added"
              : `${forced.length} duplicates will be added`
          }
          action={
            <Button
              size="sm"
              variant="secondary"
              onClick={() =>
                setEntries((es) => es.map((e) => ({ ...e, force: false })))
              }
            >
              Skip
            </Button>
          }
        >
          They are added although the same download exists.
        </Alert>
      )}
      {error && (
        <Alert tone="bad" title="Could not add the NZBs">
          {error}
        </Alert>
      )}

      <div className="gz-add-grid">
        <Select
          label="Category"
          options={[
            { value: "", label: "Auto from name" },
            ...choices.map((c) => ({ value: c.name, label: c.name })),
          ]}
          value={category}
          hint="Auto uses each file’s guess"
          onChange={(e) => setCategory(e.target.value)}
        />
        <Select
          label="Post-processing"
          options={[{ value: "", label: ppDefault }, ...POST_PROCESS]}
          value={pp}
          onChange={(e) => setPp(e.target.value)}
        />
      </div>
      <div className="gz-add-prio">
        <span>Priority</span>
        <SegmentedControl
          options={[
            { value: "2", label: "Force" },
            { value: "1", label: "High" },
            { value: "0", label: "Normal" },
            { value: "-1", label: "Low" },
          ]}
          value={priority ?? "0"}
          onChange={setPriority}
          block
          aria-label="Priority"
        />
      </div>
      <Input
        label="Archive password"
        type="password"
        autoComplete="off"
        placeholder="From the NZB if present"
        hint="Also read from a {{password}} tag in the file name"
        value={password}
        onChange={(e) => setPassword(e.target.value)}
      />
      <Accordion
        items={[
          {
            id: "adv",
            title: "Advanced",
            icon: "sliders-horizontal",
            meta: `${advancedCount} options`,
            content: (
              <div className="gz-add-adv">
                <Input
                  label="Rename job"
                  value={rename}
                  disabled={toSend.length > 1}
                  hint={
                    toSend.length > 1
                      ? "Renaming applies when one NZB is added"
                      : "Leave empty to use the file name"
                  }
                  onChange={(e) => setRename(e.target.value)}
                />
                <PathInput
                  label="Custom output folder"
                  base={completeDir || undefined}
                  value={outputDir}
                  placeholder="The category's folder"
                  hint={
                    completeDir
                      ? `Under ${completeDir}; applies to every file`
                      : "Under the complete folder; applies to every file"
                  }
                  onChange={(e) => setOutputDir(e.target.value)}
                />
                <Switch
                  label="Start paused"
                  hint="The jobs wait in the queue until you resume them"
                  checked={paused}
                  onChange={(e) => setPaused(e.target.checked)}
                />
              </div>
            ),
          },
        ]}
      />
    </Modal>
  );
}
