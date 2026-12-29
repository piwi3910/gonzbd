import { t } from "../i18n/index.ts";
import { useEffect, useRef, useState } from "react";
import { api } from "../api/client.ts";
import type { Category, DebridAccount } from "../api/types.ts";
import {
  Badge,
  Button,
  Icon,
  IconButton,
  Input,
  Modal,
  Select,
  SettingsSection,
  Switch,
  TagInput,
} from "../ds/index.ts";
import { useSpeedMode } from "../format.ts";
import { limitPresets } from "../shell/limit.tsx";
import {
  DEFAULT_UNIT,
  defaultFactor,
  trimAmount,
  type SpeedMode,
} from "./units.ts";
import { Box, LoadState, type Push } from "./common.tsx";
import { errorField, errorText, listFrom } from "./helpers.ts";
import { useLoad } from "./hooks.ts";
import {
  DEFAULT_CATEGORY,
  formatCap,
  fullCategory,
  parseCap,
  PP_CHOICES,
  PRIORITIES,
  ppShort,
  priorityLabel,
  priorityTone,
  reorder,
} from "./model.ts";
import {
  checkHint,
  checkPath,
  type StorageCheck,
  type StorageDir,
} from "./StorageSection.tsx";
import type { PostProcessSettings } from "./PostProcessSection.tsx";
import { DUPLICATE_ACTIONS, ENCRYPTED_ACTIONS } from "./UnpackingPolicy.tsx";
import { PathInput } from "../ui/PathInput.tsx";

// The preset caps are the same fixed limits as the header's limit menu, in the
// unit chosen in Appearance; a preset's value is its bytes per second (a
// category cap has no percent of line speed).
const capChoices = (mode: SpeedMode) => [
  { value: "none", label: t("settings.categoriesCard.noCap") },
  ...limitPresets(mode).map((p) => ({
    value: String(p.bytes),
    label: p.label,
  })),
  { value: "custom", label: t("settings.categoriesCard.custom") },
];

/** The select value and custom text a stored cap in bytes per second shows as. */
function capFields(
  bytes: number,
  mode: SpeedMode,
): { capMode: string; cap: string } {
  if (!bytes) return { capMode: "none", cap: "" };
  if (limitPresets(mode).some((p) => p.bytes === bytes))
    return { capMode: String(bytes), cap: "" };
  return {
    capMode: "custom",
    cap: trimAmount(bytes / defaultFactor(mode)),
  };
}

interface Draft {
  isNew: boolean;
  name: string;
  dir: string;
  priority: string;
  post_process: string;
  capMode: string;
  cap: string;
  patterns: string[];
  aliases: string[];
  direct: boolean | null;
  deobfuscate: boolean | null;
  samples: boolean | null;
  hardlink: boolean | null;
  sbl: boolean;
  encrypted: string;
  duplicate: string;
  debrid: string;
  /** TorBox Usenet (GONZBD-296): "" follows the default, else off, fallback or always; and the account. */
  torbox: string;
  torboxAccount: string;
  /** What happens to a torrent the debrid service has not cached, or cannot say about (GONZBD-293). */
  debridUncached: string[];
  debridUnknown: string[];
  /** The accounts after the first, in order: where a job goes when the first fails (GONZBD-295). */
  debridMore: string[];
  /** The seeding limits as typed; empty follows the global setting. */
  seedRatio: string;
  seedMinutes: string;
}

/**
 * The usual route lists (GONZBD-293). The API holds any ordered list of debrid_cached, torrent,
 * debrid_uncached and refuse; the card offers these and shows another list as "custom".
 */
const ROUTE_PRESETS: Record<string, string[]> = {
  "": [],
  anyway: ["debrid_cached", "debrid_uncached"],
  torrent: ["debrid_cached", "torrent"],
  refuse: ["debrid_cached"],
};
const UNKNOWN_PRESETS: Record<string, string[]> = {
  "": [],
  anyway: ["debrid_uncached"],
  torrent: ["torrent"],
  refuse: ["refuse"],
};

function presetOf(list: string[], table: Record<string, string[]>): string {
  const key = list.join(",");
  if (table === ROUTE_PRESETS && key === "debrid_cached,refuse")
    return "refuse"; // the same as the list that ends after debrid_cached
  for (const [k, v] of Object.entries(table)) if (v.join(",") === key) return k;
  return "custom";
}

function listOf(
  preset: string,
  table: Record<string, string[]>,
  current: string[],
): string[] {
  return preset === "custom" ? current : (table[preset] ?? []);
}

const presetLabel = (k: string) =>
  k === "torrent"
    ? t("settings.categoriesCard.debridPolicy.torrent")
    : k === "refuse"
      ? t("settings.categoriesCard.debridPolicy.refuse")
      : t("settings.categoriesCard.debridPolicy.debrid");

const emptyDraft: Draft = {
  isNew: true,
  name: "",
  dir: "",
  priority: "0",
  post_process: "3",
  capMode: "none",
  cap: "",
  patterns: [],
  aliases: [],
  direct: null,
  deobfuscate: null,
  samples: null,
  hardlink: null,
  sbl: false,
  encrypted: "",
  duplicate: "",
  debrid: "",
  torbox: "",
  torboxAccount: "",
  debridUncached: [],
  debridUnknown: [],
  debridMore: [],
  seedRatio: "",
  seedMinutes: "",
};

/** The group a category sends to: the first account and its fallbacks; none for "", "none" or no account. */
const debridGroup = (first: string, more: string[]): string[] =>
  first === "" || first === "none" ? [] : [first, ...more];

const toDraft = (c: Category, mode: SpeedMode): Draft => {
  const f = fullCategory(c);
  return {
    isNew: false,
    name: f.name,
    dir: f.dir,
    priority: String(f.priority),
    post_process: String(f.post_process),
    ...capFields(f.speed_cap, mode),
    patterns: f.match_patterns,
    aliases: f.aliases,
    direct: f.direct_unpack,
    deobfuscate: f.deobfuscate,
    samples: f.remove_samples,
    hardlink: f.hardlink,
    sbl: f.start_before_lower,
    encrypted: f.encrypted_action,
    duplicate: f.duplicate_action,
    debrid: f.debrid_accounts[0] ?? f.debrid_account,
    debridMore: f.debrid_accounts.slice(1),
    torbox: f.torbox_usenet,
    torboxAccount: f.torbox_account,
    debridUncached: f.debrid_routes,
    debridUnknown: f.debrid_unknown_routes,
    seedRatio: f.seed_ratio === null ? "" : String(f.seed_ratio),
    seedMinutes: f.seed_minutes === null ? "" : String(f.seed_minutes),
  };
};

/** What is wrong with the aliases, or "" when they can be saved. */
export function validateAliases(aliases: string[]): string {
  if (aliases.length > 50) return t("settings.categoriesCard.aliases.tooMany");
  const seen = new Set<string>();
  for (const a of aliases) {
    if (a.length > 100)
      return t("settings.categoriesCard.aliases.tooLong", {
        alias: a.slice(0, 20),
      });
    const k = a.toLowerCase();
    if (seen.has(k))
      return t("settings.categoriesCard.aliases.twice", { alias: a });
    seen.add(k);
  }
  return "";
}

const path = (name: string) => `/api/v1/categories/${encodeURIComponent(name)}`;

/** The category list with drag-to-reorder, and the editor of one category. */
export function CategoriesCard({ push }: { push: Push }) {
  const cats = useLoad<{ categories: Category[] }>("/api/v1/categories");
  const storage = useLoad<{ dirs: StorageDir[] }>("/api/v1/storage");
  const pp = useLoad<PostProcessSettings>("/api/v1/settings/postprocess");
  const [list, setList] = useState<Category[]>([]);
  const mode = useSpeedMode();
  const [draft, setDraft] = useState<Draft | null>(null);
  const [errors, setErrors] = useState<Record<string, string>>({});
  const [busy, setBusy] = useState(false);
  const [deleting, setDeleting] = useState<Category | null>(null);
  const [reassign, setReassign] = useState(DEFAULT_CATEGORY);
  const [dragging, setDragging] = useState<number | null>(null);
  const [over, setOver] = useState<number | null>(null);
  const [folder, setFolder] = useState("");
  const opened = useRef(false);
  const editor = useRef<HTMLDivElement>(null);
  const [reveal, setReveal] = useState(0);
  // The debrid accounts a category's torrents can go to (GONZBD-227); without any the choice is hidden.
  const [debrids, setDebrids] = useState<DebridAccount[]>([]);
  useEffect(() => {
    api<{ accounts?: DebridAccount[] }>(
      "/api/v1/settings/debrid-accounts",
    ).then(
      (r) => setDebrids(r.accounts ?? []),
      () => undefined,
    );
  }, []);

  // Opening an editor from the list moves the view to it and its first field,
  // since it sits below a long table and would otherwise go unnoticed.
  useEffect(() => {
    if (reveal === 0) return;
    const el = editor.current;
    if (!el) return;
    el.scrollIntoView?.({ block: "start" });
    el.querySelector<HTMLElement>("input:not(:disabled)")?.focus({
      preventScroll: true,
    });
  }, [reveal]);

  const open = (d: Draft) => {
    setDraft(d);
    setErrors({});
    setReveal((n) => n + 1);
  };

  const fetched = cats.data;
  useEffect(() => {
    if (!fetched) return;
    const l = listFrom<Category>(fetched, "categories");
    setList(l);
    if (!opened.current) {
      opened.current = true;
      const first = l.find((c) => c.name !== DEFAULT_CATEGORY) ?? l[0];
      if (first) setDraft(toDraft(first, mode));
    }
  }, [fetched]);

  const completeDir =
    storage.data?.dirs.find((d) => d.role === "complete")?.path ?? "";
  const directDefault = pp.data?.direct_unpack ?? true;
  const deobfuscateDefault = pp.data?.deobfuscate ?? true;
  const samplesDefault = pp.data?.remove_samples ?? false;
  const hardlinkDefault = pp.data?.hardlink ?? false;
  const encryptedDefault = (
    ENCRYPTED_ACTIONS.find((a) => a.value === pp.data?.encrypted_action) ??
    ENCRYPTED_ACTIONS[0]
  ).label.toLowerCase();
  const duplicateDefault = (
    DUPLICATE_ACTIONS.find((a) => a.value === pp.data?.duplicate_action) ??
    DUPLICATE_ACTIONS[0]
  ).label.toLowerCase();

  const defaultDebrid =
    list.find((c) => c.name === DEFAULT_CATEGORY)?.debrid_account ?? "";
  const debridDefault =
    debrids.find((d) => d.id === defaultDebrid)?.name ??
    t("settings.categoriesCard.debrid.none").toLowerCase();

  // TorBox Usenet (GONZBD-296) is offered once a TorBox account exists.
  const torboxAccounts = debrids.filter((d) => d.service === "torbox");
  const torboxModes = [
    { value: "off", label: t("settings.categoriesCard.torbox.off") },
    { value: "fallback", label: t("settings.categoriesCard.torbox.fallback") },
    { value: "always", label: t("settings.categoriesCard.torbox.always") },
  ];
  const torboxDefault = (
    torboxModes.find(
      (m) =>
        m.value ===
        list.find((c) => c.name === DEFAULT_CATEGORY)?.torbox_usenet,
    ) ?? torboxModes[0]!
  ).label.toLowerCase();
  // What a torrent that is not cached at the debrid service does (GONZBD-293). The routes are ordered
  // lists the API holds in full; the card offers the usual orders and shows any other as custom.
  const policyOptions = (own: "debrid_routes" | "debrid_unknown_routes") => {
    const table = own === "debrid_routes" ? ROUTE_PRESETS : UNKNOWN_PRESETS;
    const def = presetOf(
      list.find((c) => c.name === DEFAULT_CATEGORY)?.[own] ?? [],
      table,
    );
    const isDefault = draft?.name === DEFAULT_CATEGORY;
    const first =
      own === "debrid_unknown_routes"
        ? t("settings.categoriesCard.debridPolicy.asUncached")
        : isDefault
          ? presetLabel("anyway")
          : t("settings.categoriesCard.followDefault", {
              value: presetLabel(def === "" ? "anyway" : def).toLowerCase(),
            });
    const cur = presetOf(
      (own === "debrid_routes"
        ? draft?.debridUncached
        : draft?.debridUnknown) ?? [],
      table,
    );
    return [
      { value: "", label: first },
      ...Object.keys(table)
        .filter((k) => k !== "")
        .map((k) => ({ value: k, label: presetLabel(k) })),
      ...(cur === "custom"
        ? [
            {
              value: "custom",
              label: t("settings.categoriesCard.debridPolicy.custom"),
            },
          ]
        : []),
    ];
  };

  // The folder hint: is it writable, how much room, on which disk.
  const dirNow = draft?.dir;
  const nameNow = draft?.name;
  useEffect(() => {
    if (dirNow === undefined) return;
    const target = dirNow || completeDir;
    if (!target) {
      setFolder("");
      return;
    }
    let off = false;
    const timer = setTimeout(() => {
      checkPath(target).then(
        (c: StorageCheck) => !off && setFolder(checkHint(c, "complete")),
        (e: unknown) => !off && setFolder(errorText(e)),
      );
    }, 300);
    return () => {
      off = true;
      clearTimeout(timer);
    };
  }, [dirNow, nameNow, completeDir]);

  const ordered = list.filter((c) => c.name !== DEFAULT_CATEGORY);
  const def = list.find((c) => c.name === DEFAULT_CATEGORY);
  const rows = def ? [...ordered, def] : ordered;
  const editIndex =
    draft && !draft.isNew
      ? ordered.findIndex((c) => c.name === draft.name)
      : -1;

  async function move(from: number, to: number) {
    const names = ordered.map((c) => c.name);
    const next = reorder(names, from, to);
    if (next === names) return;
    const before = list;
    setList([
      ...next.map((n) => ordered.find((c) => c.name === n)!),
      ...(def ? [def] : []),
    ]);
    try {
      const r = await api<{ categories: Category[] }>(
        "/api/v1/categories/reorder",
        { method: "POST", body: { order: next } },
      );
      setList(listFrom<Category>(r, "categories"));
    } catch (e) {
      setList(before);
      push({
        tone: "bad",
        title: t("settings.categoriesCard.couldNotReorder"),
        body: errorText(e),
      });
    }
  }

  async function save() {
    if (!draft) return;
    const errs: Record<string, string> = {};
    const name = draft.name.trim();
    if (!name) errs.name = t("settings.categoriesCard.nameRequired");
    else if (
      draft.isNew &&
      list.some((c) => c.name.toLowerCase() === name.toLowerCase())
    )
      errs.name = t("settings.categoriesCard.nameExists");
    const aliasError = validateAliases(draft.aliases);
    if (aliasError) errs.aliases = aliasError;
    const seedRatio = draft.seedRatio.trim();
    if (
      seedRatio !== "" &&
      !(Number(seedRatio) >= 0 && Number(seedRatio) <= 1000)
    )
      errs.seed_ratio = t("settings.categoriesCard.seedRatio.error");
    const seedMinutes = draft.seedMinutes.trim();
    if (seedMinutes !== "" && !/^\d+$/.test(seedMinutes))
      errs.seed_minutes = t("settings.categoriesCard.seedMinutes.error");
    let cap: number | null = 0;
    if (draft.capMode === "custom") {
      cap = draft.cap.trim() === "" ? null : parseCap(draft.cap, mode);
      if (cap === null || cap <= 0) {
        cap = null;
        errs.speed_cap = t("settings.categoriesCard.capError", {
          unit: DEFAULT_UNIT[mode],
          example: mode === "bits" ? 800 : 80,
        });
      }
    } else if (draft.capMode !== "none") cap = Number(draft.capMode);
    setErrors(errs);
    if (Object.keys(errs).length > 0 || cap === null) return;
    setBusy(true);
    try {
      await api(path(name), {
        method: "PUT",
        body: {
          dir: draft.dir.trim(),
          priority: Number(draft.priority),
          post_process: Number(draft.post_process),
          speed_cap: cap,
          direct_unpack: draft.direct,
          deobfuscate: draft.deobfuscate,
          remove_samples: draft.samples,
          hardlink: draft.hardlink,
          match_patterns: draft.patterns,
          aliases: draft.aliases,
          start_before_lower: draft.sbl,
          encrypted_action: draft.encrypted,
          duplicate_action: draft.duplicate,
          ...(debrids.length > 0
            ? {
                debrid_account: draft.debrid,
                debrid_accounts: debridGroup(draft.debrid, draft.debridMore),
              }
            : {}),
          ...(torboxAccounts.length > 0
            ? {
                torbox_usenet: draft.torbox,
                torbox_account: draft.torboxAccount,
              }
            : {}),
          ...(debrids.length > 0
            ? {
                debrid_routes: draft.debridUncached,
                debrid_unknown_routes: draft.debridUnknown,
              }
            : {}),
          seed_ratio: seedRatio === "" ? null : Number(seedRatio),
          seed_minutes: seedMinutes === "" ? null : Number(seedMinutes),
        },
      });
      push({
        tone: "good",
        title: t("settings.categoriesCard.saved", { name }),
      });
      const r = await api<{ categories: Category[] }>("/api/v1/categories");
      setList(listFrom<Category>(r, "categories"));
      setDraft({ ...draft, isNew: false, name });
    } catch (e) {
      const f = errorField(e);
      if (f) setErrors({ [f]: errorText(e) });
      else
        push({
          tone: "bad",
          title: t("common.couldNotSave"),
          body: errorText(e),
        });
    } finally {
      setBusy(false);
    }
  }

  async function remove() {
    const c = deleting;
    if (!c) return;
    setBusy(true);
    try {
      const r = await api<{ reassigned: number }>(
        `${path(c.name)}?reassign=${encodeURIComponent(reassign)}`,
        { method: "DELETE" },
      );
      push({
        tone: "good",
        title: t("settings.categoriesCard.deleted", { name: c.name }),
        body:
          r?.reassigned > 0
            ? reassign === DEFAULT_CATEGORY
              ? t("settings.categoriesCard.movedDefault", {
                  count: r.reassigned,
                })
              : t("settings.categoriesCard.moved", {
                  count: r.reassigned,
                  target: reassign,
                })
            : undefined,
      });
      if (draft?.name === c.name) setDraft(null);
      cats.reload();
    } catch (e) {
      push({
        tone: "bad",
        title: t("settings.categoriesCard.couldNotDelete", { name: c.name }),
        body: errorText(e),
      });
    } finally {
      setDeleting(null);
      setBusy(false);
    }
  }

  if (!cats.data)
    return (
      <LoadState
        loading={cats.loading}
        error={cats.error}
        onRetry={cats.reload}
        what={t("settings.categoriesCard.what")}
      />
    );

  const set = (patch: Partial<Draft>) =>
    draft && setDraft({ ...draft, ...patch });

  return (
    <>
      <Box
        title={t("settings.categoriesCard.title")}
        sub={t("settings.categoriesCard.sub")}
        actions={
          <Button
            variant="secondary"
            size="sm"
            icon="plus"
            onClick={() => open(emptyDraft)}
          >
            {t("settings.categoriesCard.add")}
          </Button>
        }
      >
        <div
          className="gz-set-box__scroll"
          tabIndex={0}
          role="region"
          aria-label={t("settings.categoriesCard.byPrecedence")}
        >
          <table
            className="az-table gz-t gz-set-table gz-set-fixed"
            style={{ width: "100%" }}
          >
            <caption className="sr-only">
              {t("settings.categoriesCard.byPrecedence")}
            </caption>
            <thead>
              <tr>
                <th scope="col" style={{ width: "3%" }}>
                  <span className="sr-only">
                    {t("settings.categoriesCard.col.order")}
                  </span>
                </th>
                <th scope="col" style={{ width: "14%" }}>
                  {t("settings.categoriesCard.col.category")}
                </th>
                <th scope="col" style={{ width: "21%" }}>
                  {t("settings.categoriesCard.col.folder")}
                </th>
                <th scope="col" style={{ width: "8%" }}>
                  {t("settings.categoriesCard.col.priority")}
                </th>
                <th scope="col" style={{ width: "16%" }}>
                  {t("settings.categoriesCard.col.pp")}
                </th>
                <th scope="col" className="gz-right" style={{ width: "9%" }}>
                  {t("settings.categoriesCard.col.cap")}
                </th>
                <th scope="col" style={{ width: "10%" }}>
                  {t("settings.categoriesCard.col.unpack")}
                </th>
                <th scope="col" className="gz-right" style={{ width: "19%" }}>
                  <span className="sr-only">
                    {t("settings.categoriesCard.col.actions")}
                  </span>
                </th>
              </tr>
            </thead>
            <tbody>
              {rows.map((raw, i) => {
                const c = fullCategory(raw);
                const isDef = c.name === DEFAULT_CATEGORY;
                const direct = c.direct_unpack ?? directDefault;
                return (
                  <tr
                    key={c.name}
                    className="az-table__row--click"
                    draggable={!isDef}
                    data-dragging={dragging === i}
                    data-dragover={over === i && dragging !== i}
                    onDragStart={() => setDragging(i)}
                    onDragOver={(e) => {
                      if (dragging === null || isDef) return;
                      e.preventDefault();
                      setOver(i);
                    }}
                    onDrop={(e) => {
                      e.preventDefault();
                      if (dragging !== null && !isDef) void move(dragging, i);
                      setDragging(null);
                      setOver(null);
                    }}
                    onDragEnd={() => {
                      setDragging(null);
                      setOver(null);
                    }}
                  >
                    <td>
                      <span className="gz-set-draghandle" aria-hidden="true">
                        {!isDef && <Icon name="grip-vertical" size={14} />}
                      </span>
                    </td>
                    <td>
                      <span className="gz-chip">
                        {isDef
                          ? t("settings.categoriesCard.defaultChip")
                          : c.name}
                      </span>
                    </td>
                    <td>
                      <span
                        className="gz-mono"
                        style={{ fontSize: 11, color: "var(--az-text-2)" }}
                      >
                        {c.dir ||
                          completeDir ||
                          t("settings.categoriesCard.completeFolder")}
                      </span>
                    </td>
                    <td>
                      <Badge tone={priorityTone(c.priority)}>
                        {priorityLabel(c.priority)}
                      </Badge>
                    </td>
                    <td>
                      <span style={{ fontSize: 12 }}>
                        {ppShort(c.post_process)}
                      </span>
                    </td>
                    <td className="gz-right">
                      <span
                        className="gz-mono"
                        style={{
                          fontSize: 12,
                          whiteSpace: "nowrap",
                          color: c.speed_cap ? "var(--az-text)" : undefined,
                        }}
                      >
                        {formatCap(c.speed_cap, mode)}
                      </span>
                    </td>
                    <td>
                      {c.post_process >= 2 && direct ? (
                        <Badge tone="info">
                          {t("settings.categoriesCard.directUnpack")}
                        </Badge>
                      ) : (
                        <span style={{ color: "var(--az-faint)" }}>—</span>
                      )}
                    </td>
                    <td className="gz-right">
                      <span className="gz-set-btnrow">
                        <IconButton
                          icon="sliders-horizontal"
                          label={t("settings.categoriesCard.editCategory", {
                            name: c.name,
                          })}
                          onClick={() => open(toDraft(raw, mode))}
                        />
                        {!isDef && (
                          <IconButton
                            icon="trash-2"
                            label={t("settings.categoriesCard.deleteCategory", {
                              name: c.name,
                            })}
                            onClick={() => {
                              setReassign(DEFAULT_CATEGORY);
                              setDeleting(raw);
                            }}
                          />
                        )}
                      </span>
                    </td>
                  </tr>
                );
              })}
            </tbody>
          </table>
        </div>
      </Box>

      {draft && (
        <div ref={editor} style={{ scrollMarginTop: 16 }}>
          <SettingsSection
            title={
              draft.isNew
                ? t("settings.categoriesCard.newCategory")
                : t("settings.categoriesCard.editTitle", {
                    name:
                      draft.name === DEFAULT_CATEGORY
                        ? t("settings.categoriesCard.defaultWord")
                        : draft.name,
                  })
            }
            description={t("settings.categoriesCard.editor.description")}
            form
            footer={
              <>
                {editIndex >= 0 && (
                  <>
                    <Button
                      variant="secondary"
                      size="sm"
                      icon="arrow-up"
                      disabled={editIndex === 0}
                      onClick={() => void move(editIndex, editIndex - 1)}
                    >
                      {t("settings.categoriesCard.moveUp")}
                    </Button>
                    <Button
                      variant="secondary"
                      size="sm"
                      icon="arrow-down"
                      disabled={editIndex === ordered.length - 1}
                      onClick={() => void move(editIndex, editIndex + 1)}
                    >
                      {t("settings.categoriesCard.moveDown")}
                    </Button>
                  </>
                )}
                <Button
                  size="sm"
                  icon="check"
                  aria-label={t("settings.categoriesCard.saveAria")}
                  disabled={busy}
                  onClick={() => void save()}
                >
                  {t("common.save")}
                </Button>
              </>
            }
          >
            <div className="gz-set-grid">
              <Input
                label={t("settings.categoriesCard.name")}
                mono
                value={draft.name}
                disabled={!draft.isNew}
                hint={
                  draft.isNew
                    ? undefined
                    : draft.name === DEFAULT_CATEGORY
                      ? t("settings.categoriesCard.name.defaultHint")
                      : t("settings.categoriesCard.name.hint")
                }
                error={errors.name}
                onChange={(e) => set({ name: e.target.value })}
              />
              <PathInput
                label={t("settings.categoriesCard.outputFolder")}
                base={completeDir || undefined}
                mono
                value={draft.dir}
                placeholder={completeDir}
                error={errors.dir}
                hint={
                  errors.dir
                    ? undefined
                    : folder || t("settings.categoriesCard.outputFolder.hint")
                }
                onChange={(e) => set({ dir: e.target.value })}
              />
              <Select
                label={t("settings.categoriesCard.defaultPriority")}
                options={PRIORITIES}
                value={draft.priority}
                onChange={(e) => set({ priority: e.target.value })}
              />
              <div>
                <Select
                  label={t("settings.categoriesCard.capLabel")}
                  options={capChoices(mode)}
                  value={draft.capMode}
                  hint={
                    draft.capMode === "custom"
                      ? undefined
                      : t("settings.categoriesCard.capHint")
                  }
                  onChange={(e) => set({ capMode: e.target.value })}
                />
                {draft.capMode === "custom" && (
                  <Input
                    label={t("settings.categoriesCard.customCap", {
                      unit: DEFAULT_UNIT[mode],
                    })}
                    mono
                    inputMode="decimal"
                    value={draft.cap}
                    placeholder={mode === "bits" ? "800" : "80"}
                    error={errors.speed_cap}
                    hint={
                      errors.speed_cap
                        ? undefined
                        : t("settings.categoriesCard.capHint")
                    }
                    onChange={(e) => set({ cap: e.target.value })}
                  />
                )}
              </div>
              <Select
                label={t("settings.categoriesCard.pp")}
                options={PP_CHOICES}
                value={draft.post_process}
                onChange={(e) => set({ post_process: e.target.value })}
              />
              <Select
                label={t("settings.categoriesCard.encrypted")}
                options={[
                  {
                    value: "",
                    label: t("settings.categoriesCard.followDefault", {
                      value: encryptedDefault,
                    }),
                  },
                  ...ENCRYPTED_ACTIONS,
                ]}
                value={draft.encrypted}
                onChange={(e) => set({ encrypted: e.target.value })}
              />
              <Select
                label={t("settings.categoriesCard.duplicates")}
                options={[
                  {
                    value: "",
                    label: t("settings.categoriesCard.followDefault", {
                      value: duplicateDefault,
                    }),
                  },
                  ...DUPLICATE_ACTIONS,
                ]}
                value={draft.duplicate}
                onChange={(e) => set({ duplicate: e.target.value })}
              />
              {debrids.length > 0 && (
                <Select
                  label={t("settings.categoriesCard.debrid")}
                  hint={t("settings.categoriesCard.debrid.hint")}
                  options={[
                    draft.name === DEFAULT_CATEGORY
                      ? {
                          value: "",
                          label: t("settings.categoriesCard.debrid.none"),
                        }
                      : {
                          value: "",
                          label: t("settings.categoriesCard.followDefault", {
                            value: debridDefault,
                          }),
                        },
                    ...(draft.name === DEFAULT_CATEGORY
                      ? []
                      : [
                          {
                            value: "none",
                            label: t("settings.categoriesCard.debrid.none"),
                          },
                        ]),
                    ...debrids.map((d) => ({ value: d.id, label: d.name })),
                  ]}
                  value={draft.debrid}
                  onChange={(e) => set({ debrid: e.target.value })}
                />
              )}
              {debrids.length > 1 &&
                debrids.some((d) => d.id === draft.debrid) &&
                [...draft.debridMore, ""].map((id, i) => {
                  const taken = [draft.debrid, ...draft.debridMore];
                  const free = debrids.filter(
                    (d) => d.id === id || !taken.includes(d.id),
                  );
                  if (id === "" && free.length === 0) return null;
                  const adding = id === "";
                  return (
                    <Select
                      key={adding ? "add" : id}
                      label={
                        adding
                          ? t("settings.categoriesCard.debrid.fallback.add")
                          : t("settings.categoriesCard.debrid.fallback", {
                              n: i + 1,
                            })
                      }
                      hint={
                        i === 0
                          ? t("settings.categoriesCard.debrid.fallback.hint")
                          : undefined
                      }
                      options={[
                        {
                          value: "",
                          label: adding
                            ? t("settings.categoriesCard.debrid.fallback.pick")
                            : t(
                                "settings.categoriesCard.debrid.fallback.remove",
                              ),
                        },
                        ...free.map((d) => ({ value: d.id, label: d.name })),
                      ]}
                      value={id}
                      onChange={(e) => {
                        const more = [...draft.debridMore];
                        if (adding) more.push(e.target.value);
                        else if (e.target.value === "") more.splice(i, 1);
                        else more[i] = e.target.value;
                        set({ debridMore: more.filter((m) => m !== "") });
                      }}
                    />
                  );
                })}
              {torboxAccounts.length > 0 && (
                <Select
                  label={t("settings.categoriesCard.torbox")}
                  hint={t("settings.categoriesCard.torbox.hint")}
                  options={[
                    draft.name === DEFAULT_CATEGORY
                      ? torboxModes[0]!
                      : {
                          value: "",
                          label: t("settings.categoriesCard.followDefault", {
                            value: torboxDefault,
                          }),
                        },
                    ...(draft.name === DEFAULT_CATEGORY
                      ? torboxModes.slice(1)
                      : torboxModes),
                  ]}
                  value={draft.torbox}
                  onChange={(e) => set({ torbox: e.target.value })}
                />
              )}
              {torboxAccounts.length > 1 && (
                <Select
                  label={t("settings.categoriesCard.torboxAccount")}
                  options={[
                    {
                      value: "",
                      label: t("settings.categoriesCard.torboxAccount.auto"),
                    },
                    ...torboxAccounts.map((d) => ({
                      value: d.id,
                      label: d.name,
                    })),
                  ]}
                  value={draft.torboxAccount}
                  onChange={(e) => set({ torboxAccount: e.target.value })}
                />
              )}
              {debrids.length > 0 && (
                <>
                  <Select
                    label={t("settings.categoriesCard.debridUncached")}
                    hint={t("settings.categoriesCard.debridUncached.hint")}
                    options={policyOptions("debrid_routes")}
                    value={presetOf(draft.debridUncached, ROUTE_PRESETS)}
                    onChange={(e) =>
                      set({
                        debridUncached: listOf(
                          e.target.value,
                          ROUTE_PRESETS,
                          draft.debridUncached,
                        ),
                      })
                    }
                  />
                  <Select
                    label={t("settings.categoriesCard.debridUnknown")}
                    hint={t("settings.categoriesCard.debridUnknown.hint")}
                    options={policyOptions("debrid_unknown_routes")}
                    value={presetOf(draft.debridUnknown, UNKNOWN_PRESETS)}
                    onChange={(e) =>
                      set({
                        debridUnknown: listOf(
                          e.target.value,
                          UNKNOWN_PRESETS,
                          draft.debridUnknown,
                        ),
                      })
                    }
                  />
                </>
              )}
              <Input
                label={t("settings.categoriesCard.seedRatio")}
                mono
                inputMode="decimal"
                value={draft.seedRatio}
                placeholder={t("settings.categoriesCard.seedFollow")}
                error={errors.seed_ratio}
                hint={
                  errors.seed_ratio
                    ? undefined
                    : t("settings.categoriesCard.seedRatio.hint")
                }
                onChange={(e) => set({ seedRatio: e.target.value })}
              />
              <Input
                label={t("settings.categoriesCard.seedMinutes")}
                mono
                inputMode="numeric"
                value={draft.seedMinutes}
                placeholder={t("settings.categoriesCard.seedFollow")}
                error={errors.seed_minutes}
                hint={
                  errors.seed_minutes
                    ? undefined
                    : t("settings.categoriesCard.seedMinutes.hint")
                }
                onChange={(e) => set({ seedMinutes: e.target.value })}
              />
              <TagInput
                label={t("settings.categoriesCard.matchNames")}
                mono
                value={draft.patterns}
                hint={t("settings.categoriesCard.matchNames.hint")}
                onChange={(p) => set({ patterns: p })}
              />
              <TagInput
                label={t("settings.categoriesCard.aliasesLabel")}
                mono
                value={draft.aliases}
                placeholder="tv*, 5030"
                hint={t("settings.categoriesCard.aliases.hint")}
                error={errors.aliases}
                onChange={(a) => set({ aliases: a })}
              />
            </div>
            <Switch
              label={t("settings.categoriesCard.direct")}
              hint={
                draft.direct === null
                  ? t("settings.categoriesCard.direct.followHint")
                  : t("settings.categoriesCard.direct.hint")
              }
              checked={draft.direct ?? directDefault}
              onChange={(e) => set({ direct: e.target.checked })}
            />
            <Switch
              label={t("settings.categoriesCard.deobfuscate")}
              hint={
                draft.deobfuscate === null
                  ? t("settings.categoriesCard.deobfuscate.followHint")
                  : t("settings.categoriesCard.deobfuscate.hint")
              }
              checked={draft.deobfuscate ?? deobfuscateDefault}
              onChange={(e) => set({ deobfuscate: e.target.checked })}
            />
            <Switch
              label={t("settings.categoriesCard.samples")}
              hint={
                draft.samples === null
                  ? t("settings.categoriesCard.samples.followHint")
                  : t("settings.categoriesCard.samples.hint")
              }
              checked={draft.samples ?? samplesDefault}
              onChange={(e) => set({ samples: e.target.checked })}
            />
            <Switch
              label={t("settings.categoriesCard.hardlink")}
              hint={
                errors.hardlink ??
                (pp.data?.hardlink_possible === false
                  ? t("settings.categoriesCard.hardlink.notPossible", {
                      reason: pp.data.hardlink_reason ?? "",
                    })
                  : draft.hardlink === null
                    ? t("settings.categoriesCard.hardlink.followHint")
                    : t("settings.categoriesCard.hardlink.hint"))
              }
              checked={draft.hardlink ?? hardlinkDefault}
              disabled={
                pp.data?.hardlink_possible === false &&
                !(draft.hardlink ?? hardlinkDefault)
              }
              onChange={(e) => set({ hardlink: e.target.checked })}
            />
            <Switch
              label={t("settings.categoriesCard.sbl")}
              checked={draft.sbl}
              onChange={(e) => set({ sbl: e.target.checked })}
            />
          </SettingsSection>
        </div>
      )}

      {deleting && (
        <Modal
          title={t("settings.categoriesCard.deleteTitle", {
            name: deleting.name,
          })}
          onClose={() => setDeleting(null)}
          actions={
            <>
              <Button variant="ghost" onClick={() => setDeleting(null)}>
                {t("common.cancel")}
              </Button>
              <Button
                variant="danger"
                icon="trash-2"
                disabled={busy}
                onClick={() => void remove()}
              >
                {t("settings.categoriesCard.deleteButton")}
              </Button>
            </>
          }
        >
          <p style={{ marginTop: 0 }}>
            {t("settings.categoriesCard.deleteBody")}
          </p>
          <Select
            label={t("settings.categoriesCard.moveTo")}
            value={reassign}
            onChange={(e) => setReassign(e.target.value)}
            options={[
              {
                value: DEFAULT_CATEGORY,
                label: t("settings.categoriesCard.defaultCategory"),
              },
              ...ordered
                .filter((c) => c.name !== deleting.name)
                .map((c) => ({ value: c.name, label: c.name })),
            ]}
          />
        </Modal>
      )}
    </>
  );
}
