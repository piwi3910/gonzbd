import { useState } from "react";
import { api } from "../api/client.ts";
import { Badge, Button, IconButton, Switch } from "../ds/index.ts";
import { formatClock, formatNumber } from "../format.ts";
import { t } from "../i18n/index.ts";
import { Box, LoadState, type Push } from "./common.tsx";
import { errorText } from "./helpers.ts";
import { useLoad } from "./hooks.ts";
import { IndexerEditor } from "./IndexerEditor.tsx";
import { limitsText, type Indexer, type IndexerTest } from "./indexers.ts";
import { ProwlarrImport } from "./ProwlarrImport.tsx";
import { useReadOnly } from "./RssPane.tsx";
import "./indexers.css";

function Status({ i }: { i: Indexer }) {
  if (!i.enabled) return <Badge>{t("common.off")}</Badge>;
  if (i.last_status === "error")
    return (
      <span title={i.last_error}>
        <Badge tone="bad" icon="triangle-alert">
          {t("settings.indexers.statusError")}
        </Badge>
      </span>
    );
  if (i.last_status === "ok" && i.last_request_at)
    return (
      <Badge tone="good">
        {t("settings.indexers.status.ok", {
          time: formatClock(i.last_request_at),
        })}
      </Badge>
    );
  return <span className="hint">{t("settings.indexers.notUsed")}</span>;
}

/**
 * The indexers Gonzo searches itself (GONZBD-201): the Newznab ones on the Usenet page, the Torznab
 * ones on the BitTorrent page (GONZBD-279). Both kinds are one list of the API; each page shows its own.
 */
export function IndexersPane({
  push,
  type,
}: {
  push: Push;
  type: Indexer["type"];
}) {
  const list = useLoad<{ indexers: Indexer[] }>("/api/v1/indexers");
  const viewer = useReadOnly();
  const [sel, setSel] = useState("");
  const [mode, setMode] = useState<"new" | "edit" | "prowlarr" | null>(null);
  const [busy, setBusy] = useState("");

  const items = list.data?.indexers.filter(
    (i) => (i.type || "newznab") === type,
  );
  if (!items)
    return (
      <LoadState
        loading={list.loading}
        error={list.error}
        onRetry={list.reload}
        what={t("settings.indexers.what")}
      />
    );
  const current = items.find((i) => i.id === sel);

  async function toggle(i: Indexer, on: boolean) {
    try {
      await api(`/api/v1/indexers/${i.id}`, {
        method: "PUT",
        body: {
          name: i.name,
          categories: i.categories,
          limit_hour: i.limit_hour,
          limit_day: i.limit_day,
          enabled: on,
        },
      });
      list.reload();
    } catch (e) {
      push({
        tone: "bad",
        title: t("settings.indexers.changeFailed", { name: i.name }),
        body: errorText(e),
      });
    }
  }

  async function test(i: Indexer) {
    setBusy(i.id);
    try {
      const r = await api<IndexerTest>(`/api/v1/indexers/${i.id}/test`, {
        method: "POST",
      });
      if (r.ok && r.caps)
        push({
          tone: "good",
          title: t("settings.indexers.test.ok", { name: i.name }),
          body: t("settings.indexers.test.body", {
            count: r.caps.categories.length,
          }),
        });
      else
        push({
          tone: "bad",
          title: t("settings.indexers.test.failed", { name: i.name }),
          body: r.error,
        });
    } catch (e) {
      push({
        tone: "bad",
        title: t("settings.indexers.test.failed", { name: i.name }),
        body: errorText(e),
      });
    } finally {
      setBusy("");
      list.reload();
    }
  }

  return (
    <>
      <Box
        title={t("settings.indexers.title")}
        sub={
          type === "torznab"
            ? t("settings.indexers.sub.torznab")
            : t("settings.indexers.sub.newznab")
        }
        actions={
          <>
            <Button
              variant="secondary"
              size="sm"
              icon="download"
              disabled={viewer}
              onClick={() => setMode("prowlarr")}
            >
              {t("settings.indexers.importProwlarr")}
            </Button>
            <Button
              size="sm"
              icon="plus"
              disabled={viewer}
              onClick={() => setMode("new")}
            >
              {t("settings.indexers.add")}
            </Button>
          </>
        }
      >
        {items.length === 0 ? (
          <p className="hint gz-set-box__empty">
            {type === "torznab"
              ? t("settings.indexers.empty.torznab")
              : t("settings.indexers.empty.newznab")}
          </p>
        ) : (
          <div className="gz-set-box__scroll">
            <table
              className="az-table gz-t gz-set-table gz-set-fixed"
              style={{ width: "100%" }}
            >
              <caption className="sr-only">
                {t("settings.indexers.title")}
              </caption>
              <thead>
                <tr>
                  <th scope="col" style={{ width: "32%" }}>
                    {t("settings.indexers.col.indexer")}
                  </th>
                  <th scope="col" style={{ width: "12%" }}>
                    {t("settings.indexers.col.categories")}
                  </th>
                  <th scope="col" style={{ width: "20%" }}>
                    {t("settings.indexers.col.limits")}
                  </th>
                  <th scope="col" style={{ width: "16%" }}>
                    {t("settings.indexers.col.status")}
                  </th>
                  <th scope="col" style={{ width: "6%" }}>
                    {t("settings.indexers.col.on")}
                  </th>
                  <th scope="col" className="gz-right" style={{ width: "14%" }}>
                    <span className="sr-only">
                      {t("settings.indexers.col.actions")}
                    </span>
                  </th>
                </tr>
              </thead>
              <tbody>
                {items.map((i) => (
                  <tr
                    key={i.id}
                    className="az-table__row--click"
                    data-selected={i.id === sel}
                    onClick={() => {
                      setSel(i.id);
                      setMode(null);
                    }}
                  >
                    <td>
                      <span className="az-table__primary">{i.name}</span>
                      {i.managed ? (
                        <Badge tone="neutral" icon="refresh-cw">
                          {t("settings.indexers.fromProwlarr")}
                        </Badge>
                      ) : (
                        i.source === "prowlarr" && (
                          <Badge tone="neutral">
                            {t("settings.indexers.viaProwlarr")}
                          </Badge>
                        )
                      )}
                      {i.disabled_reason && !i.enabled && (
                        <small className="hint">
                          {t("settings.indexers.switchedOff", {
                            reason: i.disabled_reason,
                          })}
                        </small>
                      )}
                      <small>
                        <span className="gz-mono gz-set-url" title={i.url}>
                          {i.url}
                        </span>
                      </small>
                    </td>
                    <td>
                      {i.categories.length === 0 ? (
                        <span className="hint">
                          {t("settings.indexers.allCategories")}
                        </span>
                      ) : (
                        formatNumber(i.categories.length)
                      )}
                    </td>
                    <td>
                      {limitsText(i)}
                      {(i.limit_hour > 0 || i.limit_day > 0) && (
                        <small>
                          {t("settings.indexers.used", {
                            hour: formatNumber(i.used_hour),
                            day: formatNumber(i.used_day),
                          })}
                        </small>
                      )}
                    </td>
                    <td>
                      <Status i={i} />
                    </td>
                    <td onClick={(e) => e.stopPropagation()}>
                      <Switch
                        aria-label={t("settings.indexers.enable.aria", {
                          name: i.name,
                        })}
                        checked={i.enabled}
                        disabled={viewer}
                        onChange={(e) => void toggle(i, e.target.checked)}
                      />
                    </td>
                    <td
                      className="gz-right"
                      onClick={(e) => e.stopPropagation()}
                    >
                      <span style={{ display: "inline-flex" }}>
                        <IconButton
                          icon="plug-zap"
                          label={t("settings.indexers.test.aria", {
                            name: i.name,
                          })}
                          disabled={busy !== "" || viewer}
                          onClick={() => void test(i)}
                        />
                        <IconButton
                          icon="sliders-horizontal"
                          label={t("settings.indexers.edit.aria", {
                            name: i.name,
                          })}
                          onClick={() => {
                            setSel(i.id);
                            setMode("edit");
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
        {items.some((i) => i.last_status === "error" && i.enabled) && (
          <p className="gz-set-err gz-rss-err" role="status">
            {items
              .filter((i) => i.last_status === "error" && i.enabled)
              .map(
                (i) =>
                  `${i.name}: ${i.last_error ?? t("settings.indexers.couldNotBeRead")}`,
              )
              .join(" · ")}
          </p>
        )}
      </Box>
      {mode === "prowlarr" && (
        <ProwlarrImport
          push={push}
          viewer={viewer}
          onClose={() => setMode(null)}
          onImported={() => {
            setMode(null);
            list.reload();
          }}
        />
      )}
      {(mode === "new" || (mode === "edit" && current)) && (
        <IndexerEditor
          key={mode === "new" ? "new" : current?.id}
          indexer={mode === "new" ? null : (current ?? null)}
          type={type}
          push={push}
          viewer={viewer}
          onClose={() => setMode(null)}
          onSaved={(i) => {
            setMode(null);
            setSel(i.id);
            list.reload();
          }}
          onDeleted={() => {
            setMode(null);
            setSel("");
            list.reload();
          }}
        />
      )}
    </>
  );
}
