import { useEffect, useRef, useState } from "react";
import { api } from "../api/client.ts";
import type { Category } from "../api/types.ts";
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
import { PathInput } from "../ui/PathInput.tsx";

interface Draft {
  isNew: boolean;
  name: string;
  dir: string;
  priority: string;
  post_process: string;
  cap: string;
  patterns: string[];
  direct: boolean | null;
  sbl: boolean;
}

const emptyDraft: Draft = {
  isNew: true,
  name: "",
  dir: "",
  priority: "0",
  post_process: "3",
  cap: "",
  patterns: [],
  direct: null,
  sbl: false,
};

const toDraft = (c: Category): Draft => {
  const f = fullCategory(c);
  return {
    isNew: false,
    name: f.name,
    dir: f.dir,
    priority: String(f.priority),
    post_process: String(f.post_process),
    cap: f.speed_cap ? formatCap(f.speed_cap) : "",
    patterns: f.match_patterns,
    direct: f.direct_unpack,
    sbl: f.start_before_lower,
  };
};

const path = (name: string) => `/api/v1/categories/${encodeURIComponent(name)}`;

/** The category list with drag-to-reorder, and the editor of one category. */
export function CategoriesCard({ push }: { push: Push }) {
  const cats = useLoad<{ categories: Category[] }>("/api/v1/categories");
  const storage = useLoad<{ dirs: StorageDir[] }>("/api/v1/storage");
  const pp = useLoad<PostProcessSettings>("/api/v1/settings/postprocess");
  const [list, setList] = useState<Category[]>([]);
  const [draft, setDraft] = useState<Draft | null>(null);
  const [errors, setErrors] = useState<Record<string, string>>({});
  const [busy, setBusy] = useState(false);
  const [deleting, setDeleting] = useState<Category | null>(null);
  const [reassign, setReassign] = useState(DEFAULT_CATEGORY);
  const [dragging, setDragging] = useState<number | null>(null);
  const [over, setOver] = useState<number | null>(null);
  const [folder, setFolder] = useState("");
  const opened = useRef(false);

  const fetched = cats.data;
  useEffect(() => {
    if (!fetched) return;
    const l = listFrom<Category>(fetched, "categories");
    setList(l);
    if (!opened.current) {
      opened.current = true;
      const first = l.find((c) => c.name !== DEFAULT_CATEGORY) ?? l[0];
      if (first) setDraft(toDraft(first));
    }
  }, [fetched]);

  const completeDir =
    storage.data?.dirs.find((d) => d.role === "complete")?.path ?? "";
  const directDefault = pp.data?.direct_unpack ?? true;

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
    const t = setTimeout(() => {
      checkPath(target).then(
        (c: StorageCheck) => !off && setFolder(checkHint(c, "complete")),
        (e: unknown) => !off && setFolder(errorText(e)),
      );
    }, 300);
    return () => {
      off = true;
      clearTimeout(t);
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
      push({ tone: "bad", title: "Could not reorder", body: errorText(e) });
    }
  }

  async function save() {
    if (!draft) return;
    const errs: Record<string, string> = {};
    const name = draft.name.trim();
    if (!name)
      errs.name = "Enter a name for the category, such as tv or movies.";
    else if (
      draft.isNew &&
      list.some((c) => c.name.toLowerCase() === name.toLowerCase())
    )
      errs.name = "A category with this name exists. Edit it from the list.";
    const cap = parseCap(draft.cap);
    if (cap === null)
      errs.speed_cap = 'Enter a speed such as "50 MB/s", or leave it empty.';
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
          match_patterns: draft.patterns,
          start_before_lower: draft.sbl,
        },
      });
      push({ tone: "good", title: `Category ${name} saved` });
      const r = await api<{ categories: Category[] }>("/api/v1/categories");
      setList(listFrom<Category>(r, "categories"));
      setDraft({ ...draft, isNew: false, name });
    } catch (e) {
      const f = errorField(e);
      if (f) setErrors({ [f]: errorText(e) });
      else push({ tone: "bad", title: "Could not save", body: errorText(e) });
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
        title: `Category ${c.name} deleted`,
        body:
          r?.reassigned > 0
            ? `${r.reassigned} job${r.reassigned === 1 ? "" : "s"} moved to ${reassign === DEFAULT_CATEGORY ? "the default category" : reassign}.`
            : undefined,
      });
      if (draft?.name === c.name) setDraft(null);
      cats.reload();
    } catch (e) {
      push({
        tone: "bad",
        title: `Could not delete ${c.name}`,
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
        what="categories"
      />
    );

  const set = (patch: Partial<Draft>) =>
    draft && setDraft({ ...draft, ...patch });

  return (
    <>
      <Box
        title="Categories"
        sub="Order sets precedence when a job matches several; drag to reorder. Sonarr and Radarr pick a category by name."
        actions={
          <Button
            variant="secondary"
            size="sm"
            icon="plus"
            onClick={() => {
              setDraft(emptyDraft);
              setErrors({});
            }}
          >
            Add category
          </Button>
        }
      >
        <div
          className="gz-set-box__scroll"
          tabIndex={0}
          role="region"
          aria-label="Categories in order of precedence"
        >
          <table
            className="az-table gz-t gz-set-table gz-set-fixed"
            style={{ width: "100%" }}
          >
            <caption className="sr-only">
              Categories in order of precedence
            </caption>
            <thead>
              <tr>
                <th scope="col" style={{ width: "3%" }}>
                  <span className="sr-only">Order</span>
                </th>
                <th scope="col" style={{ width: "14%" }}>
                  Category
                </th>
                <th scope="col" style={{ width: "21%" }}>
                  Folder
                </th>
                <th scope="col" style={{ width: "8%" }}>
                  Priority
                </th>
                <th scope="col" style={{ width: "16%" }}>
                  Post-processing
                </th>
                <th scope="col" className="gz-right" style={{ width: "9%" }}>
                  Speed cap
                </th>
                <th scope="col" style={{ width: "10%" }}>
                  Unpack
                </th>
                <th scope="col" className="gz-right" style={{ width: "19%" }}>
                  <span className="sr-only">Actions</span>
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
                        {isDef ? "* default" : c.name}
                      </span>
                    </td>
                    <td>
                      <span
                        className="gz-mono"
                        style={{ fontSize: 11, color: "var(--az-text-2)" }}
                      >
                        {c.dir || completeDir || "(complete folder)"}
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
                        {formatCap(c.speed_cap)}
                      </span>
                    </td>
                    <td>
                      {c.post_process >= 2 && direct ? (
                        <Badge tone="info">Direct unpack</Badge>
                      ) : (
                        <span style={{ color: "var(--az-faint)" }}>—</span>
                      )}
                    </td>
                    <td className="gz-right">
                      <span className="gz-set-btnrow">
                        <IconButton
                          icon="sliders-horizontal"
                          label={`Edit category ${c.name}`}
                          onClick={() => {
                            setDraft(toDraft(raw));
                            setErrors({});
                          }}
                        />
                        {!isDef && (
                          <IconButton
                            icon="trash-2"
                            label={`Delete category ${c.name}`}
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
        <SettingsSection
          title={
            draft.isNew
              ? "New category"
              : `Edit category · ${draft.name === DEFAULT_CATEGORY ? "default" : draft.name}`
          }
          description="Applies to new jobs; running jobs keep their settings"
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
                    Move up
                  </Button>
                  <Button
                    variant="secondary"
                    size="sm"
                    icon="arrow-down"
                    disabled={editIndex === ordered.length - 1}
                    onClick={() => void move(editIndex, editIndex + 1)}
                  >
                    Move down
                  </Button>
                </>
              )}
              <Button
                size="sm"
                icon="check"
                aria-label="Save category"
                disabled={busy}
                onClick={() => void save()}
              >
                Save
              </Button>
            </>
          }
        >
          <div className="gz-set-grid">
            <Input
              label="Name"
              mono
              value={draft.name}
              disabled={!draft.isNew}
              error={errors.name}
              onChange={(e) => set({ name: e.target.value })}
            />
            <PathInput
              label="Output folder"
              base={completeDir || undefined}
              mono
              value={draft.dir}
              placeholder={completeDir}
              error={errors.dir}
              hint={
                errors.dir ? undefined : folder || "Inside the complete folder"
              }
              onChange={(e) => set({ dir: e.target.value })}
            />
            <Select
              label="Default priority"
              options={PRIORITIES}
              value={draft.priority}
              onChange={(e) => set({ priority: e.target.value })}
            />
            <Input
              label="Speed cap for this category"
              mono
              value={draft.cap}
              placeholder="No limit"
              error={errors.speed_cap}
              hint={
                errors.speed_cap
                  ? undefined
                  : "Empty for no cap; the global limit still applies"
              }
              onChange={(e) => set({ cap: e.target.value })}
            />
            <Select
              label="Post-processing"
              options={PP_CHOICES}
              value={draft.post_process}
              onChange={(e) => set({ post_process: e.target.value })}
            />
            <TagInput
              label="Match names"
              mono
              value={draft.patterns}
              hint="Used when a job arrives without a category"
              onChange={(p) => set({ patterns: p })}
            />
          </div>
          <Switch
            label="Direct unpack"
            hint={
              draft.direct === null
                ? "Follows the default on the Post-processing pane. Extract archives while the rest downloads; finishes sooner on large jobs, uses more disk I/O"
                : "Extract archives while the rest downloads; finishes sooner on large jobs, uses more disk I/O"
            }
            checked={draft.direct ?? directDefault}
            onChange={(e) => set({ direct: e.target.checked })}
          />
          <Switch
            label="Always start before lower-priority categories"
            checked={draft.sbl}
            onChange={(e) => set({ sbl: e.target.checked })}
          />
        </SettingsSection>
      )}

      {deleting && (
        <Modal
          title={`Delete category ${deleting.name}?`}
          onClose={() => setDeleting(null)}
          actions={
            <>
              <Button variant="ghost" onClick={() => setDeleting(null)}>
                Cancel
              </Button>
              <Button
                variant="danger"
                icon="trash-2"
                disabled={busy}
                onClick={() => void remove()}
              >
                Delete category
              </Button>
            </>
          }
        >
          <p style={{ marginTop: 0 }}>
            Downloads already finished are not touched. Queued or active
            downloads in this category move to:
          </p>
          <Select
            label="Move queued downloads to"
            value={reassign}
            onChange={(e) => setReassign(e.target.value)}
            options={[
              { value: DEFAULT_CATEGORY, label: "Default category" },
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
