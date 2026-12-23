import { t } from "../i18n/index.ts";
import { useState } from "react";
import { api, ApiError } from "../api/client.ts";
import type { FilePriority, JobState, TorrentInfo } from "../api/types.ts";
import { Button, Input, Meter, Select, Switch, Tabs } from "../ds/index.ts";
import { ratioText, timeText } from "../queue/Seeding.tsx";
import { formatBytes, useSpeedMode } from "../format.ts";
import { SPEED_UNITS_OF, trimAmount } from "../settings/units.ts";
import { TorrentTrackers } from "./TorrentTrackers.tsx";

type Notify = (n: {
  tone: "good" | "bad";
  title: string;
  body?: string;
}) => void;

const PRIORITIES: FilePriority[] = ["skip", "low", "normal", "high"];
const MAX_PEERS = 2000;

/** The server's explanation of a refusal, when it gave one. */
const detailOf = (e: unknown) =>
  e instanceof ApiError ? e.detail || undefined : undefined;

/** A number typed in the field; "" is 0 (no limit) and anything that is not a number is null. */
function parseAmount(text: string, whole: boolean): number | null {
  const v = text.trim();
  if (v === "") return 0;
  return (whole ? /^\d+$/ : /^\d+([.,]\d+)?$/).test(v)
    ? Number(v.replace(",", "."))
    : null;
}

const pct = (done: number, size: number) =>
  size > 0 ? Math.min(100, Math.floor((done / size) * 100)) : 100;

/**
 * The limits of one torrent (GONZBD-249): its download speed (the job's own
 * speed limit), upload speed and the peers it connects to. Empty or 0 is none.
 */
function TorrentLimits({
  jobId,
  torrent,
  speedLimit,
  disabled,
  notify,
  onChanged,
}: {
  jobId: string;
  torrent: TorrentInfo;
  speedLimit: number;
  disabled: boolean;
  notify: Notify;
  onChanged: () => Promise<void> | void;
}) {
  const unit = SPEED_UNITS_OF[useSpeedMode()][0]!;
  const show = (bps: number) => (bps > 0 ? trimAmount(bps / unit.factor) : "");
  const [down, setDown] = useState(show(speedLimit));
  const [up, setUp] = useState(show(torrent.upload_limit));
  const [peers, setPeers] = useState(
    torrent.max_peers > 0 ? String(torrent.max_peers) : "",
  );
  const [busy, setBusy] = useState(false);
  const downAmount = parseAmount(down, false);
  const upAmount = parseAmount(up, false);
  const peerCount = parseAmount(peers, true);
  const invalid = {
    down: downAmount === null,
    up: upAmount === null,
    peers: peerCount === null || peerCount > MAX_PEERS,
  };
  const bad = invalid.down || invalid.up || invalid.peers;

  async function save() {
    if (downAmount === null || upAmount === null || peerCount === null) return;
    if (bad) return;
    const jobPath = `/api/v1/jobs/${encodeURIComponent(jobId)}`;
    const wantDown = Math.round(downAmount * unit.factor);
    const wantUp = Math.round(upAmount * unit.factor);
    setBusy(true);
    try {
      if (wantDown !== speedLimit)
        await api(jobPath, {
          method: "PATCH",
          body: { speed_limit: wantDown },
        });
      const body: Record<string, number | null> = {};
      if (wantUp !== torrent.upload_limit)
        body.upload_limit = wantUp > 0 ? wantUp : null;
      if (peerCount !== torrent.max_peers)
        body.max_peers = peerCount > 0 ? peerCount : null;
      if (Object.keys(body).length > 0)
        await api(`${jobPath}/torrent`, { method: "PATCH", body });
      notify({ tone: "good", title: t("job.torrent.limits.saved") });
      await onChanged();
    } catch (e) {
      notify({
        tone: "bad",
        title: t("job.torrent.limits.failed"),
        body: detailOf(e),
      });
    } finally {
      setBusy(false);
    }
  }

  const rateError = t("job.torrent.limits.invalidRate");
  return (
    <form
      className="gz-tlimits"
      aria-label={t("job.torrent.limits.title")}
      onSubmit={(e) => {
        e.preventDefault();
        void save();
      }}
    >
      <div className="gz-tlimits__fields">
        <Input
          size="sm"
          inputMode="decimal"
          label={t("job.torrent.limits.download", { unit: unit.label })}
          placeholder={t("job.torrent.limits.none")}
          value={down}
          disabled={disabled || busy}
          error={invalid.down ? rateError : undefined}
          onChange={(e) => setDown(e.target.value)}
        />
        <Input
          size="sm"
          inputMode="decimal"
          label={t("job.torrent.limits.upload", { unit: unit.label })}
          placeholder={t("job.torrent.limits.none")}
          value={up}
          disabled={disabled || busy}
          error={invalid.up ? rateError : undefined}
          onChange={(e) => setUp(e.target.value)}
        />
        <Input
          size="sm"
          inputMode="numeric"
          label={t("job.torrent.limits.peers")}
          placeholder={t("job.torrent.limits.none")}
          value={peers}
          disabled={disabled || busy}
          error={
            invalid.peers
              ? t("job.torrent.limits.invalidPeers", { max: String(MAX_PEERS) })
              : undefined
          }
          onChange={(e) => setPeers(e.target.value)}
        />
        <Button
          size="sm"
          type="submit"
          icon="check"
          disabled={disabled || busy || bad}
        >
          {t("job.torrent.limits.save")}
        </Button>
      </div>
      <p className="gz-panel__sub">{t("job.torrent.limits.hint")}</p>
    </form>
  );
}

/** The files of a torrent job (GONZBD-228), their priorities, its limits and trackers (GONZBD-249). */
export function TorrentCard({
  jobId,
  state,
  torrent,
  speedLimit = 0,
  notify,
  onChanged,
}: {
  jobId: string;
  state: JobState;
  torrent: TorrentInfo;
  /** The job's own download limit in bytes per second; 0 is none. */
  speedLimit?: number;
  notify: Notify;
  onChanged: () => Promise<void> | void;
}) {
  const [busy, setBusy] = useState(false);
  const [tab, setTab] = useState<"files" | "trackers">("files");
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

  async function setPriority(index: number, priority: FilePriority) {
    setBusy(true);
    try {
      await api(`/api/v1/jobs/${encodeURIComponent(jobId)}/torrent`, {
        method: "PATCH",
        body: { file_priorities: { [String(index)]: priority } },
      });
    } catch (e) {
      notify({
        tone: "bad",
        title: t("job.torrent.priority.failed"),
        body: detailOf(e),
      });
    }
    try {
      await onChanged();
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
      <TorrentLimits
        key={`${speedLimit}/${torrent.upload_limit}/${torrent.max_peers}`}
        jobId={jobId}
        torrent={torrent}
        speedLimit={speedLimit}
        disabled={state === "cancelled"}
        notify={notify}
        onChanged={onChanged}
      />
      <div className="gz-tabsbar">
        <Tabs
          items={[
            { id: "files", label: t("job.torrent.tab.files") },
            { id: "trackers", label: t("job.torrent.tab.trackers") },
          ]}
          value={tab}
          onChange={(id) => setTab(id as "files" | "trackers")}
        />
      </div>
      {tab === "trackers" ? (
        <TorrentTrackers jobId={jobId} state={state} notify={notify} />
      ) : (
        torrent.files.length > 0 && (
          <div className="gz-scroll">
            <table className="az-table gz-ft">
              <thead>
                <tr>
                  <th scope="col">{t("job.files.file")}</th>
                  <th scope="col" className="gz-ft__size">
                    {t("queue.queueTable.size")}
                  </th>
                  <th scope="col">{t("queue.queueTable.progress")}</th>
                  <th scope="col">{t("job.torrent.priority.column")}</th>
                </tr>
              </thead>
              <tbody>
                {torrent.files.map((f) => (
                  <tr key={f.index}>
                    <td className="gz-ft__name">{f.path}</td>
                    <td className="gz-ft__size">{formatBytes(f.size)}</td>
                    <td>
                      {f.priority !== "skip" ? (
                        <Meter
                          tone="mint"
                          value={pct(f.done, f.size)}
                          valueLabel={`${pct(f.done, f.size)}%`}
                        />
                      ) : null}
                    </td>
                    <td>
                      <Select
                        size="sm"
                        id={`torrent-priority-${f.index}`}
                        aria-label={t("job.torrent.priority.label", {
                          file: f.path,
                        })}
                        value={f.priority}
                        disabled={busy || finished}
                        options={PRIORITIES.map((p) => ({
                          value: p,
                          // i18n: job.torrent.priority.*
                          label: t(`job.torrent.priority.${p}`),
                        }))}
                        onChange={(e) =>
                          void setPriority(
                            f.index,
                            e.target.value as FilePriority,
                          )
                        }
                      />
                    </td>
                  </tr>
                ))}
              </tbody>
            </table>
          </div>
        )
      )}
    </section>
  );
}
