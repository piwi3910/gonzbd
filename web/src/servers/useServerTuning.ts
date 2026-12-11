import { useCallback, useEffect, useState } from "react";
import { api } from "../api/client.ts";
import type { ServerTuning } from "../api/types.ts";

export const TUNING_POLL_MS = 5000;

/**
 * Polls the adaptive connection tuning of each server while the page is
 * visible. A server without tuning (disabled, or tuning off) answers 404 and
 * simply has no entry. `apply` stores a status returned by a PUT right away.
 */
export function useServerTuning(ids: string[]): {
  tuning: Record<string, ServerTuning>;
  apply: (t: ServerTuning) => void;
} {
  const [tuning, setTuning] = useState<Record<string, ServerTuning>>({});
  const key = ids.join(",");

  useEffect(() => {
    if (key === "") return;
    const list = key.split(",");
    let cancelled = false;
    const poll = async () => {
      if (document.visibilityState === "hidden") return;
      const results = await Promise.allSettled(
        list.map((id) =>
          api<ServerTuning>(`/api/v1/servers/${encodeURIComponent(id)}/tuning`),
        ),
      );
      if (cancelled) return;
      setTuning((prev) => {
        const next = { ...prev };
        results.forEach((r, i) => {
          if (r.status === "fulfilled") next[list[i]!] = r.value;
          else delete next[list[i]!];
        });
        return next;
      });
    };
    void poll();
    const t = setInterval(() => void poll(), TUNING_POLL_MS);
    const onVisible = () => void poll();
    document.addEventListener("visibilitychange", onVisible);
    return () => {
      cancelled = true;
      clearInterval(t);
      document.removeEventListener("visibilitychange", onVisible);
    };
  }, [key]);

  const apply = useCallback(
    (t: ServerTuning) => setTuning((prev) => ({ ...prev, [t.server_id]: t })),
    [],
  );
  return { tuning, apply };
}
