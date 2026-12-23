import { t } from "../i18n/index.ts";
import { useCallback, useEffect, useState } from "react";
import { api } from "../api/client.ts";
import type { Seeding, SeedingList } from "../api/types.ts";
import { useLive } from "../events/useEventStream.ts";
import { formatBytes, formatDuration, formatFixed } from "../format.ts";
import { hrefFor, navigate } from "../router.ts";

/** Safety net: a limit that ends seeding is not announced on the stream. */
const POLL_MS = 10000;

/**
 * The finished torrents that still upload from their own files (GONZBD-229). They are completed jobs, so
 * the queue does not list them; this loads them on their own, reloads when job snapshots arrive and
 * every few seconds.
 */
export function useSeeding(): { list: SeedingList | null; error: boolean } {
  const live = useLive();
  const [list, setList] = useState<SeedingList | null>(null);
  const [error, setError] = useState(false);
  const reload = useCallback(async () => {
    try {
      setList(await api<SeedingList>("/api/v1/seeding"));
      setError(false);
    } catch {
      setError(true);
    }
  }, []);
  useEffect(() => {
    void reload();
  }, [reload, live.refetchTick]);
  useEffect(() => {
    const timer = setInterval(() => void reload(), POLL_MS);
    return () => clearInterval(timer);
  }, [reload]);
  const updates = live.stream.jobUpdates;
  useEffect(() => {
    if (updates.length === 0) return;
    const timer = setTimeout(() => void reload(), 250);
    return () => clearTimeout(timer);
  }, [updates, reload]);
  return { list, error };
}

/** "1.25", or "1.25 of 2" when a limit applies. */
export function ratioText(s: Seeding): string {
  const r = formatFixed(s.ratio, 2);
  return s.ratio_limit > 0
    ? t("queue.seeding.ratioOf", {
        ratio: r,
        limit: formatFixed(s.ratio_limit, 2),
      })
    : r;
}

/** The time seeded, with the limit when there is one. */
export function timeText(s: Seeding): string {
  const d = formatDuration(s.seconds);
  return s.minutes_limit > 0
    ? t("queue.seeding.timeOf", {
        time: d,
        limit: formatDuration(s.minutes_limit * 60),
      })
    : d;
}

/** The seeding torrents, apart from the queue. */
export function SeedingTable({ jobs }: { jobs: SeedingList["jobs"] }) {
  if (jobs.length === 0)
    return <p className="gz-none">{t("queue.seeding.none")}</p>;
  return (
    <div className="gz-scroll">
      <table className="az-table">
        <caption className="sr-only">{t("queue.seeding.caption")}</caption>
        <thead>
          <tr>
            <th scope="col">{t("common.name")}</th>
            <th scope="col">{t("queue.seeding.uploaded")}</th>
            <th scope="col">{t("queue.seeding.ratio")}</th>
            <th scope="col">{t("queue.seeding.time")}</th>
            <th scope="col">{t("queue.seeding.peers")}</th>
          </tr>
        </thead>
        <tbody>
          {jobs.map((j) => (
            <tr key={j.id}>
              <td>
                <a
                  href={hrefFor("job", j.id)}
                  onClick={(e) => {
                    e.preventDefault();
                    navigate("job", j.id);
                  }}
                >
                  {j.name}
                </a>
              </td>
              <td className="gz-mono">
                {formatBytes(j.seeding.uploaded_bytes)}
              </td>
              <td className="gz-mono">{ratioText(j.seeding)}</td>
              <td className="gz-mono">{timeText(j.seeding)}</td>
              <td className="gz-mono">{j.seeding.peers}</td>
            </tr>
          ))}
        </tbody>
      </table>
    </div>
  );
}
