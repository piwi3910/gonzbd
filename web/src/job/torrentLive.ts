import { t } from "../i18n/index.ts";
import type { TorrentInfo, TorrentLive } from "../api/types.ts";
import { formatFixed, formatNumber, formatSpeed } from "../format.ts";
import { ratioText } from "../queue/Seeding.tsx";

/** The colour class of a piece map cell: -1 is a cell without selected pieces. */
export function pieceTone(pct: number): "good" | "info" | "none" | "skip" {
  if (pct < 0) return "skip";
  if (pct >= 100) return "good";
  return pct > 0 ? "info" : "none";
}

/** The ratio of a torrent: its seeding's while it seeds, else the live one. */
export function ratioOf(torrent: TorrentInfo): string {
  if (torrent.seeding) return ratioText(torrent.seeding);
  return torrent.live ? formatFixed(torrent.live.ratio, 2) : "—";
}

/** Peers, seeds, rates, ratio and availability, as the client reports them now. */
export function liveRows(torrent: TorrentInfo, live: TorrentLive) {
  return [
    { label: t("job.torrentLive.peers"), value: formatNumber(live.peers) },
    { label: t("job.torrentLive.seeds"), value: formatNumber(live.seeds) },
    {
      label: t("job.torrentLive.down"),
      value: formatSpeed(live.download_rate),
    },
    { label: t("job.torrentLive.up"), value: formatSpeed(live.upload_rate) },
    { label: t("job.torrentLive.ratio"), value: ratioOf(torrent) },
    {
      label: t("job.torrentLive.availability"),
      value: formatFixed(live.availability, 2),
    },
  ];
}
