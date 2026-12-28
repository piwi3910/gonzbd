import { t } from "../i18n/index.ts";
import { useMemo } from "react";
import type { JobFile, JobFiles } from "../api/types.ts";
import { Badge, Input, Meter } from "../ds/index.ts";
import { formatBytes } from "../format.ts";
import { FILES_PREVIEW } from "./useJobData.ts";
import { filePercent } from "./model.ts";

function statusBadge(f: JobFile) {
  switch (f.status) {
    case "done":
      return <Badge tone="good">{t("job.files.done")}</Badge>;
    case "missing":
      return (
        <Badge tone="warn">
          {t("job.files.missing", { n: f.missing_articles })}
        </Badge>
      );
    case "downloading":
      return (
        <Badge tone="info" dot>
          {t("queue.state.downloading")}
        </Badge>
      );
    case "held_back":
      return <Badge tone="outline">{t("job.files.heldBack")}</Badge>;
    default:
      return <Badge tone="neutral">{t("queue.state.queued")}</Badge>;
  }
}

/** The files of the job with progress and status. */
export function FilesCard({
  files,
  expanded,
  onExpand,
  filter,
  onFilter,
  usenet = true,
}: {
  files: JobFiles | null;
  expanded: boolean;
  onExpand: () => void;
  filter: string;
  onFilter: (v: string) => void;
  /** The par2 files of a Usenet job are held back; no other kind has any. */
  usenet?: boolean;
}) {
  const rows = useMemo(() => {
    const all = files?.files ?? [];
    const q = filter.trim().toLowerCase();
    const hit = q ? all.filter((f) => f.name.toLowerCase().includes(q)) : all;
    return expanded || q ? hit : hit.slice(0, FILES_PREVIEW);
  }, [files, filter, expanded]);
  const total = files?.total ?? 0;
  const loaded = files?.files.length ?? 0;
  return (
    <section className="az-card gz-filescard" aria-labelledby="job-files">
      <div className="gz-filescard__head">
        <div>
          <h2 id="job-files" className="gz-panel__title">
            {t("job.files.title")}
          </h2>
          <p className="gz-panel__sub">
            {usenet
              ? t("job.files.sub", { count: total })
              : t("job.files.count", { count: total })}
          </p>
        </div>
        <Input
          size="sm"
          icon="search"
          placeholder={t("job.files.filter")}
          aria-label={t("job.files.filter")}
          value={filter}
          onChange={(e) => onFilter(e.target.value)}
        />
      </div>
      <div className="gz-scroll">
        <table className="az-table gz-ft">
          <thead>
            <tr>
              <th scope="col">{t("job.files.file")}</th>
              <th scope="col" className="gz-ft__size">
                {t("queue.queueTable.size")}
              </th>
              <th scope="col">{t("queue.queueTable.progress")}</th>
              <th scope="col">{t("common.status")}</th>
            </tr>
          </thead>
          <tbody>
            {rows.map((f) => (
              <tr key={f.name}>
                <td>
                  <span className="gz-mono gz-ft__name">{f.name}</span>
                </td>
                <td className="gz-ft__size">
                  <span className="gz-mono">{formatBytes(f.size)}</span>
                </td>
                <td>
                  <Meter
                    tone="mint"
                    value={filePercent(f)}
                    valueLabel={`${filePercent(f)}%`}
                  />
                </td>
                <td>{statusBadge(f)}</td>
              </tr>
            ))}
            {files && rows.length === 0 && (
              <tr>
                <td colSpan={4} className="gz-ft__empty">
                  {files.total === 0
                    ? t("job.files.unknown")
                    : t("job.files.noMatch")}
                </td>
              </tr>
            )}
          </tbody>
        </table>
      </div>
      <div className="gz-filescard__foot">
        {t("job.files.showing", { shown: rows.length, total })}
        {!expanded && !filter.trim() && total > FILES_PREVIEW && (
          <>
            {" · "}
            <button type="button" className="gz-linkbtn" onClick={onExpand}>
              {t("job.files.showAll")}
            </button>
          </>
        )}
        {expanded &&
          loaded < total &&
          ` (${t("job.files.firstLoaded", { count: loaded })})`}
      </div>
    </section>
  );
}
