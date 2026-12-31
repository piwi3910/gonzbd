import { useCallback, useEffect, useMemo, useState } from "react";
import { api } from "../api/client.ts";
import { Button, DropdownMenu, Meter, Switch } from "../ds/index.ts";
import { useLive } from "../events/useEventStream.ts";
import {
  formatBytes,
  formatNumber,
  formatSpeed,
  useSpeedMode,
} from "../format.ts";
import { t } from "../i18n/index.ts";
import {
  hrefFor,
  isSourcesTab,
  navigate,
  useHashParam,
  type SourcesTab,
} from "../router.ts";
import { useToasts } from "../ui/toasts.tsx";
import {
  Col,
  DataTable,
  EmptyBlock,
  ErrorBlock,
  FilterBar,
  Grid,
  LoadingBlock,
  PageHeader,
  Panel,
  ProtocolChip,
  SplitView,
  StatCard,
  StatePill,
  StatStrip,
  pillLook,
  SOURCE_STATES,
  type Column,
  type ProtocolKind,
} from "../v2/index.ts";
import { UsenetSettings } from "../servers/UsenetSettings.tsx";
import { WebFilesSettings } from "../settings/WebFilesSection.tsx";
import { SourceDetail } from "./SourceDetail.tsx";
import {
  errorLine,
  hasSwitch,
  reasonText,
  sourceName,
  splitId,
  KIND_TAB,
  TAB_KIND,
  type SourceItem,
  type SourcesResponse,
} from "./sourceModel.ts";
import "./sources.css";

const POLL_MS = 5000;
const KIND_ORDER: ProtocolKind[] = [
  "nzb",
  "torrent",
  "debrid",
  "remote",
  "http",
];
const KIND_LABEL: Record<ProtocolKind, () => string> = {
  nzb: () => t("app.route.usenet"),
  torrent: () => t("app.route.bittorrent"),
  debrid: () => t("app.route.debrid"),
  remote: () => t("app.route.remoteSources"),
  http: () => t("app.route.webSites"),
};
const KIND_ICON: Record<ProtocolKind, string> = {
  nzb: "newspaper",
  torrent: "magnet",
  debrid: "cloud-download",
  remote: "folder-sync",
  http: "globe",
};
const ADDABLE: ProtocolKind[] = ["nzb", "debrid", "remote", "http"];
const SETUP_KEY = {
  torrent: "protocols.setup.bittorrent",
  debrid: "protocols.setup.debrid",
  remote: "protocols.setup.remoteSources",
  http: "protocols.setup.webSites",
} as const;

/** The list of every source, loaded from GET /api/v1/sources and refreshed while the page is open. */
function useSources() {
  const live = useLive();
  const [data, setData] = useState<SourcesResponse | null>(null);
  const [failed, setFailed] = useState(false);
  const [tick, setTick] = useState(0);
  const reload = useCallback(() => setTick((n) => n + 1), []);
  useEffect(() => {
    let off = false;
    const get = () => {
      if (document.visibilityState === "hidden") return;
      api<SourcesResponse>("/api/v1/sources").then(
        (d) => {
          if (off) return;
          setData(d);
          setFailed(false);
        },
        () => !off && setFailed(true),
      );
    };
    get();
    const timer = setInterval(get, POLL_MS);
    return () => {
      off = true;
      clearInterval(timer);
    };
  }, [tick, live.refetchTick]);
  return { data, failed, reload };
}

const quotaCell = (s: SourceItem) => {
  const q = s.quota;
  if (!q) return "—";
  if (q.unit === "slots")
    return t("sources.quota.slots", { used: q.used, limit: q.limit });
  return (
    <span className="gz2-src-quota">
      <span>
        {t("sources.quota.bytes", {
          used: formatBytes(q.used),
          limit: formatBytes(q.limit),
        })}
      </span>
      <Meter value={q.used} max={Math.max(1, q.limit)} tone="auto" />
    </span>
  );
};

/**
 * The Sources page (GONZBD-288, G2Sources): every Usenet server, debrid account, remote source, site
 * with a login and the torrent network in one list (GONZBD-304), a filter by protocol and state, and
 * the selected source's editor at the right. The old tab addresses (`#/sources/usenet`) open the list
 * filtered by that protocol; the selected source is `?source=<id>` and a new one `?source=new:<kind>`.
 */
export function Sources({ param }: { param: string }) {
  useSpeedMode();
  const own = useToasts();
  const { data, failed, reload } = useSources();
  const [selected, select] = useHashParam("source");
  const [state, setState] = useState("all");
  const kind: ProtocolKind | "all" = isSourcesTab(param)
    ? TAB_KIND[param]
    : "all";
  const setKind = (k: string) =>
    navigate("sources", k === "all" ? "" : KIND_TAB[k as ProtocolKind]);

  const all = data?.sources ?? [];
  const count = (f: (s: SourceItem) => boolean) => all.filter(f).length;
  const rows = useMemo(
    () =>
      all.filter(
        (s) =>
          (kind === "all" || s.kind === kind) &&
          (state === "all" || s.state === state),
      ),
    [all, kind, state],
  );

  const adding = selected.startsWith("new:")
    ? (selected.slice(4) as ProtocolKind)
    : null;
  const current = adding ? undefined : all.find((s) => s.id === selected);

  async function toggle(s: SourceItem, enabled: boolean) {
    try {
      await api(`/api/v1/sources/${encodeURIComponent(s.id)}`, {
        method: "PATCH",
        body: { enabled },
      });
    } catch {
      own.push({ tone: "bad", title: t("common.couldNotSave") });
    }
    reload();
  }

  async function testAll() {
    await Promise.allSettled(
      all
        .filter((s) => s.kind === "nzb")
        .map((s) =>
          api(`/api/v1/servers/${encodeURIComponent(splitId(s.id).key)}/test`, {
            method: "POST",
          }),
        ),
    );
    reload();
  }

  const usenet = all.filter((s) => s.kind === "nzb");
  const torrent = all.find((s) => s.kind === "torrent");
  const debrid = all.filter((s) => s.kind === "debrid");
  const other = all.filter((s) => s.kind === "remote" || s.kind === "http");
  const sum = data?.summary;
  const up = sum ? sum.healthy + sum.idle : 0;

  const columns: Column<SourceItem>[] = [
    {
      id: "name",
      header: t("sources.col.source"),
      cell: (s) => (
        <span className="gz2-src-name">
          <b>{sourceName(s)}</b>
          {s.role && (
            <span className="gz2-src-sub">
              {s.role === "primary"
                ? t("servers.serverCard.primary")
                : t("servers.serverCard.fallback")}
            </span>
          )}
        </span>
      ),
    },
    {
      id: "kind",
      header: t("sources.col.kind"),
      cell: (s) => <ProtocolChip kind={s.kind} />,
      hideBelow: "sm",
    },
    {
      id: "state",
      header: t("sources.col.state"),
      cell: (s) => (
        <span className="gz2-src-name">
          <StatePill state={s.state} />
          {s.state_reason && (
            <span className="gz2-src-sub">{reasonText(s.state_reason)}</span>
          )}
        </span>
      ),
    },
    {
      id: "speed",
      header: t("sources.col.speed"),
      align: "end",
      cell: (s) => (s.speed_bps > 0 ? formatSpeed(s.speed_bps) : "—"),
    },
    {
      id: "conns",
      header: t("sources.col.conns"),
      align: "end",
      hideBelow: "md",
      cell: (s) => (s.connections == null ? "—" : formatNumber(s.connections)),
    },
    {
      id: "quota",
      header: t("sources.col.quota"),
      hideBelow: "md",
      cell: quotaCell,
    },
    {
      id: "error",
      header: t("sources.col.error"),
      hideBelow: "md",
      cell: (s) => errorLine(s.last_error) || "—",
    },
    {
      id: "on",
      header: t("sources.col.enabled"),
      align: "center",
      cell: (s) =>
        hasSwitch(s) ? (
          <span
            onClick={(e) => e.stopPropagation()}
            onKeyDown={(e) => e.stopPropagation()}
          >
            <Switch
              checked={s.enabled}
              aria-label={t("sources.switch", { name: sourceName(s) })}
              onChange={(e) => void toggle(s, e.target.checked)}
            />
          </span>
        ) : (
          "—"
        ),
    },
  ];

  const kindOptions = [
    { value: "all", label: t("sources.filter.all"), count: all.length },
    ...KIND_ORDER.map((k) => ({
      value: k,
      label: KIND_LABEL[k](),
      icon: KIND_ICON[k],
      count: count((s) => s.kind === k),
    })),
  ];
  const stateOptions = [
    { value: "all", label: t("sources.filter.all") },
    ...SOURCE_STATES.map((st) => ({
      value: st,
      label: pillLook(st).label,
      count: count((s) => s.state === st),
    })),
  ];

  const settingsKind = kind === "http" ? "http" : "nzb";
  const [panel, setPanel] = useState<"nzb" | "http">("nzb");
  useEffect(() => setPanel(settingsKind), [settingsKind]);

  const none =
    data && kind !== "all" && count((s) => s.kind === kind) === 0 ? (
      <EmptyBlock
        icon={KIND_ICON[kind]}
        title={
          kind === "nzb"
            ? t("servers.page.empty.title")
            : t("protocols.setup.title", { protocol: KIND_LABEL[kind]() })
        }
        description={
          kind === "nzb"
            ? t("servers.page.empty.description")
            : t(SETUP_KEY[kind])
        }
        action={
          ADDABLE.includes(kind) ? (
            <Button size="sm" icon="plus" onClick={() => select(`new:${kind}`)}>
              {t(`sources.add.${kind as "nzb"}`)}
            </Button>
          ) : undefined
        }
      />
    ) : data && all.length === 0 ? (
      <EmptyBlock
        icon="server"
        title={t("sources.empty.title")}
        description={t("sources.empty.description")}
      />
    ) : (
      <EmptyBlock icon="filter" title={t("sources.empty.filtered")} />
    );

  return (
    <div className="gz2-page">
      <PageHeader
        crumbs={[
          { label: "Gonzo", href: hrefFor("dashboard") },
          { label: t("app.route.sources") },
        ]}
        title={t("app.route.sources")}
        sub={sum ? t("sources.sub", { up, total: sum.total }) : undefined}
        actions={
          <>
            <Button
              variant="secondary"
              size="sm"
              icon="folder-input"
              onClick={() => navigate("import")}
            >
              {t("servers.page.import")}
            </Button>
            <Button
              variant="secondary"
              size="sm"
              icon="plug"
              disabled={usenet.length === 0}
              onClick={() => void testAll()}
            >
              {t("servers.page.testAll")}
            </Button>
            <DropdownMenu
              align="end"
              trigger={
                <Button size="sm" icon="plus">
                  {t("sources.add")}
                </Button>
              }
              items={ADDABLE.map((k) => ({
                label: t(`sources.add.${k as "nzb"}`),
                icon: KIND_ICON[k],
                onSelect: () => select(`new:${k}`),
              }))}
            />
          </>
        }
      />

      <StatStrip label={t("app.route.sources")}>
        <StatCard
          label={t("sources.stat.sources")}
          value={String(up)}
          unit={t("sources.stat.of", { total: sum?.total ?? 0 })}
          sub={t("sources.stat.problems", {
            slow: sum?.slow ?? 0,
            down: sum?.down ?? 0,
          })}
          tone={
            sum && sum.down > 0
              ? "bad"
              : sum && sum.slow > 0
                ? "warn"
                : undefined
          }
        />
        <StatCard
          label={t("app.route.usenet")}
          value={formatSpeed(usenet.reduce((n, s) => n + s.speed_bps, 0))}
          sub={t("sources.stat.servers", {
            n: usenet.length,
            conns: usenet.reduce((n, s) => n + (s.connections ?? 0), 0),
          })}
        />
        <StatCard
          label={t("sources.torrentNetwork")}
          value={torrent ? pillLook(torrent.state).label : "—"}
          sub={
            torrent?.connections != null
              ? t("sources.stat.peers", { n: torrent.connections })
              : undefined
          }
        />
        <StatCard
          label={t("app.route.debrid")}
          value={String(debrid.length)}
          sub={t("sources.stat.working", {
            n: debrid.filter((s) => s.state === "healthy" || s.state === "idle")
              .length,
          })}
        />
        <StatCard
          label={t("sources.stat.remote")}
          value={String(other.length)}
          sub={t("sources.stat.working", {
            n: other.filter((s) => s.state === "healthy" || s.state === "idle")
              .length,
          })}
        />
      </StatStrip>

      <div className="gz2-filters">
        <FilterBar
          label={t("sources.filter.kind")}
          value={kind}
          onChange={setKind}
          options={kindOptions}
        />
        <FilterBar
          label={t("sources.filter.state")}
          value={state}
          onChange={setState}
          options={stateOptions}
        />
      </div>

      <SplitView
        detailLabel={t("sources.detail")}
        onClose={() => select("")}
        list={
          failed && !data ? (
            <ErrorBlock onRetry={reload} />
          ) : !data ? (
            <LoadingBlock rows={6} />
          ) : (
            <DataTable
              label={t("sources.table")}
              rows={rows}
              rowKey={(s) => s.id}
              columns={columns}
              activeKey={current?.id ?? null}
              onActivate={(s) => select(s.id)}
              rowLabel={sourceName}
              empty={none}
            />
          )
        }
        detail={
          adding && ADDABLE.includes(adding) ? (
            <SourceDetail
              adding={adding}
              push={own.push}
              onChanged={reload}
              onClose={() => select("")}
            />
          ) : current ? (
            <SourceDetail
              source={current}
              push={own.push}
              onChanged={reload}
              onClose={() => select("")}
              onOpen={(id) => select(`server:${id}`)}
            />
          ) : null
        }
      />

      <Grid>
        <Col span={12}>
          <Panel
            title={t("sources.settings.title")}
            subtitle={t("sources.settings.sub")}
            actions={
              <FilterBar
                label={t("sources.settings.title")}
                value={panel}
                onChange={(v) => setPanel(v as "nzb" | "http")}
                options={[
                  { value: "nzb", label: t("app.route.usenet") },
                  { value: "http", label: t("app.route.webSites") },
                ]}
              />
            }
          >
            {panel === "nzb" ? (
              <UsenetSettings push={own.push} onChanged={reload} />
            ) : (
              <WebFilesSettings push={own.push} />
            )}
          </Panel>
        </Col>
      </Grid>
      {own.node}
    </div>
  );
}

export type { SourcesTab };
