import type {
  EndpointTestResult,
  PipeliningTest,
  TestResult,
} from "../api/types.ts";
import { Alert, Spinner } from "../ds/index.ts";
import { t } from "../i18n/index.ts";

const failed = (): Record<string, string> => ({
  dns: t("servers.testAlert.dns"),
  tcp: t("servers.testAlert.tcp"),
  proxy: t("servers.testAlert.proxy"),
  tls: t("servers.testAlert.tls"),
  auth: t("servers.testAlert.auth"),
});

const DAY_MS = 86_400_000;

/** What a connection test came to: the outcome, TLS, certificate and retention. */
export function TestAlert({
  result,
  error,
  pending,
}: {
  result?: TestResult;
  error?: string;
  pending?: boolean;
}) {
  if (pending) {
    return (
      <p role="status" className="gz-testing">
        <Spinner size={14} /> {t("servers.testAlert.testing")}
      </p>
    );
  }
  if (error) {
    return (
      <Alert tone="bad" title={t("servers.testAlert.error")}>
        {error}
      </Alert>
    );
  }
  if (!result) return null;
  const eps = result.endpoints ?? [];
  if (eps.length > 1) return <EndpointResults endpoints={eps} />;
  if (!result.ok) {
    return (
      <Alert
        tone="bad"
        title={failed()[result.stage] ?? t("servers.testAlert.failed")}
      >
        {result.message}
        {certNote(result)}
      </Alert>
    );
  }
  const left = result.cert_expires
    ? (new Date(result.cert_expires).getTime() - Date.now()) / DAY_MS
    : null;
  return (
    <Alert
      tone={left !== null && left < 14 ? "warn" : "good"}
      title={
        result.latency_ms !== undefined
          ? t("servers.testAlert.connectedIn", { ms: result.latency_ms })
          : t("servers.testAlert.connected")
      }
    >
      {certNote(result)}
      {result.message}. {routeNote(result)}{" "}
      {result.pipelining && <PipeliningNote p={result.pipelining} />}
      {result.retention_days == null
        ? t("servers.testAlert.noRetention")
        : t("servers.testAlert.retention", { days: result.retention_days })}
    </Alert>
  );
}

/**
 * The result of testing a server with several addresses: latency, TLS and
 * sign-in of each, so one that fails is told apart from the ones that work.
 */
function EndpointResults({ endpoints }: { endpoints: EndpointTestResult[] }) {
  const bad = endpoints.filter((e) => !e.ok).length;
  return (
    <Alert
      tone={bad === 0 ? "good" : "bad"}
      title={
        bad === 0
          ? t("servers.testAlert.endpoints.allOk", { n: endpoints.length })
          : t("servers.testAlert.endpoints.failed", {
              bad,
              n: endpoints.length,
            })
      }
    >
      <ul className="gz-eptest" data-testid="endpoint-test">
        {endpoints.map((e, i) => (
          <li key={e.id ?? i} data-ok={e.ok ? "yes" : "no"}>
            <b>{e.label || `${e.host}:${e.port}`}</b>{" "}
            <span className="gz-mono">
              {e.host}:{e.port}
            </span>
            {": "}
            {e.ok
              ? t("servers.testAlert.endpoints.row.ok", {
                  ms: e.latency_ms ?? 0,
                  tls: e.tls_version || t("servers.testAlert.endpoints.noTls"),
                  message: e.message,
                })
              : `${failed()[e.stage] ?? t("servers.testAlert.failed")}. ${e.message}`}
            {e.ok && e.pipelining && (
              <>
                {" "}
                <PipeliningNote p={e.pipelining} />
              </>
            )}
          </li>
        ))}
      </ul>
    </Alert>
  );
}

/** What the pipelining check found, with the evidence on hover. */
function PipeliningNote({ p }: { p: PipeliningTest }) {
  return (
    <span data-testid="pipelining-result" title={p.detail}>
      {p.supported
        ? t("servers.testAlert.pipelining.ok", { depth: p.depth_used })
        : t("servers.testAlert.pipelining.no", { depth: p.depth_used })}
    </span>
  );
}

/** Which address family and proxy the connection used. */
export function routeNote(r: TestResult): string {
  const parts: string[] = [];
  if (r.address_family)
    parts.push(
      t("servers.testAlert.used", {
        family: r.address_family,
        address: r.address ? ` (${r.address})` : "",
        asSet: r.ip_version && r.ip_version !== "auto" ? "yes" : "no",
      }),
    );
  else if (r.ip_version && r.ip_version !== "auto")
    parts.push(
      t("servers.testAlert.familySet", {
        family: r.ip_version === "ipv4" ? "IPv4" : "IPv6",
      }),
    );
  parts.push(
    r.proxy
      ? t("servers.testAlert.proxyUsed", { proxy: r.proxy })
      : t("servers.testAlert.noProxy"),
  );
  return `${parts.join(". ")}.`;
}

function certNote(r: TestResult): string {
  if (!r.tls_version) return "";
  const parts = [r.tls_version];
  if (r.cert_expires) {
    const d = new Date(r.cert_expires);
    const when = d.toISOString().slice(0, 10);
    parts.push(
      d.getTime() < Date.now()
        ? t("servers.testAlert.certExpired", { date: when })
        : t("servers.testAlert.certValid", { date: when }),
    );
  }
  return `${parts.join(", ")}. `;
}
