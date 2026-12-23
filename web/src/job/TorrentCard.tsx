import { t } from "../i18n/index.ts";
import { useState } from "react";
import { api } from "../api/client.ts";
import type { JobState, TorrentInfo } from "../api/types.ts";
import { Badge, Button, Meter, Switch } from "../ds/index.ts";
import { ratioText, timeText } from "../queue/Seeding.tsx";
import { formatBytes } from "../format.ts";

const pct = (done: number, size: number) =>
  size > 0 ? Math.min(100, Math.floor((done / size) * 100)) : 100;

/** The files of a torrent job (GONZBD-228) and whether it downloads in order. */
export function TorrentCard({
  jobId,
  state,
  torrent,
  notify,
  onChanged,
}: {
  jobId: string;
  state: JobState;
  torrent: TorrentInfo;
  notify: (n: { tone: "good" | "bad"; title: string }) => void;
  onChanged: () => Promise<void> | void;
}) {
  const [busy, setBusy] = useState(false);
  const finished = state === "completed" || state === "cancelled";
  const selected = torrent.files.filter((f) => f.selected).length;

  async function toggle(on: boolean) {
    setBusy(true);
    try {
      await api(`/api/v1/jobs/${encodeURIComponent(jobId)}/torrent`, {
        method: "PATCH",
        body: { sequential: on },
      });
      await onChanged();
    } catch {
      notify({ tone: "bad", title: t("job.torrent.sequentialFailed") });
    } finally {
      setBusy(false);
    }
  }

  async function stopSeeding(removeFiles: boolean) {
    setBusy(true);
    try {
      await api(
        `/api/v1/jobs/${encodeURIComponent(jobId)}/seeding/stop?remove_files=${removeFiles}`,
        { method: "POST" },
      );
      await onChanged();
    } catch {
      notify({ tone: "bad", title: t("job.torrent.seeding.stopFailed") });
    } finally {
      setBusy(false);
    }
  }

  const seeding = torrent.seeding;
  return (
    <section className="az-card gz-filescard" aria-labelledby="job-torrent">
      <div className="gz-filescard__head">
        <div>
          <h2 id="job-torrent" className="gz-panel__title">
            {t("job.torrent.title")}
          </h2>
          <p className="gz-panel__sub">
            {torrent.files.length === 0
              ? t("job.torrent.noFiles")
              : t("job.torrent.sub", {
                  selected,
                  count: torrent.files.length,
                })}
          </p>
          {torrent.info_hash && (
            <p className="gz-panel__sub">
              {t("job.torrent.hash")}: <code>{torrent.info_hash}</code>
            </p>
          )}
        </div>
        <Switch
          label={t("job.torrent.sequential")}
          hint={t("job.torrent.sequential.hint")}
          checked={torrent.sequential}
          disabled={busy || finished}
          onChange={(e) => void toggle(e.target.checked)}
        />
      </div>
      {seeding && (
        <div
          className="gz-filescard__head"
          role="group"
          aria-label={t("job.torrent.seeding.title")}
        >
          <div>
            <h3 className="gz-panel__title">
              {t("job.torrent.seeding.title")}
            </h3>
            <p className="gz-panel__sub">
              {seeding.state === "seeding"
                ? t("job.torrent.seeding.active", {
                    uploaded: formatBytes(seeding.uploaded_bytes),
                    ratio: ratioText(seeding),
                    time: timeText(seeding),
                    peers: seeding.peers,
                  })
                : // i18n: job.torrent.seeding.done.*
                  t(`job.torrent.seeding.done.${seeding.reason ?? "user"}`, {
                    uploaded: formatBytes(seeding.uploaded_bytes),
                    ratio: ratioText(seeding),
                    time: timeText(seeding),
                  })}
            </p>
          </div>
          {seeding.state === "seeding" && (
            <div style={{ display: "flex", gap: 8 }}>
              <Button
                size="sm"
                variant="secondary"
                disabled={busy}
                onClick={() => void stopSeeding(true)}
              >
                {t("job.torrent.seeding.stop")}
              </Button>
              <Button
                size="sm"
                variant="ghost"
                disabled={busy}
                onClick={() => void stopSeeding(false)}
              >
                {t("job.torrent.seeding.stopKeep")}
              </Button>
            </div>
          )}
        </div>
      )}
      {torrent.files.length > 0 && (
        <div className="gz-scroll">
          <table className="az-table gz-ft">
            <thead>
              <tr>
                <th scope="col">{t("job.files.file")}</th>
                <th scope="col" className="gz-ft__size">
                  {t("queue.queueTable.size")}
                </th>
                <th scope="col">{t("queue.queueTable.progress")}</th>
                <th scope="col" />
              </tr>
            </thead>
            <tbody>
              {torrent.files.map((f) => (
                <tr key={f.index}>
                  <td className="gz-ft__name">{f.path}</td>
                  <td className="gz-ft__size">{formatBytes(f.size)}</td>
                  <td>
                    {f.selected ? (
                      <Meter
                        tone="mint"
                        value={pct(f.done, f.size)}
                        valueLabel={`${pct(f.done, f.size)}%`}
                      />
                    ) : null}
                  </td>
                  <td>
                    {f.selected ? (
                      <Badge tone="neutral">{t("job.torrent.selected")}</Badge>
                    ) : (
                      <Badge tone="outline">{t("job.torrent.skipped")}</Badge>
                    )}
                  </td>
                </tr>
              ))}
            </tbody>
          </table>
        </div>
      )}
    </section>
  );
}
