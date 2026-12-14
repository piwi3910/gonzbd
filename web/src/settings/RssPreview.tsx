import { useState } from "react";
import { api } from "../api/client.ts";
import { Badge, Button } from "../ds/index.ts";
import { formatBytes } from "../format.ts";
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

const REMEMBERED = {
  taken: "Already added",
  failed: "Could not be added",
  seen: "Seen before the rules ran",
} as const;

function Outcome({ it }: { it: RssPreviewItem }) {
  if (it.remembered)
    return (
      <span className="hint">
        {REMEMBERED[it.remembered as keyof typeof REMEMBERED]}
      </span>
    );
  return it.would ? (
    <Badge tone="good" icon="plus">
      Would be added
    </Badge>
  ) : (
    <span className="hint">Not added</span>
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
        title: `${feed.name} could not be read`,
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
      title="Preview"
      sub="Reads the feed now and shows what each rule would do with every item. Nothing is added."
      actions={
        <Button
          variant="secondary"
          size="sm"
          icon="eye"
          disabled={busy}
          onClick={() => void run()}
        >
          {result ? "Run again" : "Run preview"}
        </Button>
      }
    >
      {!result ? (
        <p className="hint gz-set-box__empty">
          Run the preview to see the feed&apos;s items against the saved rules.
        </p>
      ) : (
        <>
          <p className="gz-set-note gz-rss-summary" role="status">
            {`${result.total} items, ${result.would} would be added. `}
            {[...perRule.entries()]
              .sort((a, b) => a[0] - b[0])
              .map(([n, c]) => `Rule ${n}: ${c}`)
              .join(" · ")}
            {ignored > 0 ? ` · Ignored: ${ignored}` : ""}
          </p>
          <div className="gz-set-box__scroll">
            <table
              className="az-table gz-t gz-set-table gz-set-fixed"
              style={{ width: "100%" }}
            >
              <caption className="sr-only">Items in the feed</caption>
              <thead>
                <tr>
                  <th scope="col" style={{ width: "42%" }}>
                    Item
                  </th>
                  <th scope="col" style={{ width: "10%" }}>
                    Size
                  </th>
                  <th scope="col" style={{ width: "8%" }}>
                    Age
                  </th>
                  <th scope="col" style={{ width: "16%" }}>
                    Decided by
                  </th>
                  <th scope="col" style={{ width: "24%" }}>
                    A fetch now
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
