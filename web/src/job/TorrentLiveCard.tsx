import { t } from "../i18n/index.ts";
import type { TorrentInfo } from "../api/types.ts";
import { ChartLegend, PropertyList } from "../ds/index.ts";
import { liveRows, pieceTone } from "./torrentLive.ts";

const legend = () => [
  { label: t("job.torrentLive.legend.done"), color: "var(--az-brand-mint)" },
  { label: t("job.torrentLive.legend.partial"), color: "var(--az-sky-light)" },
  { label: t("job.torrentLive.legend.missing"), color: "var(--az-track)" },
];

/**
 * What the torrent does now: the peers it is connected to, how fast it moves
 * and which pieces are verified. It stands where a Usenet job has its article
 * map and its news servers.
 */
export function TorrentLiveCard({ torrent }: { torrent: TorrentInfo }) {
  const live = torrent.live;
  return (
    <section className="az-card gz-panel" aria-labelledby="job-swarm">
      <div className="gz-panel__head">
        <div>
          <h2 id="job-swarm" className="gz-panel__title">
            {t("job.torrentLive.title")}
          </h2>
          <p className="gz-panel__sub">
            {live && live.pieces > 0
              ? t("job.torrentLive.sub", {
                  done: live.pieces_done,
                  total: live.pieces,
                })
              : t("job.torrentLive.subIdle")}
          </p>
        </div>
        {live && live.piece_map.length > 0 && <ChartLegend items={legend()} />}
      </div>
      {live ? (
        <>
          <PropertyList items={liveRows(torrent, live)} />
          {live.piece_map.length > 0 && (
            <div
              className="gz-job-map"
              role="img"
              aria-label={t("job.torrentLive.aria", {
                done: live.pieces_done,
                total: live.pieces,
              })}
            >
              {live.piece_map.map((p, i) => (
                <span
                  key={i}
                  className={`gz-job-cell gz-job-cell--${pieceTone(p)}`}
                  title={p >= 0 ? `${p}%` : undefined}
                />
              ))}
            </div>
          )}
        </>
      ) : (
        <p className="gz-panel__sub">{t("job.torrentLive.idle")}</p>
      )}
    </section>
  );
}
