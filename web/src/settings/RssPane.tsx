import { useEffect, useRef, useState } from "react";
import { api, ApiError } from "../api/client.ts";
import { Badge, Button, IconButton, Switch } from "../ds/index.ts";
import { formatClock } from "../format.ts";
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
  if (!f.enabled) return <Badge>Off</Badge>;
  if (f.last_status === "error")
    return (
      <span title={f.last_error}>
        <Badge tone="bad" icon="triangle-alert">
          Error
        </Badge>
      </span>
    );
  if (f.last_status === "ok" && f.last_fetch_at)
    return (
      <Badge tone="good">{`${f.last_items} items · ${formatClock(f.last_fetch_at)}`}</Badge>
    );
  return <span className="hint">Not fetched yet</span>;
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
    const t = setInterval(reload, 20_000);
    return () => clearInterval(t);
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
        what="the RSS feeds"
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
        title: `Could not change ${f.name}`,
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
          title: `${f.name} could not be read`,
          body: r.error,
        });
      else if (r.seeded)
        push({
          tone: "good",
          title: `${f.name} read`,
          body: `${r.items} items marked as seen. Anything new from now on is checked against the rules.`,
        });
      else
        push({
          tone: "good",
          title: `${f.name} read`,
          body: `${r.items} items, ${r.taken} added.`,
        });
      setHistoryTick((n) => n + 1);
    } catch (e) {
      push({
        tone: "bad",
        title: `Could not fetch ${f.name}`,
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
        title: "Fetching every feed",
        body: "Results show in the list in a moment.",
      });
      setTimeout(() => {
        reload();
        setHistoryTick((n) => n + 1);
      }, 4000);
    } catch (e) {
      if (e instanceof ApiError && e.status === 501)
        push({ tone: "bad", title: "RSS feeds are not available" });
      else
        push({
          tone: "bad",
          title: "Could not start the fetch",
          body: errorText(e),
        });
    } finally {
      setBusy("");
    }
  }

  return (
    <>
      <Box
        title="RSS feeds"
        sub="gonzbd reads each feed on its interval and adds the items its rules accept. An item that no accept rule takes is ignored, so a feed with no rules adds nothing. The first fetch of a feed marks what it lists as seen."
        actions={
          <>
            <Button
              variant="secondary"
              size="sm"
              icon="refresh-cw"
              disabled={busy !== "" || viewer || list.length === 0}
              onClick={() => void fetchAll()}
            >
              Fetch all now
            </Button>
            <Button
              size="sm"
              icon="plus"
              disabled={viewer}
              onClick={() => setEditing("new")}
            >
              Add feed
            </Button>
          </>
        }
      >
        {list.length === 0 ? (
          <p className="hint gz-set-box__empty">
            No feeds yet. Add the RSS address of an indexer, then give it rules
            for what to take.
          </p>
        ) : (
          <div className="gz-set-box__scroll">
            <table
              className="az-table gz-t gz-set-table gz-set-fixed"
              style={{ width: "100%" }}
            >
              <caption className="sr-only">RSS feeds</caption>
              <thead>
                <tr>
                  <th scope="col" style={{ width: "34%" }}>
                    Feed
                  </th>
                  <th scope="col" style={{ width: "10%" }}>
                    Every
                  </th>
                  <th scope="col" style={{ width: "10%" }}>
                    Rules
                  </th>
                  <th scope="col" style={{ width: "20%" }}>
                    Last fetch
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
                        <span className="hint">None</span>
                      ) : (
                        f.rules
                      )}
                    </td>
                    <td>
                      <Status f={f} />
                      {f.last_taken > 0 && (
                        <small>{`${f.last_taken} added`}</small>
                      )}
                    </td>
                    <td onClick={(e) => e.stopPropagation()}>
                      <Switch
                        aria-label={`Enable ${f.name}`}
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
                          label={`Fetch ${f.name} now`}
                          disabled={busy !== "" || viewer}
                          onClick={() => void fetchNow(f)}
                        />
                        <IconButton
                          icon="sliders-horizontal"
                          label={`Edit ${f.name}`}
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
              .map((f) => `${f.name}: ${f.last_error ?? "could not be read"}`)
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
