import { useEffect, useState } from "react";
import { api } from "../api/client.ts";
import { Badge, Input, Select, Switch } from "../ds/index.ts";
import { Box } from "./common.tsx";
import { errorText } from "./helpers.ts";
import {
  EXAMPLE_NAME,
  SKIP_TEXT,
  typeLabel,
  type SorterPreview,
} from "./sorting.ts";

/** How the name was read, as a sentence. */
function readAs(p: SorterPreview): string {
  const parts: string[] = [typeLabel(p.kind)];
  if (p.title) parts.push(`“${p.title}”`);
  if (p.kind === "tv") {
    if (p.season_pack && p.episodes.length === 0)
      parts.push(`season ${p.season}`);
    else parts.push(`season ${p.season}, episode ${p.episodes.join("-")}`);
  }
  if (p.year) parts.push(String(p.year));
  if (p.episode_title) parts.push(`episode title “${p.episode_title}”`);
  if (p.resolution) parts.push(p.resolution);
  return parts.join(" · ");
}

/**
 * The preview: the path a sample job name would be sorted to and the sorter that takes it. While
 * a sorter is being edited it shows that sorter's format instead of the saved ones.
 */
export function SortingPreviewBox({
  draft,
  label,
  categories,
}: {
  /** The format being edited, or null. */
  draft: string | null;
  /** The multi-part label being edited. */
  label: string;
  categories: string[];
}) {
  const [name, setName] = useState(EXAMPLE_NAME);
  const [category, setCategory] = useState("");
  const [viaApi, setViaApi] = useState(false);
  const [result, setResult] = useState<SorterPreview | null>(null);
  const [error, setError] = useState("");

  useEffect(() => {
    if (!name.trim()) {
      setResult(null);
      setError("");
      return;
    }
    let off = false;
    const t = setTimeout(() => {
      api<SorterPreview>("/api/v1/sorters/preview", {
        method: "POST",
        body: {
          name,
          category,
          via_api: viaApi,
          ...(draft !== null ? { format: draft, multipart_label: label } : {}),
        },
      }).then(
        (r) => {
          if (off) return;
          setResult(r);
          setError("");
        },
        (e) => {
          if (!off) setError(errorText(e));
        },
      );
    }, 250);
    return () => {
      off = true;
      clearTimeout(t);
    };
  }, [name, category, viaApi, draft, label]);

  return (
    <Box
      title="Preview"
      sub={
        draft !== null
          ? "Shows the format you are editing, not the saved sorters."
          : "Type the name of a job to see the sorter that takes it and the path its files get. Nothing is moved."
      }
      pad
    >
      <div className="gz-hook-grid">
        <Input
          label="Job name"
          mono
          spellCheck={false}
          autoComplete="off"
          value={name}
          onChange={(e) => setName(e.target.value)}
        />
        <Select
          label="Category"
          value={category}
          options={[
            { value: "", label: "Default (no category)" },
            ...categories
              .filter((c) => c !== "*")
              .map((c) => ({ value: c, label: c })),
          ]}
          onChange={(e) => setCategory(e.target.value)}
        />
      </div>
      <div className="gz-set-switches">
        <Switch
          label="The job was added through an API"
          checked={viaApi}
          onChange={(e) => setViaApi(e.target.checked)}
        />
      </div>
      {error && (
        <p className="gz-set-err" role="alert">
          {error}
        </p>
      )}
      {result && (
        <div className="gz-sort-result" aria-live="polite">
          <dl className="gz-sort-facts">
            <dt>The name reads as</dt>
            <dd data-testid="sort-read">{readAs(result)}</dd>
            <dt>Sorter</dt>
            <dd data-testid="sort-sorter">
              {draft !== null ? (
                <Badge tone="info">The format being edited</Badge>
              ) : result.matched ? (
                <Badge tone="good" icon="check">
                  {result.matched.name}
                </Badge>
              ) : (
                <Badge>None takes it</Badge>
              )}
              {draft === null && result.skipped.length > 0 && (
                <small className="hint">
                  {result.skipped
                    .map((s) => `${s.name}: ${SKIP_TEXT[s.reason]}`)
                    .join(" · ")}
                </small>
              )}
            </dd>
            <dt>Path in the category's folder</dt>
            <dd>
              {result.path ? (
                <code className="gz-mono gz-sort-path" data-testid="sort-path">
                  {result.path}
                </code>
              ) : (
                <span className="hint" data-testid="sort-path">
                  The job is published as it is, in a folder of its own name.
                </span>
              )}
              {result.path && (
                <small className="hint">
                  {result.renames_files
                    ? "The largest file is renamed to this; the files that go with it follow it."
                    : "The files keep their names and move into this folder."}
                </small>
              )}
            </dd>
          </dl>
        </div>
      )}
    </Box>
  );
}
