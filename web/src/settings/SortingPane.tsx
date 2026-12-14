import { useCallback, useEffect, useRef, useState } from "react";
import { api } from "../api/client.ts";
import { Badge, Button, IconButton, Switch } from "../ds/index.ts";
import { formatBytes } from "../format.ts";
import { t } from "../i18n/index.ts";
import { Box, LoadState, type Push } from "./common.tsx";
import { errorText } from "./helpers.ts";
import { useLoad } from "./hooks.ts";
import { useReadOnly } from "./RssPane.tsx";
import { SortingEditor } from "./SortingEditor.tsx";
import { SortingPreviewBox } from "./SortingPreview.tsx";
import { fillSlot, SLOT } from "./rich.tsx";
import {
  categoriesText,
  tokens,
  typesText,
  EXAMPLE_FORMAT,
  type Sorter,
} from "./sorting.ts";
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
        what={t("settings.sorting.what")}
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
        title: t("settings.sorting.toggleFailed", { name: s.name }),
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
        title: t("settings.sorting.orderFailed"),
        body: errorText(e),
      });
    } finally {
      setBusy(false);
    }
  }

  return (
    <>
      <Box
        title={t("settings.sorting.title")}
        sub={t("settings.sorting.sub")}
        actions={
          <Button
            size="sm"
            icon="plus"
            disabled={viewer}
            onClick={() => setEditing("new")}
          >
            {t("settings.sorting.add")}
          </Button>
        }
      >
        {list.length === 0 ? (
          <p className="hint gz-set-box__empty">
            {fillSlot(
              t("settings.sorting.empty", { format: SLOT }),
              <code className="gz-mono">{EXAMPLE_FORMAT}</code>,
            )}
          </p>
        ) : (
          <div className="gz-set-box__scroll">
            <table
              className="az-table gz-t gz-set-table gz-set-fixed"
              style={{ width: "100%" }}
            >
              <caption className="sr-only">
                {t("settings.sorting.table.aria")}
              </caption>
              <thead>
                <tr>
                  <th scope="col" style={{ width: "5%" }}>
                    <span className="sr-only">
                      {t("settings.sorting.col.order")}
                    </span>
                  </th>
                  <th scope="col" style={{ width: "30%" }}>
                    {t("settings.sorting.col.sorter")}
                  </th>
                  <th scope="col" style={{ width: "18%" }}>
                    {t("settings.sorting.col.categories")}
                  </th>
                  <th scope="col" style={{ width: "21%" }}>
                    {t("settings.sorting.col.kinds")}
                  </th>
                  <th scope="col" style={{ width: "8%" }}>
                    {t("settings.sorting.col.on")}
                  </th>
                  <th scope="col" className="gz-right" style={{ width: "18%" }}>
                    <span className="sr-only">
                      {t("settings.sorting.col.actions")}
                    </span>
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
                            {t("settings.sorting.alsoApi")}
                          </Badge>
                        </small>
                      )}
                    </td>
                    <td>
                      {typesText(s.types)}
                      <small>
                        {t("settings.sorting.renames", {
                          size: formatBytes(s.min_size),
                        })}
                      </small>
                    </td>
                    <td onClick={(e) => e.stopPropagation()}>
                      <Switch
                        aria-label={t("settings.sorting.enable.aria", {
                          name: s.name,
                        })}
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
                          label={t("settings.sorting.moveUp.aria", {
                            name: s.name,
                          })}
                          disabled={busy || viewer || i === 0}
                          onClick={() => void move(i, i - 1)}
                        />
                        <IconButton
                          icon="arrow-down"
                          label={t("settings.sorting.moveDown.aria", {
                            name: s.name,
                          })}
                          disabled={busy || viewer || i === list.length - 1}
                          onClick={() => void move(i, i + 1)}
                        />
                        <IconButton
                          icon="sliders-horizontal"
                          label={t("settings.sorting.edit.aria", {
                            name: s.name,
                          })}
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
        title={t("settings.sorting.format.title")}
        sub={t("settings.sorting.format.sub")}
        pad
      >
        <table className="az-table gz-t gz-set-table" style={{ width: "100%" }}>
          <caption className="sr-only">
            {t("settings.sorting.tokens.aria")}
          </caption>
          <thead>
            <tr>
              <th scope="col" style={{ width: "40%" }}>
                {t("settings.sorting.col.token")}
              </th>
              <th scope="col">{t("settings.sorting.col.meaning")}</th>
            </tr>
          </thead>
          <tbody>
            {tokens().map((tok) => (
              <tr key={tok.token}>
                <td>
                  <code className="gz-mono">{tok.token}</code>
                </td>
                <td>{tok.meaning}</td>
              </tr>
            ))}
          </tbody>
        </table>
      </Box>
    </>
  );
}
