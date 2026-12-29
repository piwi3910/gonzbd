import { useCallback, useEffect, useState } from "react";
import { api } from "../api/client.ts";
import type { DiscoverFeed } from "../api/types.ts";
import { Alert, Badge, Button } from "../ds/index.ts";
import { ago } from "../diagnostics/model.ts";
import { useLive } from "../events/useEventStream.ts";
import { formatBytes } from "../format.ts";
import { t } from "../i18n/index.ts";
import { hrefFor } from "../router.ts";

/** How many items the card asks for (the server allows 25). */
export const DISCOVER_LIMIT = 8;

export type DiscoverState =
  | { status: "loading" }
  | { status: "error" }
  | { status: "ready"; feed: DiscoverFeed };

/**
 * GET /api/v1/dashboard/discover (GONZBD-331): what the user's RSS feeds offered that matched and was
 * not added. Nothing is asked unless the layout holds the card.
 */
export function useDiscoverFeed(enabled: boolean): {
  state: DiscoverState;
  reload: () => void;
} {
  const live = useLive();
  const [state, setState] = useState<DiscoverState>({ status: "loading" });
  const [tick, setTick] = useState(0);
  useEffect(() => {
    if (!enabled) return;
    let on = true;
    void api<DiscoverFeed>(
      `/api/v1/dashboard/discover?limit=${DISCOVER_LIMIT}`,
    ).then(
      (feed) => on && setState({ status: "ready", feed }),
      () => on && setState({ status: "error" }),
    );
    return () => {
      on = false;
    };
  }, [enabled, live.refetchTick, tick]);
  const reload = useCallback(() => {
    setState({ status: "loading" });
    setTick((n) => n + 1);
  }, []);
  return { state, reload };
}

/** Whether the dashboard shows the card: an indexer or an RSS feed exists. */
export const discoverShown = (s: DiscoverState): boolean =>
  s.status !== "ready" || s.feed.available;

/** The newest items of the user's RSS feeds that matched a rule and are not added. */
export function DiscoverFeedCard({
  state,
  onRetry,
}: {
  state: DiscoverState;
  onRetry: () => void;
}) {
  return (
    <section className="az-card gz-panel" aria-labelledby="dash-discover">
      <div className="gz-row">
        <h2 id="dash-discover" className="gz-panel__title">
          {t("dashboard.discover.title")}
        </h2>
        <a href={hrefFor("search")}>{t("dashboard.discover.link")}</a>
      </div>
      {state.status === "loading" && (
        <p className="gz-panel__sub" role="status">
          {t("common.loading")}
        </p>
      )}
      {state.status === "error" && (
        <Alert tone="bad" title={t("dashboard.discover.error")}>
          <Button variant="secondary" size="sm" onClick={onRetry}>
            {t("common.retry")}
          </Button>
        </Alert>
      )}
      {state.status === "ready" && state.feed.items.length === 0 && (
        <p className="gz-panel__sub">{t("dashboard.discover.empty")}</p>
      )}
      {state.status === "ready" && (
        <div>
          {state.feed.items.map((it) => (
            <div
              key={`${it.feed_id}/${it.title}/${it.at}`}
              className="gz-recent"
            >
              <div className="gz-row">
                <span className="gz-ellipsis" title={it.title}>
                  {it.title}
                </span>
                <Badge tone="neutral">
                  {t(
                    it.kind === "torrent" ? "add.kind.torrent" : "add.kind.nzb",
                  )}
                </Badge>
              </div>
              <div className="gz-panel__sub gz-mono">
                {it.indexer}
                {it.size > 0 && ` · ${formatBytes(it.size)}`}
                {` · ${ago(it.at)}`}
              </div>
            </div>
          ))}
        </div>
      )}
    </section>
  );
}
