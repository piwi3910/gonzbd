import { t } from "../i18n/index.ts";
import { useCallback, useEffect, useRef, useState } from "react";
import { api, apiUrl } from "../api/client.ts";
import { Alert, Badge, Button } from "../ds/index.ts";
import { formatBytes } from "../format.ts";
import type { JobState } from "../api/types.ts";
import { copyText } from "../clipboard";

/** One media file of a job that can be played (GET /api/v1/jobs/{id}/stream). */
export interface StreamFile {
  name: string;
  size: number;
  ready_bytes: number;
  state: "downloading" | "ready";
  content_type: string;
  kind: "video" | "audio";
  /** Whether a browser plays the type: yes, maybe (depends on the codecs) or no. */
  playable: "yes" | "maybe" | "no";
  source: "download" | "unpacked" | "output";
}

export interface StreamLink {
  name: string;
  url: string;
  absolute_url: string;
  playlist_url: string;
  expires_at: string;
}

const jobPath = (id: string) => `/api/v1/jobs/${encodeURIComponent(id)}`;

export const fetchStreamFiles = (id: string) =>
  api<{ job_id: string; files: StreamFile[] }>(`${jobPath(id)}/stream`);

export const fetchStreamLink = (id: string, name: string) =>
  api<StreamLink>(
    `${jobPath(id)}/stream-link?name=${encodeURIComponent(name)}`,
  );

/** The URL a player of this page opens: same origin, so the session cookie authorizes it. */
export const streamSrc = (id: string, name: string) =>
  apiUrl(`${jobPath(id)}/stream/file?name=${encodeURIComponent(name)}`);

/** The .m3u that carries a signed link, for a download from this page. */
export const playlistHref = (id: string, name: string) =>
  apiUrl(`${jobPath(id)}/stream-playlist?name=${encodeURIComponent(name)}`);

const POLL_MS = 5000;
/** Lifetime of a signed link made here: the server's default, six hours. */
const LINK_HOURS = 6;

type Toast = (t: {
  tone: "good" | "bad";
  title: string;
  body?: string;
}) => void;

function percent(f: StreamFile): number {
  if (f.state === "ready" || f.size <= 0) return f.state === "ready" ? 100 : 0;
  return Math.min(100, Math.floor((f.ready_bytes / f.size) * 100));
}

/**
 * The media files of the job that can be played now, with a player for the
 * types a browser plays and a link for an external one. The card is absent
 * while the job has nothing to play.
 */
export function StreamCard({
  jobId,
  state,
  notify,
}: {
  jobId: string;
  state: JobState;
  notify: Toast;
}) {
  const [files, setFiles] = useState<StreamFile[]>([]);
  const [playing, setPlaying] = useState<string | null>(null);
  const [busy, setBusy] = useState("");
  const alive = useRef(true);
  useEffect(() => {
    alive.current = true;
    return () => {
      alive.current = false;
    };
  }, []);

  const load = useCallback(async () => {
    try {
      const r = await fetchStreamFiles(jobId);
      if (alive.current) setFiles(r.files);
    } catch {
      if (alive.current) setFiles([]);
    }
  }, [jobId]);

  const downloading = files.some((f) => f.state === "downloading");
  useEffect(() => {
    void load();
  }, [load, state]);
  useEffect(() => {
    if (!downloading) return;
    const timer = setInterval(() => void load(), POLL_MS);
    return () => clearInterval(timer);
  }, [downloading, load]);

  // A file that left the list (the job moved on) closes its player.
  useEffect(() => {
    if (playing && !files.some((f) => f.name === playing)) setPlaying(null);
  }, [files, playing]);

  async function copy(name: string) {
    setBusy(name);
    try {
      const link = await fetchStreamLink(jobId, name);
      await copyText(link.absolute_url);
      notify({
        tone: "good",
        title: t("job.stream.copied"),
        body: t("job.stream.copiedBody", { hours: LINK_HOURS }),
      });
    } catch (e) {
      notify({
        tone: "bad",
        title: t("job.stream.linkFailed"),
        body: e instanceof Error ? e.message : undefined,
      });
    } finally {
      setBusy("");
    }
  }

  if (files.length === 0) return null;
  const current = files.find((f) => f.name === playing);
  return (
    <section
      className="az-card gz-panel gz-stream"
      aria-labelledby="job-stream"
    >
      <div className="gz-panel__head">
        <div>
          <h2 id="job-stream" className="gz-panel__title">
            {t("job.stream.title")}
          </h2>
          <p className="gz-panel__sub">{t("job.stream.sub")}</p>
        </div>
      </div>
      <ul className="gz-stream__list">
        {files.map((f) => (
          <li key={f.name} className="gz-stream__row">
            <div className="gz-stream__what">
              <span className="gz-mono gz-stream__name">{f.name}</span>
              <span className="gz-stream__meta">
                {f.size > 0 ? formatBytes(f.size) : "—"}
                {" · "}
                {f.state === "ready" ? (
                  <Badge tone="good">{t("job.stream.ready")}</Badge>
                ) : (
                  <Badge tone="info" dot>
                    {t("job.stream.downloading", { percent: percent(f) })}
                  </Badge>
                )}
              </span>
            </div>
            <div className="gz-stream__acts">
              {f.playable !== "no" && (
                <Button
                  size="sm"
                  variant="secondary"
                  icon={playing === f.name ? "square" : "play"}
                  onClick={() => setPlaying(playing === f.name ? null : f.name)}
                >
                  {playing === f.name
                    ? t("job.stream.stop")
                    : t("job.stream.play")}
                </Button>
              )}
              <Button
                size="sm"
                variant="secondary"
                icon="copy"
                disabled={busy === f.name}
                onClick={() => void copy(f.name)}
              >
                {t("job.stream.copyLink")}
              </Button>
              <a
                className="gz-linkbtn gz-stream__m3u"
                href={playlistHref(jobId, f.name)}
                download
              >
                {t("job.stream.playlist")}
              </a>
            </div>
          </li>
        ))}
      </ul>
      {current && (
        <div className="gz-stream__player">
          {current.kind === "audio" ? (
            <audio
              key={current.name}
              controls
              autoPlay
              preload="metadata"
              src={streamSrc(jobId, current.name)}
              aria-label={current.name}
            />
          ) : (
            <video
              key={current.name}
              controls
              autoPlay
              preload="metadata"
              src={streamSrc(jobId, current.name)}
              aria-label={current.name}
            />
          )}
          {current.state === "downloading" && (
            <p className="gz-job-note">{t("job.stream.whileDownloading")}</p>
          )}
        </div>
      )}
      {files.some((f) => f.playable === "maybe") && (
        <Alert tone="info">{t("job.stream.noteMaybe")}</Alert>
      )}
      {files.some((f) => f.playable === "no") && (
        <Alert tone="warn">{t("job.stream.noteNo")}</Alert>
      )}
      <p className="gz-job-note">
        {t("job.stream.external", { hours: LINK_HOURS })}
      </p>
    </section>
  );
}
