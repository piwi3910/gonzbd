import { Icon } from "../ds/index.ts";
import { StatCard } from "./Stat.tsx";
import { Speed, SpeedUnit } from "../ui/SpeedUnit.tsx";
import { useRates } from "../metrics/rates.ts";
import {
  formatBytes,
  formatFixed,
  formatNumber,
  formatSpeed,
  useSpeedMode,
} from "../format.ts";
import { t } from "../i18n/index.ts";
import { useProtocolHealth } from "../protocols/health.tsx";
import { protocolName } from "../statistics/model.ts";
import { PROTOCOLS, PROTOCOL_ICONS } from "../ui/protocols.ts";
import {
  useDebridJobs,
  useProtocolSeries,
  useQueueProtocols,
  useSeedingTotals,
} from "./protocolData.ts";
import { protocolsInUse } from "./sections.ts";

// The cards of the protocols (GONZBD-281): the one count of what is downloading by protocol, and the
// cards of the sections of BitTorrent, Debrid and web and remote files.

/** Jobs waiting for their turn: not started yet. */
const waiting = (counts: Record<string, number>) =>
  (counts.queued ?? 0) + (counts.submitted ?? 0) + (counts.fetching_nzb ?? 0);

/** What is downloading, by protocol: a line for each protocol in use. */
export function DownloadsCard() {
  useSpeedMode();
  const health = useProtocolHealth();
  const queue = useQueueProtocols();
  const rates = useRates();
  const used = protocolsInUse(health);
  const rows = PROTOCOLS.filter(
    (p) => used.includes(p) || queue.some((q) => q.protocol === p),
  ).map((p) => {
    const q = queue.find((x) => x.protocol === p);
    return {
      protocol: p,
      downloading: q?.active_downloads ?? 0,
      waiting: q ? waiting(q.counts) : 0,
      speed: rates.protocol(p),
    };
  });
  const active = rows.reduce((a, r) => a + r.downloading, 0);
  return (
    <section className="az-card gz-panel" aria-labelledby="dash-downloads">
      <div className="gz-row">
        <h2 id="dash-downloads" className="gz-panel__title">
          {t("dashboard.downloads.title")}
        </h2>
        <span className="gz-mono gz-strong">{formatNumber(active)}</span>
      </div>
      <ul className="gz-protolist" aria-label={t("dashboard.downloads.aria")}>
        {rows.map((r) => (
          <li key={r.protocol} className="gz-row" data-protocol={r.protocol}>
            <span className="gz-protolist__name">
              <Icon name={PROTOCOL_ICONS[r.protocol]} size={14} />
              {protocolName(r.protocol)}
            </span>
            <span className="gz-panel__sub">
              {t("dashboard.downloads.row", {
                downloading: r.downloading,
                waiting: r.waiting,
              })}
            </span>
            <span className="gz-mono gz-strong">
              {r.downloading > 0 ? <Speed bps={r.speed} /> : "—"}
            </span>
          </li>
        ))}
      </ul>
    </section>
  );
}

/** BitTorrent: the peers of every torrent in the client, downloading or seeding. */
export function TorrentPeersCard() {
  const s = useSeedingTotals(true);
  return (
    <StatCard
      label={t("dashboard.torrent.peers")}
      value={s ? formatNumber(s.peers) : "—"}
      icon="users"
      sub={
        s
          ? t("dashboard.torrent.peersSub", {
              count: s.jobs,
              seeding: s.seeding,
            })
          : t("dashboard.dashboard.noData")
      }
    />
  );
}

/** BitTorrent: what the torrents upload. */
export function TorrentUploadCard() {
  useSpeedMode();
  const s = useSeedingTotals(true);
  const [num, unit] =
    s?.uploadPerSecond != null
      ? splitSpeed(formatSpeed(s.uploadPerSecond))
      : ["—", undefined];
  return (
    <StatCard
      label={t("dashboard.torrent.upload")}
      value={num}
      unit={unit ? <SpeedUnit unit={unit} /> : undefined}
      icon="arrow-up"
      sub={
        s
          ? t("dashboard.torrent.uploadSub", {
              size: formatBytes(s.uploadedBytes),
            })
          : t("dashboard.dashboard.noData")
      }
    />
  );
}

/** BitTorrent: uploaded over the data of every torrent (the size of those that seed, what the others hold). */
export function TorrentRatioCard() {
  const s = useSeedingTotals(true);
  return (
    <StatCard
      label={t("dashboard.torrent.ratio")}
      value={s?.ratio != null ? formatFixed(s.ratio, 2) : "—"}
      icon="scale"
      sub={
        s?.ratio != null
          ? t("dashboard.torrent.ratioSub", {
              up: formatBytes(s.uploadedBytes),
              size: formatBytes(s.sizeBytes),
            })
          : t("dashboard.torrent.ratioNone")
      }
    />
  );
}

/** BitTorrent: the torrents that seed, and those that still download. */
export function TorrentSeedingCard() {
  const s = useSeedingTotals(true);
  const q = useQueueProtocols().find((x) => x.protocol === "torrent");
  return (
    <StatCard
      label={t("dashboard.torrent.seeding")}
      value={s ? formatNumber(s.seeding) : "—"}
      unit={
        s ? t("dashboard.torrent.seedingUnit", { count: s.seeding }) : undefined
      }
      icon="sprout"
      sub={t("dashboard.torrent.seedingSub", {
        count: q?.active_downloads ?? 0,
      })}
    />
  );
}

/** Debrid: the jobs the service has not finished yet, and those it has. */
export function DebridConversionsCard() {
  const jobs = useDebridJobs(true);
  const at = (s: string) => jobs.filter((j) => j.remote === s).length;
  const converting = at("queued") + at("downloading");
  return (
    <StatCard
      label={t("dashboard.debrid.conversions")}
      value={formatNumber(converting)}
      unit={t("dashboard.debrid.conversionsUnit")}
      icon="cloud-download"
      sub={t("dashboard.debrid.conversionsSub", {
        ready: at("ready"),
        count: jobs.length,
      })}
    />
  );
}

/** Debrid: what the accounts delivered in the range, and whether they are valid. */
export function DebridUsageCard({ range }: { range: string }) {
  const series = useProtocolSeries(range);
  const d = useProtocolHealth()?.debrid;
  const bytes =
    series?.protocols.find((p) => p.protocol === "debrid")
      ?.decoded_bytes_total ?? 0;
  const [num, unit] = splitSize(formatBytes(bytes));
  return (
    <StatCard
      label={t("dashboard.debrid.usage")}
      value={num}
      unit={unit}
      icon="key-round"
      sub={
        d
          ? [
              t("dashboard.debrid.accounts", {
                valid: d.valid,
                total: d.total,
              }),
              d.untested > 0
                ? t("dashboard.debrid.untested", { count: d.untested })
                : "",
            ]
              .filter(Boolean)
              .join(" · ")
          : t("dashboard.dashboard.noData")
      }
    />
  );
}

/** Web and remote files: the transfers running now and their speed. */
export function WebTransfersCard() {
  useSpeedMode();
  const queue = useQueueProtocols().filter(
    (q) => q.protocol === "http" || q.protocol === "remote",
  );
  const rates = useRates();
  const active = queue.reduce((a, q) => a + q.active_downloads, 0);
  const waiters = queue.reduce((a, q) => a + waiting(q.counts), 0);
  const speed = rates.protocol("http") + rates.protocol("remote");
  return (
    <StatCard
      label={t("dashboard.web.transfers")}
      value={formatNumber(active)}
      unit={t("dashboard.web.transfersUnit", { count: active })}
      icon="globe"
      sub={
        active > 0
          ? t("dashboard.web.transfersSub", {
              speed: formatSpeed(speed),
              waiting: waiters,
            })
          : t("dashboard.web.transfersIdle", { waiting: waiters })
      }
    />
  );
}

/** Web and remote files: the remote locations that answer, and the sites with headers of their own. */
export function WebSourcesCard() {
  const h = useProtocolHealth();
  const r = h?.remote_sources;
  const w = h?.web_sites;
  return (
    <StatCard
      label={t("dashboard.web.sources")}
      value={r ? formatNumber(r.reachable) : formatNumber(w?.sites ?? 0)}
      unit={
        r
          ? t("dashboard.web.sourcesOf", { total: r.total })
          : t("dashboard.web.sitesUnit")
      }
      icon="server"
      sub={
        [
          r && r.unreachable > 0
            ? t("dashboard.web.unreachable", { count: r.unreachable })
            : "",
          r && r.untested > 0
            ? t("dashboard.web.untested", { count: r.untested })
            : "",
          r && w ? t("dashboard.web.sites", { count: w.sites }) : "",
        ]
          .filter(Boolean)
          .join(" · ") || t("dashboard.web.sourcesNone")
      }
    />
  );
}

/** "12.3 MiB/s" as ["12.3", "MiB/s"]. */
function splitSpeed(text: string): [string, string] {
  const i = text.lastIndexOf(" ");
  return [text.slice(0, i), text.slice(i + 1)];
}
const splitSize = splitSpeed;
