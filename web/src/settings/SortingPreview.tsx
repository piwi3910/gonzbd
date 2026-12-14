import { useEffect, useState } from "react";
import { api } from "../api/client.ts";
import { Badge, Input, Select, Switch } from "../ds/index.ts";
import { t } from "../i18n/index.ts";
import { Box } from "./common.tsx";
import { errorText } from "./helpers.ts";
import {
  EXAMPLE_NAME,
  skipText,
  typeLabel,
  type SorterPreview,
} from "./sorting.ts";

/** How the name was read, as a sentence. */
function readAs(p: SorterPreview): string {
  const parts: string[] = [typeLabel(p.kind)];
  if (p.title) parts.push(t("settings.sorting.read.title", { title: p.title }));
  if (p.kind === "tv") {
    if (p.season_pack && p.episodes.length === 0)
      parts.push(t("settings.sorting.read.season", { season: p.season }));
    else
      parts.push(
        t("settings.sorting.read.seasonEpisode", {
          season: p.season,
          episodes: p.episodes.join("-"),
        }),
      );
  }
  if (p.year) parts.push(String(p.year));
  if (p.episode_title)
    parts.push(
      t("settings.sorting.read.episodeTitle", { title: p.episode_title }),
    );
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
      title={t("settings.sorting.preview.title")}
      sub={
        draft !== null
          ? t("settings.sorting.preview.sub.draft")
          : t("settings.sorting.preview.sub")
      }
      pad
    >
      <div className="gz-hook-grid">
        <Input
          label={t("settings.sorting.preview.jobName")}
          mono
          spellCheck={false}
          autoComplete="off"
          value={name}
          onChange={(e) => setName(e.target.value)}
        />
        <Select
          label={t("settings.sorting.preview.category")}
          value={category}
          options={[
            { value: "", label: t("settings.sorting.preview.noCategory") },
            ...categories
              .filter((c) => c !== "*")
              .map((c) => ({ value: c, label: c })),
          ]}
          onChange={(e) => setCategory(e.target.value)}
        />
      </div>
      <div className="gz-set-switches">
        <Switch
          label={t("settings.sorting.preview.viaApi")}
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
            <dt>{t("settings.sorting.preview.readsAs")}</dt>
            <dd data-testid="sort-read">{readAs(result)}</dd>
            <dt>{t("settings.sorting.preview.sorter")}</dt>
            <dd data-testid="sort-sorter">
              {draft !== null ? (
                <Badge tone="info">
                  {t("settings.sorting.preview.beingEdited")}
                </Badge>
              ) : result.matched ? (
                <Badge tone="good" icon="check">
                  {result.matched.name}
                </Badge>
              ) : (
                <Badge>{t("settings.sorting.preview.noneTakes")}</Badge>
              )}
              {draft === null && result.skipped.length > 0 && (
                <small className="hint">
                  {result.skipped
                    .map((s) =>
                      t("settings.sorting.skip.line", {
                        name: s.name,
                        reason: skipText(s.reason),
                      }),
                    )
                    .join(" · ")}
                </small>
              )}
            </dd>
            <dt>{t("settings.sorting.preview.path")}</dt>
            <dd>
              {result.path ? (
                <code className="gz-mono gz-sort-path" data-testid="sort-path">
                  {result.path}
                </code>
              ) : (
                <span className="hint" data-testid="sort-path">
                  {t("settings.sorting.preview.asIs")}
                </span>
              )}
              {result.path && (
                <small className="hint">
                  {result.renames_files
                    ? t("settings.sorting.preview.renamed")
                    : t("settings.sorting.preview.moved")}
                </small>
              )}
            </dd>
          </dl>
        </div>
      )}
    </Box>
  );
}
