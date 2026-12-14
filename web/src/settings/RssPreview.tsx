import { useState } from "react";
import { api } from "../api/client.ts";
import { Badge, Button } from "../ds/index.ts";
import { formatBytes } from "../format.ts";
import { t } from "../i18n/index.ts";
import { Box, type Push } from "./common.tsx";
import { errorText } from "./helpers.ts";
import {
  actionTone,
  ageText,
  decisionText,
  type RssFeed,
  type RssPreview,
  type RssPreviewItem,
} from "./rss.ts";

const remembered = (k: "taken" | "failed" | "seen") =>
  k === "taken"
    ? t("settings.rssPreview.remembered.taken")
    : k === "failed"
      ? t("settings.rssPreview.remembered.failed")
      : t("settings.rssPreview.remembered.seen");

function Outcome({ it }: { it: RssPreviewItem }) {
  if (it.remembered)
    return (
      <span className="hint">
        {remembered(it.remembered as "taken" | "failed" | "seen")}
      </span>
    );
  return it.would ? (
    <Badge tone="good" icon="plus">
      {t("settings.rssPreview.wouldAdd")}
    </Badge>
  ) : (
    <span className="hint">{t("settings.rssPreview.notAdded")}</span>
  );
}

/** A dry run: every item the feed lists now, which rule decides it and whether a fetch would add it. */
export function RssPreviewBox({ feed, push }: { feed: RssFeed; push: Push }) {
  const [result, setResult] = useState<RssPreview | null>(null);
  const [busy, setBusy] = useState(false);

  async function run() {
    setBusy(true);
    try {
      setResult(
        await api<RssPreview>("/api/v1/rss/preview", {
          method: "POST",
          body: { feed_id: feed.id },
        }),
      );
    } catch (e) {
      push({
        tone: "bad",
        title: t("settings.rssPane.unreadable", { name: feed.name }),
        body: errorText(e),
      });
    } finally {
      setBusy(false);
    }
  }

  // How many items each rule decides; the rest nobody took.
  const perRule = new Map<number, number>();
  let ignored = 0;
  for (const it of result?.items ?? []) {
    if (it.decision.rule)
      perRule.set(it.decision.rule, (perRule.get(it.decision.rule) ?? 0) + 1);
    else ignored++;
  }

  return (
    <Box
      title={t("settings.rssPreview.title")}
      sub={t("settings.rssPreview.sub")}
      actions={
        <Button
          variant="secondary"
          size="sm"
          icon="eye"
          disabled={busy}
          onClick={() => void run()}
        >
          {result
            ? t("settings.rssPreview.runAgain")
            : t("settings.rssPreview.run")}
        </Button>
      }
    >
      {!result ? (
        <p className="hint gz-set-box__empty">
          {t("settings.rssPreview.empty")}
        </p>
      ) : (
        <>
          <p className="gz-set-note gz-rss-summary" role="status">
            {t("settings.rssPreview.summary", {
              total: result.total,
              would: result.would,
            })}
            {[...perRule.entries()]
              .sort((a, b) => a[0] - b[0])
              .map(([n, c]) => t("settings.rssPreview.rule", { n, count: c }))
              .join(" · ")}
            {ignored > 0
              ? t("settings.rssPreview.ignored", { count: ignored })
              : ""}
          </p>
          <div className="gz-set-box__scroll">
            <table
              className="az-table gz-t gz-set-table gz-set-fixed"
              style={{ width: "100%" }}
            >
              <caption className="sr-only">
                {t("settings.rssPreview.caption")}
              </caption>
              <thead>
                <tr>
                  <th scope="col" style={{ width: "42%" }}>
                    {t("settings.rssPreview.col.item")}
                  </th>
                  <th scope="col" style={{ width: "10%" }}>
                    {t("settings.rssPreview.col.size")}
                  </th>
                  <th scope="col" style={{ width: "8%" }}>
                    {t("settings.rssPreview.col.age")}
                  </th>
                  <th scope="col" style={{ width: "16%" }}>
                    {t("settings.rssPreview.col.decidedBy")}
                  </th>
                  <th scope="col" style={{ width: "24%" }}>
                    {t("settings.rssPreview.col.fetchNow")}
                  </th>
                </tr>
              </thead>
              <tbody>
                {result.items.map((it, i) => (
                  <tr key={`${i}-${it.title}`}>
                    <td>
                      <span
                        className="az-table__primary gz-rss-title"
                        title={it.title}
                      >
                        {it.title}
                      </span>
                      {it.categories && it.categories.length > 0 && (
                        <small>{it.categories.join(", ")}</small>
                      )}
                    </td>
                    <td className="gz-mono">
                      {it.size ? formatBytes(it.size) : "—"}
                    </td>
                    <td className="gz-mono">{ageText(it.published) || "—"}</td>
                    <td>
                      <Badge tone={actionTone(it.decision.outcome)}>
                        {decisionText(it.decision)}
                      </Badge>
                    </td>
                    <td>
                      <Outcome it={it} />
                    </td>
                  </tr>
                ))}
              </tbody>
            </table>
          </div>
        </>
      )}
    </Box>
  );
}
