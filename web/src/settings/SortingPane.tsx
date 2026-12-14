import { useCallback, useEffect, useRef, useState } from "react";
import { api } from "../api/client.ts";
import { Badge, Button, IconButton, Switch } from "../ds/index.ts";
import { formatBytes } from "../format.ts";
import { Box, LoadState, type Push } from "./common.tsx";
import { errorText } from "./helpers.ts";
import { useLoad } from "./hooks.ts";
import { useReadOnly } from "./RssPane.tsx";
import { SortingEditor } from "./SortingEditor.tsx";
import { SortingPreviewBox } from "./SortingPreview.tsx";
import { categoriesText, TOKENS, typesText, type Sorter } from "./sorting.ts";
import "./sorting.css";

/**
 * Sorting: format strings that place and rename the finished files of TV and movie jobs below
 * their category's folder. The first sorter in the list that fits a job decides.
 */
export function SortingPane({ push }: { push: Push }) {
  const sorters = useLoad<{ sorters: Sorter[] }>("/api/v1/sorters");
  const viewer = useReadOnly();
  const [sel, setSel] = useState("");
  const [editing, setEditing] = useState<"new" | "edit" | null>(null);
  const [draft, setDraft] = useState<string | null>(null);
  const [draftLabel, setDraftLabel] = useState("");
  const [categories, setCategories] = useState<string[]>([]);
  const [busy, setBusy] = useState(false);
  const [previewTick, setPreviewTick] = useState(0);
  const first = useRef(true);

  useEffect(() => {
    api<{ categories: { name: string }[] }>("/api/v1/categories").then(
      (r) => setCategories(r.categories.map((c) => c.name)),
      () => undefined,
    );
  }, []);
  const onDraft = useCallback((f: string | null, l: string) => {
    setDraft(f);
    setDraftLabel(l);
  }, []);

  const reload = sorters.reload;
  const list = sorters.data?.sorters;
  useEffect(() => {
    if (!list) return;
    if (first.current && list.length > 0) {
      first.current = false;
      setSel(list[0]!.id);
    } else if (sel && !list.some((s) => s.id === sel)) {
      setSel(list[0]?.id ?? "");
      setEditing(null);
    }
  }, [list, sel]);

  if (!list)
    return (
      <LoadState
        loading={sorters.loading}
        error={sorters.error}
        onRetry={sorters.reload}
        what="the sorters"
      />
    );
  const current = list.find((s) => s.id === sel);

  async function toggle(s: Sorter, on: boolean) {
    try {
      await api(`/api/v1/sorters/${s.id}`, {
        method: "PUT",
        body: { enabled: on },
      });
      reload();
      setPreviewTick((n) => n + 1);
    } catch (e) {
      push({
        tone: "bad",
        title: `Could not change ${s.name}`,
        body: errorText(e),
      });
    }
  }

  async function move(from: number, to: number) {
    if (!list || to < 0 || to >= list.length) return;
    const ids = list.map((s) => s.id);
    const [id] = ids.splice(from, 1);
    ids.splice(to, 0, id!);
    setBusy(true);
    try {
      await api("/api/v1/sorters/order", { method: "PUT", body: { ids } });
      reload();
      setPreviewTick((n) => n + 1);
    } catch (e) {
      push({
        tone: "bad",
        title: "Could not change the order",
        body: errorText(e),
      });
    } finally {
      setBusy(false);
    }
  }

  return (
    <>
      <Box
        title="Sorting"
        sub="Place and rename finished TV and movie downloads by a format, below the category's folder. The first sorter in the list that fits a job decides. With no sorter, jobs are published in a folder of their own name, as they are."
        actions={
          <Button
            size="sm"
            icon="plus"
            disabled={viewer}
            onClick={() => setEditing("new")}
          >
            Add sorter
          </Button>
        }
      >
        {list.length === 0 ? (
          <p className="hint gz-set-box__empty">
            Sorting is off. Add a sorter such as{" "}
            <code className="gz-mono">%sn/Season %s/%sn - S%0sE%0e.%ext</code>{" "}
            for a category.
          </p>
        ) : (
          <div className="gz-set-box__scroll">
            <table
              className="az-table gz-t gz-set-table gz-set-fixed"
              style={{ width: "100%" }}
            >
              <caption className="sr-only">Sorters, in the order tried</caption>
              <thead>
                <tr>
                  <th scope="col" style={{ width: "5%" }}>
                    <span className="sr-only">Order</span>
                  </th>
                  <th scope="col" style={{ width: "30%" }}>
                    Sorter
                  </th>
                  <th scope="col" style={{ width: "18%" }}>
                    Categories
                  </th>
                  <th scope="col" style={{ width: "21%" }}>
                    Kinds
                  </th>
                  <th scope="col" style={{ width: "8%" }}>
                    On
                  </th>
                  <th scope="col" className="gz-right" style={{ width: "18%" }}>
                    <span className="sr-only">Actions</span>
                  </th>
                </tr>
              </thead>
              <tbody>
                {list.map((s, i) => (
                  <tr
                    key={s.id}
                    className="az-table__row--click"
                    data-selected={s.id === sel}
                    onClick={() => {
                      setSel(s.id);
                      setEditing(null);
                    }}
                  >
                    <td className="gz-mono">{i + 1}</td>
                    <td>
                      <span className="az-table__primary">{s.name}</span>
                      <small>
                        <span className="gz-mono gz-set-url" title={s.format}>
                          {s.format}
                        </span>
                      </small>
                    </td>
                    <td>
                      {categoriesText(s.categories)}
                      {s.include_api && (
                        <small>
                          <Badge tone="info" icon="plug">
                            Also API jobs
                          </Badge>
                        </small>
                      )}
                    </td>
                    <td>
                      {typesText(s.types)}
                      <small>{`Renames files of ${formatBytes(s.min_size)} and up`}</small>
                    </td>
                    <td onClick={(e) => e.stopPropagation()}>
                      <Switch
                        aria-label={`Enable ${s.name}`}
                        checked={s.enabled}
                        disabled={viewer}
                        onChange={(e) => void toggle(s, e.target.checked)}
                      />
                    </td>
                    <td
                      className="gz-right"
                      onClick={(e) => e.stopPropagation()}
                    >
                      <span style={{ display: "inline-flex" }}>
                        <IconButton
                          icon="arrow-up"
                          label={`Move ${s.name} up`}
                          disabled={busy || viewer || i === 0}
                          onClick={() => void move(i, i - 1)}
                        />
                        <IconButton
                          icon="arrow-down"
                          label={`Move ${s.name} down`}
                          disabled={busy || viewer || i === list.length - 1}
                          onClick={() => void move(i, i + 1)}
                        />
                        <IconButton
                          icon="sliders-horizontal"
                          label={`Edit ${s.name}`}
                          onClick={() => {
                            setSel(s.id);
                            setEditing("edit");
                          }}
                        />
                      </span>
                    </td>
                  </tr>
                ))}
              </tbody>
            </table>
          </div>
        )}
      </Box>
      {editing && (
        <SortingEditor
          key={editing === "new" ? "new" : current?.id}
          sorter={editing === "new" ? null : (current ?? null)}
          push={push}
          viewer={viewer}
          onDraft={onDraft}
          onClose={() => setEditing(null)}
          onSaved={(s) => {
            setEditing(null);
            setSel(s.id);
            reload();
            setPreviewTick((n) => n + 1);
          }}
          onDeleted={() => {
            setEditing(null);
            reload();
            setPreviewTick((n) => n + 1);
          }}
        />
      )}
      <SortingPreviewBox
        key={previewTick}
        draft={editing ? draft : null}
        label={draftLabel}
        categories={categories}
      />
      <Box
        title="Format"
        sub="A format is a path below the category's folder. A format that ends in .%ext or %fn renames the largest file and the files that go with it; any other only places the files in its folders. Several episodes in one job (a season) are named one by one when the file name holds %e or %0e. A name that is taken gets a number, nothing is overwritten."
        pad
      >
        <table className="az-table gz-t gz-set-table" style={{ width: "100%" }}>
          <caption className="sr-only">Tokens of a format</caption>
          <thead>
            <tr>
              <th scope="col" style={{ width: "40%" }}>
                Token
              </th>
              <th scope="col">Stands for</th>
            </tr>
          </thead>
          <tbody>
            {TOKENS.map((t) => (
              <tr key={t.token}>
                <td>
                  <code className="gz-mono">{t.token}</code>
                </td>
                <td>{t.meaning}</td>
              </tr>
            ))}
          </tbody>
        </table>
      </Box>
    </>
  );
}
