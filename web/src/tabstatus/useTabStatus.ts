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
export function useTabStatus(live: LiveView, username: string): void {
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

  const progress = live.stream.progress;
  // The title text depends on the unit and the language, so they re-run it.
  useEffect(() => {
    tabStatus().push(
      deriveStatus(summary, progress, Date.now()),
      badgeCount(summary),
    );
  }, [summary, progress, live.batchTick, mode, lang]);

  useEffect(() => () => tabStatus().dispose(), []);
}
