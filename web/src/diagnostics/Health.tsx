import { useState } from "react";
import { Badge, Button, Checkbox, Icon, Input, Select } from "../ds/index.ts";
import {
  formatBytes,
  formatFixed,
  formatList,
  formatSpeed,
  useSpeedMode,
} from "../format.ts";
import { t } from "../i18n/index.ts";
import type {
  DiskFigure,
  HealthCheck,
  HealthReport,
  Severity,
  SpeedTestKind,
  SpeedTestResult,
} from "./health.ts";
import {
  useHealth,
  useSpeedTests,
  useTestableRemoteSources,
  useTestableServers,
} from "./health.ts";
import { SpeedTestRow } from "./SpeedTestRow.tsx";
import { checkName, findingText, fixLabel } from "./healthText.ts";
import { ago } from "./model.ts";
import { hrefFor } from "../router.ts";

const TONE: Record<Severity, string> = {
  info: "info",
  warning: "warn",
  error: "bad",
};
// i18n: diagnostics.health.severity.*
const severityLabel = (s: Severity): string =>
  t(`diagnostics.health.severity.${s}`);
const SEVERITY_ICON: Record<Severity, string> = {
  info: "info",
  warning: "triangle-alert",
  error: "circle-alert",
};

function Finding({ c }: { c: HealthCheck }) {
  const { title, detail } = findingText(c);
  return (
    <li className="gz-hl__item" data-severity={c.severity}>
      <Badge tone={TONE[c.severity]} icon={SEVERITY_ICON[c.severity]}>
        {severityLabel(c.severity)}
      </Badge>
      <div className="gz-hl__body">
        <strong className="gz-hl__title">{title}</strong>
        <p className="gz-hl__detail">{detail}</p>
      </div>
      {c.fix && (
        <a className="az-btn az-btn--secondary az-btn--sm" href={c.fix.href}>
          {fixLabel(c.fix)}
        </a>
      )}
    </li>
  );
}

/** The system health card: what is wrong or at risk in the settings, each with the setting that fixes it. */
export function HealthCard({
  report,
  error,
  refreshing,
  available,
  onRefresh,
}: {
  report: HealthReport | null;
  error: string;
  refreshing: boolean;
  available: boolean;
  onRefresh: () => void;
}) {
  if (!available) return null;
  const attention = report?.attention ?? 0;
  return (
    <section className="az-card gz-dg-panel" aria-labelledby="dg-health">
      <div className="gz-dg-head">
        <div>
          <h2 id="dg-health" className="gz-dg-title">
            {t("diagnostics.health.title")}
          </h2>
          <p className="gz-dg-sub">{t("diagnostics.health.sub")}</p>
        </div>
        <div className="gz-dg-actions">
          {report &&
            (attention > 0 ? (
              <Badge tone={report.worst === "error" ? "bad" : "warn"}>
                {t("diagnostics.health.attention", { count: attention })}
              </Badge>
            ) : (
              <Badge tone="good" icon="circle-check">
                {t("diagnostics.health.ok")}
              </Badge>
            ))}
          {report?.checked_at && (
            <Badge tone="outline" icon="clock">
              {t("diagnostics.health.checked", { ago: ago(report.checked_at) })}
            </Badge>
          )}
          <Button
            variant="secondary"
            size="sm"
            icon="refresh-cw"
            disabled={refreshing}
            onClick={onRefresh}
          >
            {refreshing
              ? t("diagnostics.health.checking")
              : t("diagnostics.health.recheck")}
          </Button>
        </div>
      </div>
      {error && (
        <p role="alert" className="gz-dg-bad">
          {error}
        </p>
      )}
      {!report && !error && (
        <p className="gz-dg-note">{t("diagnostics.health.checking")}</p>
      )}
      {report && report.checks.length > 0 && (
        <ul
          className="gz-hl"
          aria-label={t("diagnostics.health.findings.aria")}
        >
          {report.checks.map((c, i) => (
            <Finding key={`${c.id}-${i}`} c={c} />
          ))}
        </ul>
      )}
      {report && report.checks.length === 0 && (
        <p className="gz-dg-note">
          {t("diagnostics.health.nothing", {
            checks: formatList(report.passed.map(checkName)),
          })}
        </p>
      )}
      {report && report.checks.length > 0 && report.passed.length > 0 && (
        <p className="gz-dg-note">
          {t("diagnostics.health.fine", {
            checks: formatList(report.passed.map(checkName)),
          })}
        </p>
      )}
      {report?.pending && (
        <p className="gz-dg-note">{t("diagnostics.health.pending")}</p>
      )}
    </section>
  );
}

function Kv({ label, value }: { label: string; value: string }) {
  return (
    <div className="gz-kv">
      <span>{label}</span>
      <span className="gz-mono">{value}</span>
    </div>
  );
}

const sec = (n: number) =>
  t("diagnostics.speed.seconds", { seconds: formatFixed(n, 1) });

const folderLabel = (role: DiskFigure["role"]): string =>
  role === "incomplete"
    ? t("diagnostics.health.folder.incomplete")
    : t("diagnostics.health.folder.complete");

const stateText = (s: SpeedTestResult["state"]): string => {
  switch (s) {
    case "cancelled":
      return t("diagnostics.speed.state.cancelled");
    case "skipped":
      return t("diagnostics.speed.state.skipped");
    case "failed":
      return t("diagnostics.speed.state.failed");
    default:
      return t("diagnostics.speed.state.done");
  }
};

function Outcome({ r }: { r: SpeedTestResult | null | undefined }) {
  useSpeedMode();
  if (!r) return null;
  const when = r.finished_at
    ? t("diagnostics.speed.state.ago", {
        state: stateText(r.state),
        ago: ago(r.finished_at),
      })
    : stateText(r.state);
  const head = (
    <p className="gz-dg-note">
      {r.paused_downloads
        ? t("diagnostics.speed.state.paused", { state: when })
        : when}
    </p>
  );
  return (
    <div className="gz-st__out" data-state={r.state}>
      {r.error && (
        <p role="alert" className="gz-dg-bad">
          {r.error}
        </p>
      )}
      {r.note && (
        <p className="gz-dg-note">
          {r.state === "skipped" && r.kind === "network"
            ? t("diagnostics.speed.network.skipped")
            : r.note}
        </p>
      )}
      {r.server && r.server.articles > 0 && (
        <>
          <Kv
            label={t("diagnostics.speed.kv.download")}
            value={formatSpeed(r.server.bytes_per_sec)}
          />
          <Kv
            label={t("diagnostics.speed.kv.perConnection", {
              count: r.server.connections,
            })}
            value={formatSpeed(r.server.per_connection_bytes_per_sec)}
          />
          <Kv
            label={t("diagnostics.speed.kv.articles")}
            value={
              r.server.missing
                ? t("diagnostics.speed.kv.articlesMissing", {
                    articles: r.server.articles,
                    seconds: sec(r.server.seconds),
                    size: formatBytes(r.server.bytes),
                    missing: r.server.missing,
                  })
                : t("diagnostics.speed.kv.articlesValue", {
                    articles: r.server.articles,
                    seconds: sec(r.server.seconds),
                    size: formatBytes(r.server.bytes),
                  })
            }
          />
        </>
      )}
      {r.server && (
        <Kv
          label={t("diagnostics.speed.kv.connect")}
          value={t("diagnostics.speed.kv.firstByteValue", {
            ms: r.server.connect_ms,
          })}
        />
      )}
      {r.disks?.map((d: DiskFigure) =>
        d.error ? (
          <Kv
            key={d.role}
            label={t("diagnostics.speed.kv.write", {
              folder: folderLabel(d.role),
            })}
            value={t("diagnostics.speed.kv.writeError", { error: d.error })}
          />
        ) : (
          <Kv
            key={d.role}
            label={t("diagnostics.speed.kv.write", {
              folder: folderLabel(d.role),
            })}
            value={t("diagnostics.speed.kv.writeValue", {
              rate: formatSpeed(d.bytes_per_sec),
              ms: formatFixed(d.sync_ms, 0),
            })}
          />
        ),
      )}
      {r.network && r.network.bytes > 0 && (
        <>
          <Kv
            label={t("diagnostics.speed.kv.download")}
            value={formatSpeed(r.network.bytes_per_sec)}
          />
          <Kv
            label={t("diagnostics.speed.kv.firstByte")}
            value={
              r.network.proxy
                ? t("diagnostics.speed.kv.firstByteProxy", {
                    ms: r.network.first_byte_ms,
                    proxy: r.network.proxy,
                  })
                : t("diagnostics.speed.kv.firstByteValue", {
                    ms: r.network.first_byte_ms,
                  })
            }
          />
          <Kv
            label={t("diagnostics.speed.kv.transferred")}
            value={t(
              r.network.capped
                ? "diagnostics.speed.kv.transferredCapped"
                : "diagnostics.speed.kv.transferredValue",
              {
                size: formatBytes(r.network.bytes),
                seconds: sec(r.network.seconds),
              },
            )}
          />
        </>
      )}
      {head}
    </div>
  );
}

const runningText = (kind: SpeedTestKind, paused: boolean): string => {
  switch (kind) {
    case "server":
      return t(
        paused
          ? "diagnostics.speed.running.serverPaused"
          : "diagnostics.speed.running.server",
      );
    case "disk":
      return t(
        paused
          ? "diagnostics.speed.running.diskPaused"
          : "diagnostics.speed.running.disk",
      );
    case "network":
      return t(
        paused
          ? "diagnostics.speed.running.networkPaused"
          : "diagnostics.speed.running.network",
      );
    case "http":
      return t(
        paused
          ? "diagnostics.speed.running.httpPaused"
          : "diagnostics.speed.running.http",
      );
    case "remote":
      return t(
        paused
          ? "diagnostics.speed.running.remotePaused"
          : "diagnostics.speed.running.remote",
      );
  }
};

/** The speed tests card: a server, the disks and the network, one at a time, on request. */
export function SpeedTests() {
  useSpeedMode();
  const tests = useSpeedTests();
  const servers = useTestableServers();
  const remotes = useTestableRemoteSources();
  const [pause, setPause] = useState(false);
  const [pick, setPick] = useState("");
  const [remotePick, setRemotePick] = useState("");
  const [webUrl, setWebUrl] = useState("");
  const [url, setUrl] = useState<string | null>(null);
  if (!tests.available) return null;
  const data = tests.data;
  const busy = tests.running || tests.starting;
  const serverId = pick || servers[0]?.id || "";
  const shownUrl = url ?? data?.settings.network_url ?? "";
  const current = data?.current ?? null;
  const lastServer = data?.servers.find(
    (s) => s.server?.server_id === serverId,
  );
  const remoteId = remotePick || remotes[0]?.id || "";
  const lastRemote = data?.remotes.find((r) => r.target === remoteId);
  const run = (kind: SpeedTestKind) =>
    void tests.start({
      kind,
      pause_downloads: pause,
      server_id: kind === "server" ? serverId : undefined,
    });
  const runProtocol = (protocol: "http" | "remote", target: string) =>
    void tests.start({ protocol, target, pause_downloads: pause });
  return (
    <section className="az-card gz-dg-panel" aria-labelledby="dg-speed">
      <div className="gz-dg-head">
        <div>
          <h2 id="dg-speed" className="gz-dg-title">
            {t("diagnostics.speed.title")}
          </h2>
          <p className="gz-dg-sub">{t("diagnostics.speed.sub")}</p>
        </div>
        <div className="gz-dg-actions">
          {current ? (
            <Badge tone="info" icon="loader">
              {t("diagnostics.speed.running")}
            </Badge>
          ) : (
            <Badge tone="outline" icon="clock">
              {t("diagnostics.speed.idle")}
            </Badge>
          )}
          {current && (
            <Button
              variant="secondary"
              size="sm"
              icon="x"
              onClick={() => void tests.cancel()}
            >
              {t("diagnostics.speed.cancel")}
            </Button>
          )}
        </div>
      </div>
      <Checkbox
        label={t("diagnostics.speed.pause")}
        hint={t("diagnostics.speed.pause.hint")}
        checked={pause}
        disabled={busy}
        onChange={(e) => setPause(e.target.checked)}
      />
      <div role="status" aria-live="polite">
        {current && (
          <p className="gz-dg-note">
            {runningText(current.kind, current.paused_downloads)}
          </p>
        )}
      </div>
      {tests.error && (
        <p role="alert" className="gz-dg-bad">
          {tests.error}
        </p>
      )}

      <div className="gz-st">
        <div className="gz-st__block">
          <h3 className="gz-st__title">
            <Icon name="server" size={14} />{" "}
            {t("diagnostics.speed.server.title")}
          </h3>
          <p className="gz-dg-note">{t("diagnostics.speed.server.note")}</p>
          <Select
            label={t("diagnostics.speed.server.pick")}
            options={servers.map((s) => ({ value: s.id, label: s.name }))}
            value={serverId}
            disabled={busy || servers.length === 0}
            onChange={(e) => setPick(e.target.value)}
          />
          <Button
            variant="secondary"
            size="sm"
            icon="gauge"
            disabled={busy || !serverId}
            onClick={() => run("server")}
          >
            {t("diagnostics.speed.server.test")}
          </Button>
          <Outcome r={lastServer} />
        </div>

        <div className="gz-st__block">
          <h3 className="gz-st__title">
            <Icon name="hard-drive" size={14} />{" "}
            {t("diagnostics.speed.disk.title")}
          </h3>
          <p className="gz-dg-note">{t("diagnostics.speed.disk.note")}</p>
          <Button
            variant="secondary"
            size="sm"
            icon="gauge"
            disabled={busy}
            onClick={() => run("disk")}
          >
            {t("diagnostics.speed.disk.test")}
          </Button>
          <Outcome r={data?.disk} />
        </div>

        <div className="gz-st__block">
          <h3 className="gz-st__title">
            <Icon name="wifi" size={14} />{" "}
            {t("diagnostics.speed.network.title")}
          </h3>
          <p className="gz-dg-note">{t("diagnostics.speed.network.note")}</p>
          <Input
            label={t("diagnostics.speed.network.url")}
            value={shownUrl}
            disabled={busy}
            placeholder={data?.settings.default_network_url}
            hint={
              shownUrl === ""
                ? t("diagnostics.speed.network.url.none")
                : undefined
            }
            onChange={(e) => setUrl(e.target.value)}
            trailing={
              url !== null && url !== data?.settings.network_url ? (
                <Button
                  variant="secondary"
                  size="sm"
                  onClick={() =>
                    void tests
                      .saveUrl(url.trim())
                      .then((ok) => ok && setUrl(null))
                  }
                >
                  {t("common.save")}
                </Button>
              ) : undefined
            }
          />
          <Button
            variant="secondary"
            size="sm"
            icon="gauge"
            disabled={busy}
            onClick={() => run("network")}
          >
            {t("diagnostics.speed.network.test")}
          </Button>
          <Outcome r={data?.network} />
        </div>

        <div className="gz-st__block">
          <h3 className="gz-st__title">
            <Icon name="globe" size={14} /> {t("diagnostics.speed.http.title")}
          </h3>
          <p className="gz-dg-note">{t("diagnostics.speed.http.note")}</p>
          <Input
            label={t("diagnostics.speed.http.url")}
            value={webUrl}
            disabled={busy}
            placeholder="https://"
            onChange={(e) => setWebUrl(e.target.value)}
          />
          <Button
            variant="secondary"
            size="sm"
            icon="gauge"
            disabled={busy || webUrl.trim() === ""}
            onClick={() => runProtocol("http", webUrl.trim())}
          >
            {t("diagnostics.speed.http.test")}
          </Button>
          <SpeedTestRow result={data?.http} />
        </div>

        <div className="gz-st__block">
          <h3 className="gz-st__title">
            <Icon name="folder-open" size={14} />{" "}
            {t("diagnostics.speed.remote.title")}
          </h3>
          <p className="gz-dg-note">{t("diagnostics.speed.remote.note")}</p>
          {remotes.length === 0 ? (
            <p className="gz-dg-note">{t("diagnostics.speed.remote.none")}</p>
          ) : (
            <Select
              label={t("diagnostics.speed.remote.pick")}
              options={remotes.map((s) => ({ value: s.id, label: s.name }))}
              value={remoteId}
              disabled={busy}
              onChange={(e) => setRemotePick(e.target.value)}
            />
          )}
          <Button
            variant="secondary"
            size="sm"
            icon="gauge"
            disabled={busy || !remoteId}
            onClick={() => runProtocol("remote", remoteId)}
          >
            {t("diagnostics.speed.remote.test")}
          </Button>
          <SpeedTestRow result={lastRemote} />
        </div>
      </div>
      <p className="gz-dg-note">{t("diagnostics.speed.unsupported")}</p>
    </section>
  );
}

/** The dashboard badge: shown only while a check is at warning or error, and leads to the findings. */
export function HealthBadge() {
  const { data } = useHealth();
  if (!data || data.attention === 0) return null;
  const n = data.attention;
  return (
    <a
      className="gz-hbadge"
      href={hrefFor("diagnostics")}
      title={t("diagnostics.health.badge.title")}
    >
      <Badge tone={data.worst === "error" ? "bad" : "warn"} icon="stethoscope">
        {t("diagnostics.health.badge", { count: n })}
      </Badge>
    </a>
  );
}
