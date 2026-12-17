import { useEffect, useEffectEvent, useState } from "react";
import type { QueueSummary } from "../api/types.ts";
import type { LiveView } from "../events/useEventStream.ts";
import { useSpeedMode } from "../format.ts";
import { useLanguage } from "../i18n/index.ts";
import { fetchSummary } from "../queue/actions.ts";
import { tabStatus } from "./controller.ts";
import { badgeCount, deriveStatus } from "./model.ts";
import { setTabStatusUser, useTabStatusPref } from "./pref.ts";

/**
 * Mounted once by the shell: puts the state of the queue in the tab title, on
 * the favicon and on the app badge. It reads what the event stream already
 * delivers; the one request is the queue summary after the stream says hello,
 * for the case that nothing changed since.
 */
export function useTabStatus(
  live: LiveView,
  username: string,
  now: number,
): void {
  setTabStatusUser(username);
  const enabled = useTabStatusPref();
  const mode = useSpeedMode();
  const lang = useLanguage();
  // The summary the stream last pushed, or the one fetched after hello when
  // that came later (the stream is newer than a request sent before its event).
  const pushed = live.stream.summary;
  const [seed, setSeed] = useState<{
    summary: QueueSummary;
    after: QueueSummary | null;
  } | null>(null);
  const load = useEffectEvent(() => {
    const after = pushed;
    fetchSummary().then(
      (summary) => setSeed({ summary, after }),
      () => undefined,
    );
  });
  useEffect(() => load(), [live.refetchTick]);
  const summary = seed && seed.after === pushed ? seed.summary : pushed;

  useEffect(() => tabStatus().setEnabled(enabled), [enabled]);

  const { progress, metrics, metricsAt } = live.stream;
  // The title text depends on the unit and the language, so they re-run it.
  useEffect(() => {
    tabStatus().follow(() => ({
      status: deriveStatus(summary, progress, Date.now(), {
        metrics,
        metricsAt,
      }),
      count: badgeCount(summary),
    }));
    // `now` is the shell's one-second tick: the top bar re-reads the speed on
    // it, so the tab does too (progress that went stale ages out on both).
  }, [summary, progress, metrics, metricsAt, live.batchTick, mode, lang, now]);

  useEffect(() => () => tabStatus().dispose(), []);
}
