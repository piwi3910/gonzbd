import {
  createContext,
  useContext,
  useEffect,
  useState,
  type ReactNode,
} from "react";
import { api, CHANGED_EVENT } from "../api/client.ts";
import { Icon } from "../ds/index.ts";
import { t } from "../i18n/index.ts";
import { sourcesHref, type SourcesTab } from "../router.ts";

/** The answer of GET /api/v1/protocols/health: a protocol that is not in use is absent. */
export interface ProtocolHealth {
  usenet?: { total: number; enabled: number; up: number };
  bittorrent?: {
    mode: "direct" | "interface" | "socks5";
    state: "direct" | "up" | "down";
    reason?: string;
    indexers: number;
  };
  debrid?: {
    total: number;
    valid: number;
    invalid: number;
    untested: number;
    /** Accounts skipped for now: no premium, the service failing or rate-limiting. */
    unavailable?: number;
    /** Accounts whose premium ends within seven days. */
    expiring?: number;
  };
  remote_sources?: {
    total: number;
    reachable: number;
    unreachable: number;
    untested: number;
  };
  web_sites?: { sites: number };
}

/** One line of the sidebar and of the phone's dashboard. */
export interface HealthLine {
  id: string;
  /** The tab of the protocol on the Sources page. */
  tab: SourcesTab;
  text: string;
  /** Something needs attention: the line links to the page. */
  trouble: boolean;
}

/** The lines of the protocols in use, in the order of the navigation. */
export function healthLines(h: ProtocolHealth | null): HealthLine[] {
  if (!h) return [];
  const out: HealthLine[] = [];
  const u = h.usenet;
  if (u)
    out.push({
      id: "usenet",
      tab: "usenet",
      text:
        u.total === 0
          ? t("shell.app.noServers")
          : t("shell.app.serversUp", { up: u.up, total: u.total }),
      trouble: u.up < u.enabled || u.total === 0,
    });
  const b = h.bittorrent;
  if (b)
    out.push({
      id: "bittorrent",
      tab: "bittorrent",
      text:
        b.state === "down"
          ? t("shell.health.torrentDown")
          : b.state === "direct"
            ? t("shell.health.torrentDirect")
            : b.mode === "socks5"
              ? t("shell.health.torrentProxy")
              : t("shell.health.torrentVpn"),
      trouble: b.state === "down",
    });
  const d = h.debrid;
  if (d) {
    // The accounts that are skipped for now and the premiums that end soon follow the count (GONZBD-295).
    const extra = [
      d.unavailable
        ? t("shell.health.debridUnavailable", { count: d.unavailable })
        : "",
      d.expiring ? t("shell.health.debridExpiring", { count: d.expiring }) : "",
    ].filter(Boolean);
    const base =
      d.untested > 0
        ? t("shell.health.debridUntested", {
            valid: d.valid,
            total: d.total,
            untested: d.untested,
          })
        : t("shell.health.debrid", { valid: d.valid, total: d.total });
    out.push({
      id: "debrid",
      tab: "debrid",
      text: [base, ...extra].join(", "),
      trouble: d.invalid > 0 || extra.length > 0,
    });
  }
  const r = h.remote_sources;
  if (r)
    out.push({
      id: "remote-sources",
      tab: "remote-sources",
      text:
        r.untested > 0
          ? t("shell.health.remoteUntested", {
              up: r.reachable,
              total: r.total,
              untested: r.untested,
            })
          : t("shell.health.remote", { up: r.reachable, total: r.total }),
      trouble: r.unreachable > 0,
    });
  const w = h.web_sites;
  if (w)
    out.push({
      id: "web-sites",
      tab: "web-sites",
      text: t("shell.health.web", { count: w.sites }),
      trouble: false,
    });
  return out;
}

/** Whether a protocol in use is in trouble: the one rule of the warning on the Sources item. */
export const sourcesInTrouble = (h: ProtocolHealth | null): boolean =>
  healthLines(h).some((l) => l.trouble);

/** The mark on the Sources item: a protocol in use needs attention. */
export function SourcesTrouble() {
  return (
    <span title={t("protocols.sources.trouble")} data-testid="sources-trouble">
      <Icon name="triangle-alert" size={14} />
      <span className="sr-only">{t("protocols.sources.trouble")}</span>
    </span>
  );
}

const POLL_MS = 30_000;

/**
 * Loads the summary on mount, when a dependency changes, every 30 s while the page is visible and
 * after every change a request made (a server added, an account tested).
 */
export function useLoadedHealth(
  enabled: boolean,
  ...deps: unknown[]
): ProtocolHealth | null {
  const [health, setHealth] = useState<ProtocolHealth | null>(null);
  useEffect(() => {
    if (!enabled) return;
    let alive = true;
    let timer: ReturnType<typeof setTimeout> | undefined;
    const load = () => {
      if (document.visibilityState === "hidden") return;
      api<ProtocolHealth>("/api/v1/protocols/health").then(
        (h) => alive && setHealth(h),
        () => undefined,
      );
    };
    load();
    const poll = setInterval(load, POLL_MS);
    const changed = () => {
      clearTimeout(timer);
      timer = setTimeout(load, 300);
    };
    window.addEventListener(CHANGED_EVENT, changed);
    document.addEventListener("visibilitychange", load);
    return () => {
      alive = false;
      clearInterval(poll);
      clearTimeout(timer);
      window.removeEventListener(CHANGED_EVENT, changed);
      document.removeEventListener("visibilitychange", load);
    };
  }, [enabled, ...deps]);
  return health;
}

const HealthContext = createContext<ProtocolHealth | null>(null);

export function HealthProvider({
  value,
  children,
}: {
  value: ProtocolHealth | null;
  children: ReactNode;
}) {
  return (
    <HealthContext.Provider value={value}>{children}</HealthContext.Provider>
  );
}

/** The summary the shell loaded; null until it arrives and outside the shell. */
export const useProtocolHealth = (): ProtocolHealth | null =>
  useContext(HealthContext);

/**
 * One line per protocol in use. A protocol in trouble is a link to its page, with a warning icon, so
 * a broken VPN or a refused debrid token is as visible as a server that is down.
 */
export function HealthLines({
  className = "",
  ids,
}: {
  className?: string;
  /** Only the lines of these protocols (a section of the dashboard); every protocol in use when absent. */
  ids?: string[];
}) {
  const lines = healthLines(useProtocolHealth()).filter(
    (l) => !ids || ids.includes(l.id),
  );
  if (lines.length === 0) return null;
  return (
    <ul
      className={`gz-health ${className}`.trim()}
      aria-label={t("shell.health.aria")}
    >
      {lines.map((l) => (
        <li key={l.id} className={l.trouble ? "gz-health__bad" : undefined}>
          {l.trouble ? (
            <a href={sourcesHref(l.tab)}>
              <Icon name="triangle-alert" size={13} />
              {l.text}
            </a>
          ) : (
            <span>{l.text}</span>
          )}
        </li>
      ))}
    </ul>
  );
}
