import { useCallback, useEffect, useRef, useState } from "react";
import { api, ApiError } from "../api/client.ts";
import { useLive } from "../events/useEventStream.ts";
import { t } from "../i18n/index.ts";
import { speedErrorText } from "./speedText.ts";

// Shapes of GET /api/v1/health and /api/v1/speedtests (internal/syshealth).

export type Severity = "info" | "warning" | "error";

export interface HealthCheck {
  id: string;
  title: string;
  severity: Severity;
  detail: string;
  /** The kind of finding and the facts behind it; the interface writes the sentence from them. Absent from an older server. */
  code?: string;
  params?: Record<string, unknown>;
  fix?: { label: string; href: string };
}

export interface HealthReport {
  checks: HealthCheck[];
  passed: string[];
  worst: "ok" | Severity;
  /** Findings of severity warning or error: what the dashboard badge shows. */
  attention: number;
  checked_at?: string;
  pending: boolean;
}

export interface ServerFigure {
  server_id: string;
  server_name: string;
  connect_ms: number;
  connections: number;
  articles: number;
  missing: number;
  errors: number;
  bytes: number;
  seconds: number;
  bytes_per_sec: number;
  per_connection_bytes_per_sec: number;
  article_source?: string;
  last_error?: string;
}

export interface DiskFigure {
  role: "incomplete" | "complete";
  path: string;
  bytes: number;
  seconds: number;
  bytes_per_sec: number;
  sync_ms: number;
  error?: string;
}

export interface NetworkFigure {
  url: string;
  proxy?: string;
  bytes: number;
  first_byte_ms: number;
  seconds: number;
  bytes_per_sec: number;
  capped: boolean;
}

export type SpeedTestKind = "server" | "disk" | "network" | "http" | "remote";

/** What a test of one protocol measured: a web address or a remote source. */
export interface ProbeFigure {
  target: string;
  proxy?: string;
  bytes: number;
  first_byte_ms: number;
  seconds: number;
  bytes_per_sec: number;
  capped: boolean;
}

export interface SpeedTestResult {
  id: string;
  kind: SpeedTestKind;
  protocol?: "usenet" | "http" | "remote";
  /** The id of the server or remote source tested; never an address. */
  target?: string;
  /** Bytes, seconds and bytes per second the run measured, whatever its kind. */
  bytes: number;
  seconds: number;
  bytes_per_sec: number;
  state: "running" | "done" | "failed" | "cancelled" | "skipped";
  started_at: string;
  finished_at?: string;
  paused_downloads: boolean;
  error?: string;
  error_code?: string;
  error_params?: Record<string, unknown>;
  note?: string;
  note_code?: string;
  note_params?: Record<string, unknown>;
  probe?: ProbeFigure;
  server?: ServerFigure;
  disks?: DiskFigure[];
  network?: NetworkFigure;
}

export interface SpeedTests {
  current: SpeedTestResult | null;
  servers: SpeedTestResult[];
  disk: SpeedTestResult | null;
  network: SpeedTestResult | null;
  /** The last http test and the last test of each remote source. */
  http: SpeedTestResult | null;
  remotes: SpeedTestResult[];
  settings: { network_url: string; default_network_url: string };
}

const message = (e: unknown) => {
  if (e instanceof ApiError && e.code) {
    const words = speedErrorText(e.code, e.params);
    if (words) return words;
  }
  return e instanceof Error ? e.message : t("common.somethingWentWrong");
};

const HEALTH_POLL_MS = 60000;

/**
 * The system health report, refreshed every minute and when the event stream
 * reconnects. `data` stays null while it loads or when the route is absent.
 */
export function useHealth() {
  const live = useLive();
  const [data, setData] = useState<HealthReport | null>(null);
  const [error, setError] = useState("");
  const [refreshing, setRefreshing] = useState(false);
  const [available, setAvailable] = useState(true);
  useEffect(() => {
    let alive = true;
    const load = () =>
      api<HealthReport>("/api/v1/health").then(
        (d) => {
          if (!alive) return;
          setData(d);
          setError("");
        },
        (e: unknown) => {
          if (!alive) return;
          // A build without the checks answers 501 or 404: nothing to show.
          if (e instanceof ApiError && [404, 501].includes(e.status))
            setAvailable(false);
          else setError(message(e));
        },
      );
    void load();
    const timer = setInterval(() => void load(), HEALTH_POLL_MS);
    return () => {
      alive = false;
      clearInterval(timer);
    };
  }, [live.refetchTick]);
  const refresh = useCallback(async () => {
    setRefreshing(true);
    try {
      setData(
        await api<HealthReport>("/api/v1/health/refresh", { method: "POST" }),
      );
      setError("");
    } catch (e) {
      setError(message(e));
    } finally {
      setRefreshing(false);
    }
  }, []);
  return { data, error, refreshing, refresh, available };
}

export const SPEED_POLL_MS = 1500;

export interface TestRequest {
  kind?: SpeedTestKind;
  /** A test of one protocol: the target is a server id, an address or a remote source id. */
  protocol?: "usenet" | "http" | "remote";
  target?: string;
  server_id?: string;
  pause_downloads: boolean;
}

/** The speed tests: what ran last, what runs now, and starting, cancelling and the test file address. */
export function useSpeedTests() {
  const [data, setData] = useState<SpeedTests | null>(null);
  const [available, setAvailable] = useState(true);
  const [error, setError] = useState("");
  const [starting, setStarting] = useState(false);
  const stopped = useRef(false);

  const load = useCallback(async () => {
    try {
      const d = await api<SpeedTests>("/api/v1/speedtests");
      if (stopped.current) return;
      setData(d);
      setError("");
    } catch (e) {
      if (stopped.current) return;
      if (e instanceof ApiError && [404, 501].includes(e.status))
        setAvailable(false);
      else setError(message(e));
    }
  }, []);

  useEffect(() => {
    stopped.current = false;
    // The state is set after the request resolves, not synchronously.
    // oxlint-disable-next-line react/set-state-in-effect
    void load();
    return () => {
      stopped.current = true;
    };
  }, [load]);

  const running = !!data?.current;
  useEffect(() => {
    if (!running) return;
    const timer = setInterval(() => void load(), SPEED_POLL_MS);
    return () => clearInterval(timer);
  }, [running, load]);

  const start = useCallback(
    async (req: TestRequest) => {
      setStarting(true);
      setError("");
      try {
        await api("/api/v1/speedtests", { method: "POST", body: req });
        await load();
      } catch (e) {
        setError(message(e));
        await load();
      } finally {
        setStarting(false);
      }
    },
    [load],
  );

  const cancel = useCallback(async () => {
    try {
      await api("/api/v1/speedtests/current", { method: "DELETE" });
    } catch (e) {
      // Ended on its own just before: nothing to cancel.
      if (!(e instanceof ApiError && e.status === 404)) setError(message(e));
    }
    await load();
  }, [load]);

  const saveUrl = useCallback(
    async (url: string): Promise<boolean> => {
      setError("");
      try {
        await api("/api/v1/speedtests/settings", {
          method: "PUT",
          body: { network_url: url },
        });
        await load();
        return true;
      } catch (e) {
        setError(message(e));
        return false;
      }
    },
    [load],
  );

  return { data, available, running, starting, error, start, cancel, saveUrl };
}

/** The servers a server test can be run against. */
export function useTestableServers() {
  const [servers, setServers] = useState<{ id: string; name: string }[]>([]);
  useEffect(() => {
    let alive = true;
    api<{ id: string; name: string; enabled: boolean }[]>(
      "/api/v1/servers",
    ).then(
      (l) =>
        alive &&
        setServers(
          l.map((s) => ({
            id: s.id,
            name: s.enabled
              ? s.name
              : t("diagnostics.speed.server.off", { name: s.name }),
          })),
        ),
      () => undefined,
    );
    return () => {
      alive = false;
    };
  }, []);
  return servers;
}

/** The remote sources a remote test can be run against. */
export function useTestableRemoteSources() {
  const [sources, setSources] = useState<{ id: string; name: string }[]>([]);
  useEffect(() => {
    let alive = true;
    api<{ sources: { id: string; name: string }[] }>(
      "/api/v1/remote-sources",
    ).then(
      (l) =>
        alive && setSources(l.sources.map((s) => ({ id: s.id, name: s.name }))),
      () => undefined,
    );
    return () => {
      alive = false;
    };
  }, []);
  return sources;
}
