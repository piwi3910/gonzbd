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
import { t } from "../i18n/index.ts";
import { PageHead } from "../shell/PageHead.tsx";
import { ErrorAlert, LoadingBlock } from "../states/States.tsx";
import { useActivityList, useLogs } from "./hooks.ts";
import {
  activityCsv,
  clockSeconds,
  eventText,
  groupByDay,
  logLine,
  lookOf,
  sources,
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
    const timer = setTimeout(() => setV(value), ms);
    return () => clearTimeout(timer);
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
  const text = eventText(e);
  return (
    <li className={"gz-actrow" + (e.read ? "" : " gz-actrow--unread")}>
      {e.read ? (
        <span className="gz-actrow__nodot" />
      ) : (
        <button
          type="button"
          className="gz-actrow__dotbtn"
          aria-label={t("activity.row.markRead.aria", { title: text.title })}
          onClick={() => onRead(e.id)}
        >
          <span className="az-dot" />
        </button>
      )}
      <span className={`gz-actrow__icon gz-tone--${look.tone}`}>
        <Icon name={look.icon} size={16} />
      </span>
      <div className="gz-actrow__text">
        <b>
          {text.newJobId && e.target_id ? (
            <a href={`#/job/${e.target_id}`}>{text.title}</a>
          ) : (
            text.title
          )}
        </b>
        {text.detail && <span>{text.detail}</span>}
        {text.newJobId && (
          <a href={`#/job/${text.newJobId}`}>{t("activity.retry.openNew")}</a>
        )}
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
    { id: "all", label: t("activity.tabs.all"), count: c.all },
    { id: "unread", label: t("activity.tabs.unread"), count: c.unread },
    { id: "warn", label: t("activity.tabs.warnings"), count: c.warn },
    { id: "err", label: t("activity.tabs.errors"), count: c.error },
    { id: "audit", label: t("activity.tabs.audit"), count: c.audit },
  ];
  const logText = [...logs.lines].reverse().map(logLine).join("\n");
  const raised = logs.state?.until
    ? logs.state.level !== logs.state.base
    : false;

  return (
    <>
      <PageHead
        eyebrow={t("activity.page.eyebrow")}
        title={t("activity.page.title")}
        sub={t("activity.page.sub")}
        actions={
          <>
            <Switch
              label={t("activity.page.follow")}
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
              {t("activity.page.markAllRead")}
            </Button>
            <Button
              variant="secondary"
              size="sm"
              icon="file-down"
              disabled={list.events.length === 0}
              onClick={() =>
                download(
                  "gonzo-activity.csv",
                  "text/csv",
                  activityCsv(list.events),
                )
              }
            >
              {t("activity.page.export")}
            </Button>
          </>
        }
      />
      {list.error && (
        <ErrorAlert
          title={t("activity.hooks.loadFailed")}
          action={
            <Button size="sm" variant="secondary" onClick={list.reload}>
              {t("common.retry")}
            </Button>
          }
        >
          {list.error}
        </ErrorAlert>
      )}
      <div className="gz-actcols">
        <div className="gz-actmain">
          <section
            className="az-card gz-actcard"
            aria-label={t("activity.list.aria")}
          >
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
                    placeholder={t("activity.filters.search")}
                    aria-label={t("activity.filters.search")}
                    value={search}
                    onChange={(e) => setSearch(e.target.value)}
                  />
                </div>
                <div className="gz-actsource">
                  <Select
                    size="sm"
                    aria-label={t("activity.filters.source")}
                    options={sources()}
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
                label={t("activity.list.loading")}
              />
            ) : list.events.length === 0 ? (
              <EmptyState
                icon="scroll-text"
                title={
                  tab === "all" && !q && !source
                    ? t("activity.empty.title")
                    : t("activity.empty.noMatch")
                }
                description={
                  tab === "all" && !q && !source
                    ? t("activity.empty.body")
                    : t("activity.empty.noMatchBody")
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
                      {list.loadingMore
                        ? t("common.loading")
                        : t("activity.list.loadEarlier")}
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
                <h2 id="rawlogs-h">{t("activity.logs.title")}</h2>
                <p>{t("activity.logs.sub")}</p>
              </div>
              <SegmentedControl
                options={LEVELS}
                value={level}
                onChange={setLevel}
                mono
                aria-label={t("activity.logs.level")}
              />
            </div>
            {logs.error && (
              <ErrorAlert title={t("activity.hooks.logFailed")}>
                {logs.error}
              </ErrorAlert>
            )}
            <CodeBlock
              title="gonzo.log · tail"
              code={logText || t("activity.logs.empty")}
              maxHeight={520}
            />
            {level === "debug" &&
              logs.state &&
              logs.state.level !== "debug" && (
                <p className="gz-rawlogs__hint">
                  {t("activity.logs.debugHint")}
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
                    "gonzo.log",
                    "text/plain",
                    [...logs.lines].map(logLine).join("\n") + "\n",
                  )
                }
              >
                {t("activity.logs.download")}
              </Button>
              {raised && logs.state?.until ? (
                <Button
                  variant="ghost"
                  size="sm"
                  icon="activity"
                  onClick={() => void logs.raise(0)}
                >
                  {t("activity.logs.debugUntil", {
                    time: formatClock(logs.state.until),
                  })}
                </Button>
              ) : (
                <Button
                  variant="ghost"
                  size="sm"
                  icon="activity"
                  onClick={() => void logs.raise(15)}
                >
                  {t("activity.logs.debug15")}
                </Button>
              )}
            </div>
          </section>
        </div>
      </div>
    </>
  );
}
