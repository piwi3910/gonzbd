import { useEffect, useRef, useState } from "react";
import { api, ApiError } from "../api/client.ts";
import { Badge, Button, IconButton, Switch } from "../ds/index.ts";
import { formatClock } from "../format.ts";
import { t } from "../i18n/index.ts";
import { Box, LoadState, type Push } from "./common.tsx";
import { errorText } from "./helpers.ts";
import { useLoad } from "./hooks.ts";
import { RssFeedEditor } from "./RssFeedEditor.tsx";
import { RssHistory } from "./RssHistory.tsx";
import { RssPreviewBox } from "./RssPreview.tsx";
import { RssRules } from "./RssRules.tsx";
import { intervalText, type RssFeed } from "./rss.ts";
import "./rss.css";

/** True for a viewer: the server refuses them every change, so the controls say so. */
export function useReadOnly(): boolean {
  const [viewer, setViewer] = useState(false);
  useEffect(() => {
    let off = false;
    api<{ role?: string }>("/api/v1/auth/session").then(
      (s) => {
        if (!off) setViewer(s.role === "viewer");
      },
      () => undefined,
    );
    return () => {
      off = true;
    };
  }, []);
  return viewer;
}

function Status({ f }: { f: RssFeed }) {
  if (!f.enabled) return <Badge>{t("common.off")}</Badge>;
  if (f.last_status === "error")
    return (
      <span title={f.last_error}>
        <Badge tone="bad" icon="triangle-alert">
          {t("settings.rssPane.statusError")}
        </Badge>
      </span>
    );
  if (f.last_status === "ok" && f.last_fetch_at)
    return (
      <Badge tone="good">
        {t("settings.rssPane.status.items", {
          count: f.last_items,
          time: formatClock(f.last_fetch_at),
        })}
      </Badge>
    );
  return <span className="hint">{t("settings.rssPane.notFetched")}</span>;
}

/** RSS feeds: polled feeds of NZB links, each with ordered rules that accept, reject or require items. */
export function RssPane({ push }: { push: Push }) {
  const feeds = useLoad<{ feeds: RssFeed[] }>("/api/v1/rss/feeds");
  const viewer = useReadOnly();
  const [sel, setSel] = useState("");
  const [editing, setEditing] = useState<"new" | "edit" | null>(null);
  const [busy, setBusy] = useState("");
  const [historyTick, setHistoryTick] = useState(0);
  const [rulesTick, setRulesTick] = useState(0);
  const first = useRef(true);

  const reload = feeds.reload;
  useEffect(() => {
    const timer = setInterval(reload, 20_000);
    return () => clearInterval(timer);
  }, [reload]);

  const list = feeds.data?.feeds;
  useEffect(() => {
    if (!list) return;
    if (first.current && list.length > 0) {
      first.current = false;
      setSel(list[0]!.id);
    } else if (sel && !list.some((f) => f.id === sel)) {
      setSel(list[0]?.id ?? "");
      setEditing(null);
    }
  }, [list, sel]);

  if (!list)
    return (
      <LoadState
        loading={feeds.loading}
        error={feeds.error}
        onRetry={feeds.reload}
        what={t("settings.rssPane.what")}
      />
    );
  const current = list.find((f) => f.id === sel);

  async function toggle(f: RssFeed, on: boolean) {
    try {
      await api(`/api/v1/rss/feeds/${f.id}`, {
        method: "PUT",
        body: {
          name: f.name,
          category: f.category,
          priority: f.priority,
          interval_minutes: f.interval_minutes,
          enabled: on,
          take_backlog: f.take_backlog,
        },
      });
      reload();
    } catch (e) {
      push({
        tone: "bad",
        title: t("settings.rssPane.changeFailed", { name: f.name }),
        body: errorText(e),
      });
    }
  }

  async function fetchNow(f: RssFeed) {
    setBusy(f.id);
    try {
      const r = await api<{
        taken: number;
        items: number;
        seeded: boolean;
        error?: string;
      }>(`/api/v1/rss/feeds/${f.id}/fetch`, { method: "POST" });
      if (r.error)
        push({
          tone: "bad",
          title: t("settings.rssPane.unreadable", { name: f.name }),
          body: r.error,
        });
      else if (r.seeded)
        push({
          tone: "good",
          title: t("settings.rssPane.read", { name: f.name }),
          body: t("settings.rssPane.seeded", { count: r.items }),
        });
      else
        push({
          tone: "good",
          title: t("settings.rssPane.read", { name: f.name }),
          body: t("settings.rssPane.readResult", {
            items: r.items,
            taken: r.taken,
          }),
        });
      setHistoryTick((n) => n + 1);
    } catch (e) {
      push({
        tone: "bad",
        title: t("settings.rssPane.fetchFailed", { name: f.name }),
        body: errorText(e),
      });
    } finally {
      setBusy("");
      reload();
    }
  }

  async function fetchAll() {
    setBusy("all");
    try {
      await api("/api/v1/rss/fetch", { method: "POST" });
      push({
        tone: "good",
        title: t("settings.rssPane.fetchingAll"),
        body: t("settings.rssPane.fetchingAll.body"),
      });
      setTimeout(() => {
        reload();
        setHistoryTick((n) => n + 1);
      }, 4000);
    } catch (e) {
      if (e instanceof ApiError && e.status === 501)
        push({ tone: "bad", title: t("settings.rssPane.unavailable") });
      else
        push({
          tone: "bad",
          title: t("settings.rssPane.fetchStartFailed"),
          body: errorText(e),
        });
    } finally {
      setBusy("");
    }
  }

  return (
    <>
      <Box
        title={t("settings.rssPane.title")}
        sub={t("settings.rssPane.sub")}
        actions={
          <>
            <Button
              variant="secondary"
              size="sm"
              icon="refresh-cw"
              disabled={busy !== "" || viewer || list.length === 0}
              onClick={() => void fetchAll()}
            >
              {t("settings.rssPane.fetchAll")}
            </Button>
            <Button
              size="sm"
              icon="plus"
              disabled={viewer}
              onClick={() => setEditing("new")}
            >
              {t("settings.rssPane.addFeed")}
            </Button>
          </>
        }
      >
        {list.length === 0 ? (
          <p className="hint gz-set-box__empty">
            {t("settings.rssPane.empty")}
          </p>
        ) : (
          <div className="gz-set-box__scroll">
            <table
              className="az-table gz-t gz-set-table gz-set-fixed"
              style={{ width: "100%" }}
            >
              <caption className="sr-only">
                {t("settings.rssPane.title")}
              </caption>
              <thead>
                <tr>
                  <th scope="col" style={{ width: "34%" }}>
                    {t("settings.rssPane.col.feed")}
                  </th>
                  <th scope="col" style={{ width: "10%" }}>
                    {t("settings.rssPane.col.every")}
                  </th>
                  <th scope="col" style={{ width: "10%" }}>
                    {t("settings.rssPane.col.rules")}
                  </th>
                  <th scope="col" style={{ width: "20%" }}>
                    {t("settings.rssPane.col.lastFetch")}
                  </th>
                  <th scope="col" style={{ width: "8%" }}>
                    {t("settings.rssPane.col.on")}
                  </th>
                  <th scope="col" className="gz-right" style={{ width: "18%" }}>
                    <span className="sr-only">
                      {t("settings.rssPane.col.actions")}
                    </span>
                  </th>
                </tr>
              </thead>
              <tbody>
                {list.map((f) => (
                  <tr
                    key={f.id}
                    className="az-table__row--click"
                    data-selected={f.id === sel}
                    onClick={() => {
                      setSel(f.id);
                      setEditing(null);
                    }}
                  >
                    <td>
                      <span className="az-table__primary">{f.name}</span>
                      <small>
                        <span className="gz-mono gz-set-url" title={f.url}>
                          {f.url}
                        </span>
                      </small>
                    </td>
                    <td>{intervalText(f.interval_minutes)}</td>
                    <td>
                      {f.rules === 0 ? (
                        <span className="hint">
                          {t("settings.rssPane.noRules")}
                        </span>
                      ) : (
                        f.rules
                      )}
                    </td>
                    <td>
                      <Status f={f} />
                      {f.last_taken > 0 && (
                        <small>
                          {t("settings.rssPane.added", { n: f.last_taken })}
                        </small>
                      )}
                    </td>
                    <td onClick={(e) => e.stopPropagation()}>
                      <Switch
                        aria-label={t("settings.rssPane.enable.aria", {
                          name: f.name,
                        })}
                        checked={f.enabled}
                        disabled={viewer}
                        onChange={(e) => void toggle(f, e.target.checked)}
                      />
                    </td>
                    <td
                      className="gz-right"
                      onClick={(e) => e.stopPropagation()}
                    >
                      <span style={{ display: "inline-flex" }}>
                        <IconButton
                          icon="refresh-cw"
                          label={t("settings.rssPane.fetchNow.aria", {
                            name: f.name,
                          })}
                          disabled={busy !== "" || viewer}
                          onClick={() => void fetchNow(f)}
                        />
                        <IconButton
                          icon="sliders-horizontal"
                          label={t("settings.rssPane.edit.aria", {
                            name: f.name,
                          })}
                          onClick={() => {
                            setSel(f.id);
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
        {list.some((f) => f.last_status === "error" && f.enabled) && (
          <p className="gz-set-err gz-rss-err" role="status">
            {list
              .filter((f) => f.last_status === "error" && f.enabled)
              .map(
                (f) =>
                  `${f.name}: ${f.last_error ?? t("settings.rssPane.couldNotBeRead")}`,
              )
              .join(" · ")}
          </p>
        )}
      </Box>
      {editing && (
        <RssFeedEditor
          key={editing === "new" ? "new" : current?.id}
          feed={editing === "new" ? null : (current ?? null)}
          push={push}
          viewer={viewer}
          onClose={() => setEditing(null)}
          onSaved={(f) => {
            setEditing(null);
            setSel(f.id);
            reload();
          }}
          onDeleted={() => {
            setEditing(null);
            reload();
          }}
        />
      )}
      {current && (
        <>
          <RssRules
            key={`rules-${current.id}`}
            feed={current}
            push={push}
            viewer={viewer}
            onChanged={() => {
              reload();
              setRulesTick((n) => n + 1);
            }}
          />
          <RssPreviewBox
            key={`preview-${current.id}-${rulesTick}`}
            feed={current}
            push={push}
          />
        </>
      )}
      <RssHistory tick={historyTick + (feeds.data ? 0 : 1)} />
    </>
  );
}
