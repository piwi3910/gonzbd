import {
  useCallback,
  useEffect,
  useRef,
  useState,
  type MouseEvent,
} from "react";
import type { SessionState } from "../api/client.ts";
import type { Status } from "../api/types.ts";
import { LiveContext, useEventStream } from "../events/useEventStream.ts";
import { totalSpeed } from "../events/stream.ts";
import { formatSpeed } from "../format.ts";
import { fetchStatus, setDownloadsPaused } from "../queue/actions.ts";
import { Add } from "../add/Add.tsx";
import { Diagnostics } from "../diagnostics/Diagnostics.tsx";
import { History } from "../history/History.tsx";
import { Queue } from "../queue/Queue.tsx";
import { hrefFor, ROUTES, useRoute, type Route } from "../router.ts";
import { Servers } from "../servers/Servers.tsx";
import { useTheme } from "../theme.ts";

interface Props {
  session: SessionState;
  onLogout: () => void;
}

const TITLES: Record<Route, string> = {
  queue: "Queue",
  add: "Add NZBs",
  history: "History",
  servers: "Servers",
  diagnostics: "Diagnostics",
  settings: "Settings",
};

export function Shell({ session, onLogout }: Props) {
  const live = useEventStream();
  const route = useRoute();
  const { theme, toggle } = useTheme();
  const main = useRef<HTMLElement>(null);
  const first = useRef(true);
  const [status, setStatus] = useState<Status | null>(null);
  const [statusError, setStatusError] = useState("");
  const [now, setNow] = useState(() => Date.now());

  // Speed ages out when a job stops reporting; a 1 s tick re-evaluates it.
  useEffect(() => {
    const t = setInterval(() => setNow(Date.now()), 1000);
    return () => clearInterval(t);
  }, []);

  const loadStatus = useCallback(() => {
    fetchStatus().then(
      (s) => setStatus(s),
      () => undefined,
    );
  }, []);
  useEffect(loadStatus, [loadStatus, live.refetchTick]);
  // Another client changing the flags arrives on the "status" topic.
  const streamStatus = live.stream.status;
  useEffect(() => {
    if (streamStatus) setStatus(streamStatus);
  }, [streamStatus]);

  // Keep the document title in step and hand focus to the new view on navigation.
  useEffect(() => {
    document.title = `${TITLES[route]} · gonzbd`;
    if (first.current) {
      first.current = false;
      return;
    }
    main.current?.focus();
  }, [route]);

  async function togglePause() {
    if (!status) return;
    setStatusError("");
    try {
      setStatus(await setDownloadsPaused(!status.downloads_paused));
    } catch (e) {
      setStatusError(
        e instanceof Error ? e.message : "Could not change the pause state",
      );
    }
  }

  function skip(e: MouseEvent) {
    e.preventDefault(); // "#main" must not become a route
    main.current?.focus();
  }

  const paused = status?.downloads_paused ?? false;
  const speed = totalSpeed(live.stream, now);

  return (
    <LiveContext.Provider value={live}>
      <a className="skip-link" href="#main" onClick={skip}>
        Skip to main content
      </a>
      <header className="app-header">
        <div className="brand">gonzbd</div>
        <nav aria-label="Primary">
          <ul>
            {ROUTES.map((r) => (
              <li key={r.route}>
                <a
                  href={hrefFor(r.route)}
                  aria-current={r.route === route ? "page" : undefined}
                >
                  {r.label}
                </a>
              </li>
            ))}
          </ul>
        </nav>
        <div className="status-area" role="group" aria-label="Download status">
          <button
            type="button"
            aria-pressed={paused}
            disabled={!status}
            onClick={() => void togglePause()}
            title="Pause or resume all downloads"
          >
            Pause all downloads
          </button>
          <span className="speed">
            {paused ? "Paused" : formatSpeed(speed)}
          </span>
          {status && (
            <span className="muted">
              {status.bandwidth_limit > 0
                ? `Limit ${formatSpeed(status.bandwidth_limit)}`
                : "No limit"}
            </span>
          )}
          {live.connection === "reconnecting" && (
            <span role="status" className="reconnecting">
              Reconnecting&hellip;
            </span>
          )}
        </div>
        <div className="user-area">
          <button
            type="button"
            aria-pressed={theme === "dark"}
            onClick={toggle}
          >
            Dark mode
          </button>
          <button type="button" onClick={onLogout}>
            Sign out ({session.username})
          </button>
        </div>
      </header>
      {statusError && (
        <p role="alert" className="error-banner">
          {statusError}
        </p>
      )}
      <main id="main" ref={main} tabIndex={-1}>
        {route === "queue" && <Queue />}
        {route === "add" && <Add />}
        {route === "history" && <History />}
        {route === "servers" && <Servers />}
        {route === "diagnostics" && <Diagnostics />}
        {route === "settings" && <Placeholder title={TITLES[route]} />}
      </main>
    </LiveContext.Provider>
  );
}

function Placeholder({ title }: { title: string }) {
  return (
    <>
      <h1>{title}</h1>
      <p className="empty">This view is not available yet.</p>
    </>
  );
}
