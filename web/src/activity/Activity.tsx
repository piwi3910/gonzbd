import { useEffect, useMemo, useState } from "react";
import {
  Badge,
  Button,
  CodeBlock,
  EmptyState,
  Icon,
  Input,
  SegmentedControl,
  Select,
  Switch,
  Tabs,
} from "../ds/index.ts";
import { formatClock } from "../format.ts";
import { PageHead } from "../shell/PageHead.tsx";
import { ErrorAlert, LoadingBlock } from "../states/States.tsx";
import { useActivityList, useLogs } from "./hooks.ts";
import {
  activityCsv,
  clockSeconds,
  groupByDay,
  logLine,
  lookOf,
  SOURCES,
  sourceLabel,
  type ActivityEvent,
  type TabId,
} from "./model.ts";
import "./activity.css";

const LEVELS = ["debug", "info", "warn", "error"];

function download(name: string, type: string, text: string) {
  const url = URL.createObjectURL(new Blob([text], { type }));
  const a = document.createElement("a");
  a.href = url;
  a.download = name;
  a.click();
  URL.revokeObjectURL(url);
}

/** Debounces a value, so typing in the search box does not query on every key. */
function useDebounced<T>(value: T, ms: number): T {
  const [v, setV] = useState(value);
  useEffect(() => {
    const t = setTimeout(() => setV(value), ms);
    return () => clearTimeout(t);
  }, [value, ms]);
  return v;
}

function EntryRow({
  e,
  onRead,
}: {
  e: ActivityEvent;
  onRead: (id: number) => void;
}) {
  const look = lookOf(e);
  return (
    <li className={"gz-actrow" + (e.read ? "" : " gz-actrow--unread")}>
      {e.read ? (
        <span className="gz-actrow__nodot" />
      ) : (
        <button
          type="button"
          className="gz-actrow__dotbtn"
          aria-label={`Mark as read: ${e.title}`}
          onClick={() => onRead(e.id)}
        >
          <span className="az-dot" />
        </button>
      )}
      <span className={`gz-actrow__icon gz-tone--${look.tone}`}>
        <Icon name={look.icon} size={16} />
      </span>
      <div className="gz-actrow__text">
        <b>{e.title}</b>
        {e.detail && <span>{e.detail}</span>}
      </div>
      <div className="gz-actrow__meta">
        <time className="gz-mono" dateTime={e.at}>
          {clockSeconds(e.at)}
        </time>
        <Badge tone="outline">{sourceLabel(e.source)}</Badge>
      </div>
    </li>
  );
}

/** The activity log with the raw log tail beside it. */
export function Activity() {
  const [tab, setTab] = useState<TabId>("all");
  const [source, setSource] = useState("");
  const [search, setSearch] = useState("");
  const [follow, setFollow] = useState(true);
  const [level, setLevel] = useState("info");
  const q = useDebounced(search, 250);
  const list = useActivityList({ tab, source, q }, follow);
  const logs = useLogs(level);
  const groups = useMemo(() => groupByDay(list.events), [list.events]);
  const c = list.counts;

  const tabs = [
    { id: "all", label: "All", count: c.all },
    { id: "unread", label: "Unread", count: c.unread },
    { id: "warn", label: "Warnings", count: c.warn },
    { id: "err", label: "Errors", count: c.error },
    { id: "audit", label: "Audit", count: c.audit },
  ];
  const logText = [...logs.lines].reverse().map(logLine).join("\n");
  const raised = logs.state?.until
    ? logs.state.level !== logs.state.base
    : false;

  return (
    <>
      <PageHead
        eyebrow="System"
        title="Activity log"
        sub="Everything gonzbd did and everything done to it, newest first. Secrets are redacted"
        actions={
          <>
            <Switch
              label="Follow live"
              checked={follow}
              onChange={(e) => setFollow(e.target.checked)}
            />
            <Button
              variant="secondary"
              size="sm"
              icon="check"
              disabled={c.unread === 0}
              onClick={() => void list.markRead({ all: true })}
            >
              Mark all read
            </Button>
            <Button
              variant="secondary"
              size="sm"
              icon="file-down"
              disabled={list.events.length === 0}
              onClick={() =>
                download(
                  "gonzbd-activity.csv",
                  "text/csv",
                  activityCsv(list.events),
                )
              }
            >
              Export
            </Button>
          </>
        }
      />
      {list.error && (
        <ErrorAlert
          title="Could not load the activity log"
          action={
            <Button size="sm" variant="secondary" onClick={list.reload}>
              Retry
            </Button>
          }
        >
          {list.error}
        </ErrorAlert>
      )}
      <div className="gz-actcols">
        <div className="gz-actmain">
          <section className="az-card gz-actcard" aria-label="Activity">
            <div className="gz-acthead">
              <Tabs
                items={tabs}
                value={tab}
                onChange={(id) => setTab(id as TabId)}
              />
              <div className="gz-actfilters">
                <div className="gz-actsearch">
                  <Input
                    size="sm"
                    icon="search"
                    placeholder="Search events"
                    aria-label="Search events"
                    value={search}
                    onChange={(e) => setSearch(e.target.value)}
                  />
                </div>
                <div className="gz-actsource">
                  <Select
                    size="sm"
                    aria-label="Source"
                    options={SOURCES}
                    value={tab === "audit" ? "audit" : source}
                    disabled={tab === "audit"}
                    onChange={(e) => setSource(e.target.value)}
                  />
                </div>
              </div>
            </div>
            {list.loading && list.events.length === 0 ? (
              <LoadingBlock
                cards={0}
                rows={5}
                label="Loading the activity log"
              />
            ) : list.events.length === 0 ? (
              <EmptyState
                icon="scroll-text"
                title={
                  tab === "all" && !q && !source
                    ? "Nothing has happened yet"
                    : "No entries match"
                }
                description={
                  tab === "all" && !q && !source
                    ? "Jobs finishing, servers going down, setting changes and sign-ins show up here."
                    : "Change the tab, the source or the search to see more."
                }
              />
            ) : (
              <>
                {groups.map((g) => (
                  <div key={g.key}>
                    <div className="gz-actday">
                      <span className="az-eyebrow">{g.heading}</span>
                    </div>
                    <ul className="gz-actlist" aria-label={g.heading}>
                      {g.events.map((e) => (
                        <EntryRow
                          key={e.id}
                          e={e}
                          onRead={(id) => void list.markRead({ ids: [id] })}
                        />
                      ))}
                    </ul>
                  </div>
                ))}
                {list.hasMore && (
                  <div className="gz-actmore">
                    <button
                      type="button"
                      className="gz-linkbtn"
                      disabled={list.loadingMore}
                      onClick={list.loadMore}
                    >
                      {list.loadingMore ? "Loading…" : "Load earlier events"}
                    </button>
                  </div>
                )}
              </>
            )}
          </section>
        </div>
        <div className="gz-actside">
          <section className="az-card gz-rawlogs" aria-labelledby="rawlogs-h">
            <div className="gz-rawlogs__head">
              <div>
                <h2 id="rawlogs-h">Raw logs</h2>
                <p>Structured JSON, redacted</p>
              </div>
              <SegmentedControl
                options={LEVELS}
                value={level}
                onChange={setLevel}
                mono
                aria-label="Level"
              />
            </div>
            {logs.error && (
              <ErrorAlert title="Could not load the log">
                {logs.error}
              </ErrorAlert>
            )}
            <CodeBlock
              title="gonzbd.log · tail"
              code={logText || "No log lines at this level yet."}
              maxHeight={520}
            />
            {level === "debug" &&
              logs.state &&
              logs.state.level !== "debug" && (
                <p className="gz-rawlogs__hint">
                  Debug lines are only kept while debug logging is on.
                </p>
              )}
            <div className="gz-rawlogs__actions">
              <Button
                variant="secondary"
                size="sm"
                icon="file-down"
                disabled={logs.lines.length === 0}
                onClick={() =>
                  download(
                    "gonzbd.log",
                    "text/plain",
                    [...logs.lines].map(logLine).join("\n") + "\n",
                  )
                }
              >
                Download logs
              </Button>
              {raised && logs.state?.until ? (
                <Button
                  variant="ghost"
                  size="sm"
                  icon="activity"
                  onClick={() => void logs.raise(0)}
                >
                  Debug until {formatClock(logs.state.until)} · Stop
                </Button>
              ) : (
                <Button
                  variant="ghost"
                  size="sm"
                  icon="activity"
                  onClick={() => void logs.raise(15)}
                >
                  Debug for 15 min
                </Button>
              )}
            </div>
          </section>
        </div>
      </div>
    </>
  );
}
