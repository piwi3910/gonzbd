import type { TestResult } from "../api/types.ts";
import { Alert, Spinner } from "../ds/index.ts";

const FAILED: Record<string, string> = {
  dns: "Server not found",
  tcp: "Could not connect",
  proxy: "Proxy failed",
  tls: "Secure connection failed",
  auth: "Authentication failed",
};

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
        <Spinner size={14} /> Testing the connection…
      </p>
    );
  }
  if (error) {
    return (
      <Alert tone="bad" title="The test could not run">
        {error}
      </Alert>
    );
  }
  if (!result) return null;
  if (!result.ok) {
    return (
      <Alert tone="bad" title={FAILED[result.stage] ?? "The test failed"}>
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
          ? `Connected in ${result.latency_ms} ms`
          : "Connected"
      }
    >
      {certNote(result)}
      {result.message}. {routeNote(result)}{" "}
      {result.retention_days == null
        ? "The server does not report its retention."
        : `Retention: ${result.retention_days} days.`}
    </Alert>
  );
}

/** Which address family and proxy the connection used. */
export function routeNote(r: TestResult): string {
  const parts: string[] = [];
  if (r.address_family)
    parts.push(
      `Used ${r.address_family}${r.address ? ` (${r.address})` : ""}${
        r.ip_version && r.ip_version !== "auto" ? ", as set" : ""
      }`,
    );
  else if (r.ip_version && r.ip_version !== "auto")
    parts.push(
      `Address family set to ${r.ip_version === "ipv4" ? "IPv4" : "IPv6"}`,
    );
  parts.push(r.proxy ? `Through the SOCKS5 proxy ${r.proxy}` : "No proxy");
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
        ? `certificate expired on ${when}`
        : `certificate valid until ${when}`,
    );
  }
  return `${parts.join(", ")}. `;
}
