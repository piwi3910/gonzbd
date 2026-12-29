import { Icon } from "../ds/index.ts";
import { ProtocolSection } from "../dashboard/ProtocolSection.tsx";
import {
  useDebridJobs,
  useProtocolSeries,
  useQueueProtocols,
  useSeedingTotals,
} from "../dashboard/protocolData.ts";
import { sectionRoutes, type SectionDef } from "../dashboard/sections.ts";
import { useLive } from "../events/useEventStream.ts";
import {
  formatBytes,
  formatFixed,
  formatNumber,
  formatSpeed,
  useSpeedMode,
} from "../format.ts";
import { t } from "../i18n/index.ts";
import { HealthLines, useProtocolHealth } from "../protocols/health.tsx";
import { protocolName } from "../statistics/model.ts";
import { PROTOCOL_ICONS } from "../ui/protocols.ts";

// The phone's version of the sections of the dashboard (GONZBD-281): the same split, a few figures per
// protocol in use instead of cards.

/** The health lines of the protocols of a section. */
const LINES: Record<SectionDef["id"], string[]> = {
  usenet: ["usenet"],
  torrent: ["bittorrent"],
  debrid: ["debrid"],
  web: ["web-sites", "remote-sources"],
};

function Fact({ label, value }: { label: string; value: string }) {
  return (
    <div className="gz-md__fact">
      <span className="az-eyebrow">{label}</span>
      <b className="gz-md__big">{value}</b>
    </div>
  );
}

function UsenetFacts() {
  const m = useLive().stream.metrics;
  const servers = m?.servers ?? [];
  const conns = servers.reduce((a, s) => a + s.active_connections, 0);
  const total = m ? m.articles.ok + m.articles.missing + m.articles.failed : 0;
  return (
    <div className="gz-md__facts">
      <Fact
        label={t("dashboard.dashboard.connections")}
        value={servers.length ? formatNumber(conns) : "—"}
      />
      <Fact
        label={t("dashboard.dashboard.health")}
        value={
          m && total > 0
            ? `${formatFixed(100 - (m.articles.missing / total) * 100, 2)}%`
            : "—"
        }
      />
    </div>
  );
}

function TorrentFacts() {
  useSpeedMode();
  const s = useSeedingTotals(true);
  return (
    <div className="gz-md__facts">
      <Fact
        label={t("dashboard.torrent.peers")}
        value={s ? formatNumber(s.peers) : "—"}
      />
      <Fact
        label={t("dashboard.torrent.upload")}
        value={
          s?.uploadPerSecond != null ? formatSpeed(s.uploadPerSecond) : "—"
        }
      />
      <Fact
        label={t("dashboard.torrent.ratio")}
        value={s?.ratio != null ? formatFixed(s.ratio, 2) : "—"}
      />
      <Fact
        label={t("dashboard.torrent.seeding")}
        value={s ? formatNumber(s.seeding) : "—"}
      />
    </div>
  );
}

function DebridFacts() {
  const jobs = useDebridJobs(true);
  const series = useProtocolSeries("24h");
  const converting = jobs.filter(
    (j) => j.remote === "queued" || j.remote === "downloading",
  ).length;
  const bytes =
    series?.protocols.find((p) => p.protocol === "debrid")
      ?.decoded_bytes_total ?? 0;
  return (
    <div className="gz-md__facts">
      <Fact
        label={t("dashboard.debrid.conversions")}
        value={formatNumber(converting)}
      />
      <Fact label={t("dashboard.debrid.usage")} value={formatBytes(bytes)} />
    </div>
  );
}

function WebFacts() {
  const h = useProtocolHealth();
  const queue = useQueueProtocols().filter(
    (q) => q.protocol === "http" || q.protocol === "remote",
  );
  const r = h?.remote_sources;
  return (
    <div className="gz-md__facts">
      <Fact
        label={t("dashboard.web.transfers")}
        value={formatNumber(queue.reduce((a, q) => a + q.active_downloads, 0))}
      />
      <Fact
        label={t("dashboard.web.sources")}
        value={
          r
            ? `${formatNumber(r.reachable)} ${t("dashboard.web.sourcesOf", { total: r.total })}`
            : formatNumber(h?.web_sites?.sites ?? 0)
        }
      />
    </div>
  );
}

const FACTS: Record<SectionDef["id"], () => React.ReactNode> = {
  usenet: () => <UsenetFacts />,
  torrent: () => <TorrentFacts />,
  debrid: () => <DebridFacts />,
  web: () => <WebFacts />,
};

/** One protocol in use: its health line from the shell's summary, and its figures. */
export function MobileSection({
  def,
  children,
}: {
  def: SectionDef;
  /** Extra content of the section, below the figures. */
  children?: React.ReactNode;
}) {
  const health = useProtocolHealth();
  const routes = sectionRoutes(def.id, health);
  if (routes.length === 0) return null;
  return (
    <div
      className="az-card gz-md__stat gz-md__section"
      data-testid="md-section"
    >
      <ProtocolSection def={def} routes={routes}>
        {def.id !== "usenet" && <HealthLines ids={LINES[def.id]} />}
        {FACTS[def.id]()}
        {children}
      </ProtocolSection>
    </div>
  );
}

/** The active downloads by protocol, one line each, and the volume of the last 24 hours. */
export function MobileProtocols() {
  useSpeedMode();
  const queue = useQueueProtocols();
  const series = useProtocolSeries("24h");
  const rows = (series?.protocols ?? []).filter(
    (p) => p.decoded_bytes_total > 0,
  );
  return (
    <>
      <section
        className="az-card gz-md__stat"
        aria-label={t("dashboard.downloads.title")}
        data-testid="md-downloads"
      >
        <span className="az-eyebrow">{t("dashboard.downloads.title")}</span>
        {queue.length === 0 && (
          <span className="gz-md__muted">{t("common.none")}</span>
        )}
        <ul className="gz-protolist" aria-label={t("dashboard.downloads.aria")}>
          {queue.map((q) => (
            <li key={q.protocol} className="gz-row">
              <span className="gz-protolist__name">
                <Icon name={PROTOCOL_ICONS[q.protocol]} size={14} />
                {protocolName(q.protocol)}
              </span>
              <span className="gz-md__muted">
                {t("dashboard.downloads.row", {
                  downloading: q.active_downloads,
                  waiting:
                    (q.counts.queued ?? 0) +
                    (q.counts.submitted ?? 0) +
                    (q.counts.fetching_nzb ?? 0),
                })}
              </span>
            </li>
          ))}
        </ul>
      </section>
      <section
        className="az-card gz-md__stat"
        aria-label={t("prefs.cards.protocolVolume.label")}
        data-testid="md-volume"
      >
        <span className="az-eyebrow">
          {t("prefs.cards.protocolVolume.label")}
        </span>
        <span className="gz-md__muted">
          {t("mobile.mobileDashboard.last24h")}
        </span>
        {rows.length === 0 ? (
          <span className="gz-md__muted">
            {t("dashboard.protocols.volume.none")}
          </span>
        ) : (
          <ul className="gz-protolist">
            {rows.map((p) => (
              <li key={p.protocol} className="gz-row">
                <span className="gz-protolist__name">
                  <Icon name={PROTOCOL_ICONS[p.protocol]} size={14} />
                  {protocolName(p.protocol)}
                </span>
                <span className="gz-mono gz-strong">
                  {formatBytes(p.decoded_bytes_total)}
                </span>
              </li>
            ))}
          </ul>
        )}
      </section>
    </>
  );
}
