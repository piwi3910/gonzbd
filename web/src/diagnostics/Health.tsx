import { useState } from "react";
import { Badge, Button, Checkbox, Icon, Input, Select } from "../ds/index.ts";
import { formatBytes, formatSpeed, useSpeedMode } from "../format.ts";
import type {
  DiskFigure,
  HealthCheck,
  HealthReport,
  Severity,
  SpeedTestKind,
  SpeedTestResult,
} from "./health.ts";
import { useHealth, useSpeedTests, useTestableServers } from "./health.ts";
import { ago } from "./model.ts";
import { hrefFor } from "../router.ts";

const TONE: Record<Severity, string> = {
  info: "info",
  warning: "warn",
  error: "bad",
};
const SEVERITY_LABEL: Record<Severity, string> = {
  info: "Note",
  warning: "Warning",
  error: "Error",
};
const SEVERITY_ICON: Record<Severity, string> = {
  info: "info",
  warning: "triangle-alert",
  error: "circle-alert",
};

/** What each check looked at, for the line under the findings. */
const CHECK_NAME: Record<string, string> = {
  servers: "servers",
  servers_tls: "server encryption",
  servers_setup: "server settings",
  folders_writable: "folders can be written",
  folders_distinct: "folders do not overlap",
  disk_speed: "disk write rate",
  folders_filesystem: "one filesystem for publishing",
  hardlinks_filesystem: "hard links",
  connections_for_line: "connections for the line",
  clock: "clock",
  destinations_tls: "backup certificate checks",
};

function Finding({ c }: { c: HealthCheck }) {
  return (
    <li className="gz-hl__item" data-severity={c.severity}>
      <Badge tone={TONE[c.severity]} icon={SEVERITY_ICON[c.severity]}>
        {SEVERITY_LABEL[c.severity]}
      </Badge>
      <div className="gz-hl__body">
        <strong className="gz-hl__title">{c.title}</strong>
        <p className="gz-hl__detail">{c.detail}</p>
      </div>
      {c.fix && (
        <a className="az-btn az-btn--secondary az-btn--sm" href={c.fix.href}>
          {c.fix.label}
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
            System health
          </h2>
          <p className="gz-dg-sub">
            Settings that conflict, expose data or hold the downloads back
          </p>
        </div>
        <div className="gz-dg-actions">
          {report &&
            (attention > 0 ? (
              <Badge tone={report.worst === "error" ? "bad" : "warn"}>
                {attention} to look at
              </Badge>
            ) : (
              <Badge tone="good" icon="circle-check">
                No problems
              </Badge>
            ))}
          {report?.checked_at && (
            <Badge tone="outline" icon="clock">
              Disk and clock checked {ago(report.checked_at)}
            </Badge>
          )}
          <Button
            variant="secondary"
            size="sm"
            icon="refresh-cw"
            disabled={refreshing}
            onClick={onRefresh}
          >
            {refreshing ? "Checking…" : "Check again"}
          </Button>
        </div>
      </div>
      {error && (
        <p role="alert" className="gz-dg-bad">
          {error}
        </p>
      )}
      {!report && !error && <p className="gz-dg-note">Checking…</p>}
      {report && report.checks.length > 0 && (
        <ul className="gz-hl" aria-label="Findings">
          {report.checks.map((c, i) => (
            <Finding key={`${c.id}-${i}`} c={c} />
          ))}
        </ul>
      )}
      {report && report.checks.length === 0 && (
        <p className="gz-dg-note">
          Nothing to fix. Looked at{" "}
          {report.passed.map((p) => CHECK_NAME[p] ?? p).join(", ")}.
        </p>
      )}
      {report && report.checks.length > 0 && report.passed.length > 0 && (
        <p className="gz-dg-note">
          Fine: {report.passed.map((p) => CHECK_NAME[p] ?? p).join(", ")}.
        </p>
      )}
      {report?.pending && (
        <p className="gz-dg-note">
          The disk and clock checks have not run yet. They finish within a few
          seconds of starting.
        </p>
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

const sec = (n: number) => `${n.toFixed(1)} s`;

function Outcome({ r }: { r: SpeedTestResult | null | undefined }) {
  useSpeedMode();
  if (!r) return null;
  const head = (
    <p className="gz-dg-note">
      {r.state === "cancelled"
        ? "Cancelled"
        : r.state === "skipped"
          ? "Skipped"
          : r.state === "failed"
            ? "Failed"
            : "Done"}{" "}
      {r.finished_at ? ago(r.finished_at) : ""}
      {r.paused_downloads ? ", downloads were paused" : ""}
    </p>
  );
  return (
    <div className="gz-st__out" data-state={r.state}>
      {r.error && (
        <p role="alert" className="gz-dg-bad">
          {r.error}
        </p>
      )}
      {r.note && <p className="gz-dg-note">{r.note}</p>}
      {r.server && r.server.articles > 0 && (
        <>
          <Kv label="Download" value={formatSpeed(r.server.bytes_per_sec)} />
          <Kv
            label={`Per connection (${r.server.connections})`}
            value={formatSpeed(r.server.per_connection_bytes_per_sec)}
          />
          <Kv
            label="Articles"
            value={`${r.server.articles} in ${sec(r.server.seconds)}, ${formatBytes(r.server.bytes)}${r.server.missing ? `, ${r.server.missing} missing` : ""}`}
          />
        </>
      )}
      {r.server && (
        <Kv label="Connect and sign in" value={`${r.server.connect_ms} ms`} />
      )}
      {r.disks?.map((d: DiskFigure) =>
        d.error ? (
          <Kv
            key={d.role}
            label={`Write, ${d.role} folder`}
            value={`cannot write: ${d.error}`}
          />
        ) : (
          <Kv
            key={d.role}
            label={`Write, ${d.role} folder`}
            value={`${formatSpeed(d.bytes_per_sec)}, sync ${d.sync_ms.toFixed(0)} ms`}
          />
        ),
      )}
      {r.network && r.network.bytes > 0 && (
        <>
          <Kv label="Download" value={formatSpeed(r.network.bytes_per_sec)} />
          <Kv
            label="First byte"
            value={`${r.network.first_byte_ms} ms${r.network.proxy ? `, through ${r.network.proxy}` : ""}`}
          />
          <Kv
            label="Transferred"
            value={`${formatBytes(r.network.bytes)} in ${sec(r.network.seconds)}${r.network.capped ? " (stopped at the limit)" : ""}`}
          />
        </>
      )}
      {head}
    </div>
  );
}

const RUNNING_TEXT: Record<SpeedTestKind, string> = {
  server: "Downloading articles from the server",
  disk: "Writing to the folders",
  network: "Downloading the test file",
};

/** The speed tests card: a server, the disks and the network, one at a time, on request. */
export function SpeedTests() {
  useSpeedMode();
  const t = useSpeedTests();
  const servers = useTestableServers();
  const [pause, setPause] = useState(false);
  const [pick, setPick] = useState("");
  const [url, setUrl] = useState<string | null>(null);
  if (!t.available) return null;
  const data = t.data;
  const busy = t.running || t.starting;
  const serverId = pick || servers[0]?.id || "";
  const shownUrl = url ?? data?.settings.network_url ?? "";
  const current = data?.current ?? null;
  const lastServer = data?.servers.find(
    (s) => s.server?.server_id === serverId,
  );
  const run = (kind: SpeedTestKind) =>
    void t.start({
      kind,
      pause_downloads: pause,
      server_id: kind === "server" ? serverId : undefined,
    });
  return (
    <section className="az-card gz-dg-panel" aria-labelledby="dg-speed">
      <div className="gz-dg-head">
        <div>
          <h2 id="dg-speed" className="gz-dg-title">
            Speed tests
          </h2>
          <p className="gz-dg-sub">
            Measure a server, the disks and the network on request. One test
            runs at a time, each is limited in time and bytes, and each can be
            cancelled.
          </p>
        </div>
        <div className="gz-dg-actions">
          {current ? (
            <Badge tone="info" icon="loader">
              Running
            </Badge>
          ) : (
            <Badge tone="outline" icon="clock">
              Idle
            </Badge>
          )}
          {current && (
            <Button
              variant="secondary"
              size="sm"
              icon="x"
              onClick={() => void t.cancel()}
            >
              Cancel the test
            </Button>
          )}
        </div>
      </div>
      <Checkbox
        label="Pause downloads during the test"
        hint="Downloads resume when it ends. Left off, nothing is paused and the figures include what running downloads use."
        checked={pause}
        disabled={busy}
        onChange={(e) => setPause(e.target.checked)}
      />
      <div role="status" aria-live="polite">
        {current && (
          <p className="gz-dg-note">
            {RUNNING_TEXT[current.kind]}
            {current.paused_downloads ? " (downloads paused)" : ""}…
          </p>
        )}
      </div>
      {t.error && (
        <p role="alert" className="gz-dg-bad">
          {t.error}
        </p>
      )}

      <div className="gz-st">
        <div className="gz-st__block">
          <h3 className="gz-st__title">
            <Icon name="server" size={14} /> News server
          </h3>
          <p className="gz-dg-note">
            Connects like the connection test, then downloads up to 40 articles
            of a recent job over up to 4 connections, for at most 10 seconds.
          </p>
          <Select
            label="Server"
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
            Test server
          </Button>
          <Outcome r={lastServer} />
        </div>

        <div className="gz-st__block">
          <h3 className="gz-st__title">
            <Icon name="hard-drive" size={14} /> Disks
          </h3>
          <p className="gz-dg-note">
            Writes and syncs up to 32 MB to a temporary file in the incomplete
            and in the complete folder, then deletes it.
          </p>
          <Button
            variant="secondary"
            size="sm"
            icon="gauge"
            disabled={busy}
            onClick={() => run("disk")}
          >
            Test disks
          </Button>
          <Outcome r={data?.disk} />
        </div>

        <div className="gz-st__block">
          <h3 className="gz-st__title">
            <Icon name="wifi" size={14} /> Network
          </h3>
          <p className="gz-dg-note">
            Downloads a public test file through the outbound proxy, at most 64
            MB. Leave the address empty to skip this test.
          </p>
          <Input
            label="Test file address"
            value={shownUrl}
            disabled={busy}
            placeholder={data?.settings.default_network_url}
            hint={
              shownUrl === ""
                ? "No address is set: the network test is skipped."
                : undefined
            }
            onChange={(e) => setUrl(e.target.value)}
            trailing={
              url !== null && url !== data?.settings.network_url ? (
                <Button
                  variant="secondary"
                  size="sm"
                  onClick={() =>
                    void t.saveUrl(url.trim()).then((ok) => ok && setUrl(null))
                  }
                >
                  Save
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
            Test network
          </Button>
          <Outcome r={data?.network} />
        </div>
      </div>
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
      title="Open the system health checks on Diagnostics"
    >
      <Badge tone={data.worst === "error" ? "bad" : "warn"} icon="stethoscope">
        {n} health {n === 1 ? "problem" : "problems"}
      </Badge>
    </a>
  );
}
