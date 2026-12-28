import { t } from "../i18n/index.ts";
import type {
  ChecksumState,
  DebridSourceInfo,
  HttpSourceInfo,
  JobSettings,
  MirrorInfo,
  Protocol,
  RemoteSourceInfo,
} from "../api/types.ts";
import { Badge, Meter, PropertyList } from "../ds/index.ts";
import { formatBytes, formatNumber, formatPercent } from "../format.ts";

const CHECKSUM_TONE: Record<
  ChecksumState,
  "neutral" | "info" | "good" | "bad"
> = {
  pending: "neutral",
  verifying: "info",
  verified: "good",
  mismatch: "bad",
};

const MIRROR_TONE: Record<MirrorInfo["state"], "good" | "neutral" | "bad"> = {
  active: "good",
  standby: "neutral",
  dropped: "bad",
};

const unknown = () => t("job.source.web.unknown");

/** The text of a mirror state, a checksum state, what was sent to a service and what a service reports. */
const mirrorState = (s: MirrorInfo["state"]) => {
  switch (s) {
    case "active":
      return t("job.source.mirror.active");
    case "standby":
      return t("job.source.mirror.standby");
    case "dropped":
      return t("job.source.mirror.dropped");
  }
};

const checksumState = (s: ChecksumState) => {
  switch (s) {
    case "pending":
      return t("job.source.checksum.pending");
    case "verifying":
      return t("job.source.checksum.verifying");
    case "verified":
      return t("job.source.checksum.verified");
    case "mismatch":
      return t("job.source.checksum.mismatch");
  }
};

const debridInput = (i: DebridSourceInfo["input"]) => {
  switch (i) {
    case "magnet":
      return t("job.source.debrid.input.magnet");
    case "torrent":
      return t("job.source.debrid.input.torrent");
    case "link":
      return t("job.source.debrid.input.link");
  }
};

const debridStatus = (s: DebridSourceInfo["status"]) => {
  switch (s) {
    case "queued":
      return t("job.source.debrid.status.queued");
    case "downloading":
      return t("job.source.debrid.status.downloading");
    case "ready":
      return t("job.source.debrid.status.ready");
    default:
      return unknown();
  }
};

/** Where a web file comes from: the address, what the server allows, the mirrors, the checksum and the retries. */
function webRows(h: HttpSourceInfo) {
  const c = h.checksum;
  return [
    { label: t("job.source.web.address"), value: h.url, mono: true },
    ...(h.filename
      ? [{ label: t("job.source.web.file"), value: h.filename, mono: true }]
      : []),
    {
      label: t("queue.queueTable.size"),
      value: h.size > 0 ? formatBytes(h.size) : unknown(),
    },
    {
      label: t("job.source.web.resume"),
      value:
        h.resume === null
          ? unknown()
          : h.resume
            ? t("job.source.web.resume.yes")
            : t("job.source.web.resume.no"),
    },
    ...(h.live
      ? [
          {
            label: t("job.source.web.connections"),
            value: formatNumber(h.live.connections),
          },
          {
            label: t("job.source.web.retries"),
            value: formatNumber(h.live.retries),
          },
        ]
      : []),
    ...(c
      ? [
          {
            label: t("job.source.web.checksum"),
            value: (
              <>
                <span className="gz-mono gz-job-m__wrap">
                  {c.algorithm}:{c.value}
                </span>{" "}
                <Badge tone={CHECKSUM_TONE[c.state]}>
                  {checksumState(c.state)}
                </Badge>
              </>
            ),
          },
        ]
      : []),
  ];
}

function remoteRows(r: RemoteSourceInfo) {
  return [
    {
      label: t("job.sidePanels.source"),
      value: r.source
        ? `${r.source}${r.kind ? ` · ${r.kind.toUpperCase()}` : ""}`
        : t("job.source.remote.gone"),
    },
    ...(r.host
      ? [{ label: t("job.source.remote.host"), value: r.host, mono: true }]
      : []),
    {
      label: t("job.source.remote.path"),
      value: r.path || t("job.source.remote.whole"),
      mono: !!r.path,
    },
    {
      label: t("job.source.remote.files"),
      value:
        r.files > 0
          ? t("job.source.remote.filesValue", {
              done: formatNumber(r.files_done),
              total: formatNumber(r.files),
              bytesDone: formatBytes(r.bytes_done),
              bytes: formatBytes(r.bytes),
            })
          : t("job.source.remote.notListed"),
    },
    {
      label: t("job.source.remote.copy"),
      value: r.delete_remote
        ? t("job.source.remote.copy.delete")
        : t("job.source.remote.copy.keep"),
    },
  ];
}

function debridRows(d: DebridSourceInfo) {
  return [
    {
      label: t("job.source.debrid.service"),
      value: d.service_label || d.service || t("job.source.debrid.gone"),
    },
    {
      label: t("job.source.debrid.account"),
      value: d.account || t("job.source.debrid.gone"),
    },
    { label: t("job.source.debrid.input"), value: debridInput(d.input) },
    {
      label: t("job.source.debrid.status"),
      value: d.remote_deleted
        ? t("job.source.debrid.deleted")
        : debridStatus(d.status),
    },
  ];
}

function Mirrors({ mirrors }: { mirrors: MirrorInfo[] }) {
  return (
    <div
      className="gz-scroll"
      tabIndex={0}
      role="region"
      aria-label={t("job.source.web.mirrors")}
    >
      <table className="az-table gz-ft">
        <caption className="gz-panel__sub">
          {t("job.source.web.mirrors")}
        </caption>
        <thead>
          <tr>
            <th scope="col">{t("job.source.mirror.host")}</th>
            <th scope="col">{t("queue.queueTable.priority")}</th>
            <th scope="col">{t("job.source.mirror.state")}</th>
          </tr>
        </thead>
        <tbody>
          {mirrors.map((m, i) => (
            <tr key={i}>
              <td className="gz-ft__name" title={m.url}>
                {m.host}
              </td>
              <td>{m.priority}</td>
              <td>
                <Badge tone={MIRROR_TONE[m.state]}>
                  {mirrorState(m.state)}
                </Badge>
                {m.reason && <span className="gz-panel__sub"> {m.reason}</span>}
              </td>
            </tr>
          ))}
        </tbody>
      </table>
    </div>
  );
}

function Links({ d }: { d: DebridSourceInfo }) {
  return (
    <>
      <Meter
        tone="mint"
        value={Math.round(d.percent)}
        label={t("job.source.debrid.progress")}
        valueLabel={formatPercent(d.percent / 100, 0)}
      />
      <div
        className="gz-scroll"
        tabIndex={0}
        role="region"
        aria-label={t("job.source.debrid.links")}
      >
        <table className="az-table gz-ft">
          <caption className="gz-panel__sub">
            {t("job.source.debrid.links")}
          </caption>
          {d.files.length === 0 ? (
            <tbody>
              <tr>
                <td>{t("job.source.debrid.noLinks")}</td>
              </tr>
            </tbody>
          ) : (
            <>
              <thead>
                <tr>
                  <th scope="col">{t("job.files.file")}</th>
                  <th scope="col" className="gz-ft__size">
                    {t("queue.queueTable.size")}
                  </th>
                  <th scope="col" />
                </tr>
              </thead>
              <tbody>
                {d.files.map((f, i) => (
                  <tr key={i}>
                    <td className="gz-ft__name">{f.name}</td>
                    <td className="gz-ft__size">{formatBytes(f.size)}</td>
                    <td>
                      {f.done && (
                        <Badge tone="good" icon="check">
                          {t("job.source.debrid.fetched")}
                        </Badge>
                      )}
                    </td>
                  </tr>
                ))}
              </tbody>
            </>
          )}
        </table>
      </div>
    </>
  );
}

/**
 * Where a web, remote or debrid job gets its files and how it is going: the
 * address and its mirrors, the remote source and path, or the debrid service
 * and the links it produced. Credentials never reach it: the server masks the
 * address and does not send tokens.
 */
export function JobSourceCard({
  kind,
  settings,
}: {
  kind: Protocol;
  settings: JobSettings | undefined;
}) {
  const web = kind === "http" ? settings?.http : undefined;
  const rem = kind === "remote" ? settings?.remote : undefined;
  const deb = kind === "debrid" ? settings?.debrid : undefined;
  if (!web && !rem && !deb) return null;
  const title = web
    ? t("job.source.web.title")
    : rem
      ? t("job.source.remote.title")
      : t("job.source.debrid.title");
  return (
    <section className="az-card gz-panel" aria-labelledby="job-source">
      <div className="gz-panel__head">
        <h2 id="job-source" className="gz-panel__title">
          {title}
        </h2>
      </div>
      <PropertyList
        items={web ? webRows(web) : rem ? remoteRows(rem) : debridRows(deb!)}
      />
      {web?.mirrors && web.mirrors.length > 0 && (
        <Mirrors mirrors={web.mirrors} />
      )}
      {deb && <Links d={deb} />}
    </section>
  );
}
