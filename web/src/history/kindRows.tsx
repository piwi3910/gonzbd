import type { ReactNode } from "react";
import type { JobSettings, Protocol } from "../api/types.ts";
import { formatBytes, formatNumber } from "../format.ts";
import { t } from "../i18n/index.ts";
import { checksumState, debridInput, torboxRows } from "../job/sourceText.ts";
import { ratioText, timeText } from "../queue/Seeding.tsx";

type Row = { label: string; value: ReactNode; mono?: boolean };

/**
 * The rows of a finished job's details that are its protocol's own: for a
 * torrent what it uploaded and how its seeding ended, for a web or remote file
 * where it came from, the requests that were tried again and the checksum, and
 * for a debrid job the service and the account, and for a Usenet job that went
 * to TorBox the route and what its own servers lacked (otherwise its per-server
 * numbers are the failure's).
 */
export function kindRows(kind: Protocol, s: JobSettings | undefined): Row[] {
  if (!s) return [];
  switch (kind) {
    case "torrent": {
      const sd = s.torrent?.seeding;
      if (!sd) return [];
      return [
        {
          label: t("history.details.uploaded"),
          value: formatBytes(sd.uploaded_bytes),
        },
        { label: t("job.torrentLive.ratio"), value: ratioText(sd) },
        {
          label: t("history.details.seeding"),
          value:
            sd.state === "seeding"
              ? t("job.torrent.seeding.active", {
                  uploaded: formatBytes(sd.uploaded_bytes),
                  ratio: ratioText(sd),
                  time: timeText(sd),
                  peers: sd.peers,
                })
              : // i18n: job.torrent.seeding.done.*
                t(`job.torrent.seeding.done.${sd.reason ?? "user"}`, {
                  uploaded: formatBytes(sd.uploaded_bytes),
                  ratio: ratioText(sd),
                  time: timeText(sd),
                }),
        },
      ];
    }
    case "http": {
      const h = s.http;
      if (!h) return [];
      const dropped = (h.mirrors ?? []).filter((m) => m.state === "dropped");
      const from = h.served_by?.length ? h.served_by.join(", ") : h.host;
      return [
        { label: t("history.details.servedBy"), value: from, mono: true },
        ...(dropped.length > 0
          ? [
              {
                label: t("history.details.droppedMirrors"),
                value: dropped
                  .map((m) => (m.reason ? `${m.host}: ${m.reason}` : m.host))
                  .join("; "),
              },
            ]
          : []),
        {
          label: t("job.source.web.retries"),
          value: formatNumber(h.retries ?? 0),
        },
        ...(h.checksum
          ? [
              {
                label: t("job.source.web.checksum"),
                value: `${h.checksum.algorithm}:${h.checksum.value} · ${checksumState(h.checksum.state)}`,
                mono: true,
              },
            ]
          : []),
      ];
    }
    case "remote": {
      const r = s.remote;
      if (!r) return [];
      return [
        {
          label: t("job.sidePanels.source"),
          value: r.source
            ? `${r.source}${r.kind ? ` · ${r.kind.toUpperCase()}` : ""}`
            : t("job.source.remote.gone"),
        },
        {
          label: t("job.source.remote.path"),
          value: r.path || t("job.source.remote.whole"),
          mono: !!r.path,
        },
        ...(r.files > 0
          ? [
              {
                label: t("job.source.remote.files"),
                value: t("job.source.remote.filesValue", {
                  done: formatNumber(r.files_done),
                  total: formatNumber(r.files),
                  bytesDone: formatBytes(r.bytes_done),
                  bytes: formatBytes(r.bytes),
                }),
              },
            ]
          : []),
        {
          label: t("job.source.remote.copy"),
          value: r.delete_remote
            ? t("job.source.remote.copy.delete")
            : t("job.source.remote.copy.keep"),
        },
      ];
    }
    case "nzb":
      // An NZB job that went to TorBox's Usenet downloader shows both attempts (GONZBD-296).
      return s.torbox ? torboxRows(s.torbox) : [];
    case "debrid": {
      const d = s.debrid;
      if (!d) return [];
      return [
        {
          label: t("job.source.debrid.service"),
          value: d.service_label || d.service || t("job.source.debrid.gone"),
        },
        {
          label: t("job.source.debrid.account"),
          value: d.account || t("job.source.debrid.gone"),
        },
        { label: t("job.source.debrid.input"), value: debridInput(d.input) },
        ...(d.files.length > 0
          ? [
              {
                label: t("job.source.remote.files"),
                value: t("job.source.remote.filesValue", {
                  done: formatNumber(d.files_done),
                  total: formatNumber(d.files.length),
                  bytesDone: formatBytes(
                    d.files
                      .filter((f) => f.done)
                      .reduce((n, f) => n + f.size, 0),
                  ),
                  bytes: formatBytes(d.files.reduce((n, f) => n + f.size, 0)),
                }),
              },
            ]
          : []),
      ];
    }
    default:
      return [];
  }
}
