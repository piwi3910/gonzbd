import { useEffect, useState } from "react";
import { api } from "../api/client.ts";
import type { ServerStats } from "../api/types.ts";

export const STATS_POLL_MS = 2000;

/**
 * Polls per-server counters while the page is visible. There is no server
 * topic on the event stream yet, so this is the live source.
 */
export function useServerStats(ids: string[]): Record<string, ServerStats> {
  const [stats, setStats] = useState<Record<string, ServerStats>>({});
  const key = ids.join(",");

  useEffect(() => {
    if (key === "") return;
    const list = key.split(",");
    let cancelled = false;
    const poll = async () => {
      if (document.visibilityState === "hidden") return;
      const results = await Promise.allSettled(
        list.map((id) =>
          api<ServerStats>(`/api/v1/servers/${encodeURIComponent(id)}/stats`),
        ),
      );
      if (cancelled) return;
      setStats((prev) => {
        const next = { ...prev };
        results.forEach((r, i) => {
          if (r.status === "fulfilled") next[list[i]!] = r.value;
        });
        return next;
      });
    };
    void poll();
    const t = setInterval(() => void poll(), STATS_POLL_MS);
    const onVisible = () => void poll();
    document.addEventListener("visibilitychange", onVisible);
    return () => {
      cancelled = true;
      clearInterval(t);
      document.removeEventListener("visibilitychange", onVisible);
    };
  }, [key]);

  return stats;
}
