import { useMemo } from "react";
import type { JobFile, JobFiles } from "../api/types.ts";
import { Badge, Input, Meter } from "../ds/index.ts";
import { formatBytes } from "../format.ts";
import { FILES_PREVIEW } from "./useJobData.ts";
import { filePercent } from "./model.ts";

function statusBadge(f: JobFile) {
  switch (f.status) {
    case "done":
      return <Badge tone="good">Done</Badge>;
    case "missing":
      return (
        <Badge tone="warn">{f.missing_articles.toLocaleString()} missing</Badge>
      );
    case "downloading":
      return (
        <Badge tone="info" dot>
          Downloading
        </Badge>
      );
    case "held_back":
      return <Badge tone="outline">Held back</Badge>;
    default:
      return <Badge tone="neutral">Queued</Badge>;
  }
}

/** The files of the job with progress and status. */
export function FilesCard({
  files,
  expanded,
  onExpand,
  filter,
  onFilter,
}: {
  files: JobFiles | null;
  expanded: boolean;
  onExpand: () => void;
  filter: string;
  onFilter: (v: string) => void;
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
            Files
          </h2>
          <p className="gz-panel__sub">
            {total} file{total === 1 ? "" : "s"} · par2 recovery files are held
            back until verification asks for them
          </p>
        </div>
        <Input
          size="sm"
          icon="search"
          placeholder="Filter files"
          aria-label="Filter files"
          value={filter}
          onChange={(e) => onFilter(e.target.value)}
        />
      </div>
      <div className="gz-scroll">
        <table className="az-table gz-ft">
          <thead>
            <tr>
              <th scope="col">File</th>
              <th scope="col" className="gz-ft__size">
                Size
              </th>
              <th scope="col">Progress</th>
              <th scope="col">Status</th>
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
                    ? "The files are not known yet."
                    : "No file matches the filter."}
                </td>
              </tr>
            )}
          </tbody>
        </table>
      </div>
      <div className="gz-filescard__foot">
        Showing {rows.length} of {total}
        {!expanded && !filter.trim() && total > FILES_PREVIEW && (
          <>
            {" · "}
            <button type="button" className="gz-linkbtn" onClick={onExpand}>
              Show all files
            </button>
          </>
        )}
        {expanded && loaded < total && ` (the first ${loaded} are loaded)`}
      </div>
    </section>
  );
}
