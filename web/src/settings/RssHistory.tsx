import { useEffect } from "react";
import { Badge } from "../ds/index.ts";
import { formatDate } from "../format.ts";
import { navigate } from "../router.ts";
import { Box, LoadState } from "./common.tsx";
import { useLoad } from "./hooks.ts";
import type { RssHistoryItem } from "./rss.ts";

/** What the feeds took: the items they added or could not add, newest first. */
export function RssHistory({ tick }: { tick: number }) {
  const h = useLoad<{ items: RssHistoryItem[] }>(
    "/api/v1/rss/history?limit=50",
  );
  const reload = h.reload;
  useEffect(() => {
    if (tick > 0) reload();
  }, [tick, reload]);

  if (!h.data)
    return (
      <LoadState
        loading={h.loading}
        error={h.error}
        onRetry={h.reload}
        what="the taken items"
      />
    );
  const items = h.data.items;
  return (
    <Box
      title="Taken items"
      sub="Every item a feed added is remembered, so it is never added twice, even when the feed lists it again."
    >
      {items.length === 0 ? (
        <p className="hint gz-set-box__empty">
          Nothing has been added from a feed yet.
        </p>
      ) : (
        <div className="gz-set-box__scroll">
          <table
            className="az-table gz-t gz-set-table gz-set-fixed"
            style={{ width: "100%" }}
          >
            <caption className="sr-only">Items taken from feeds</caption>
            <thead>
              <tr>
                <th scope="col" style={{ width: "46%" }}>
                  Item
                </th>
                <th scope="col" style={{ width: "20%" }}>
                  Feed
                </th>
                <th scope="col" style={{ width: "8%" }}>
                  Rule
                </th>
                <th scope="col" style={{ width: "26%" }}>
                  When
                </th>
              </tr>
            </thead>
            <tbody>
              {items.map((it, i) => (
                <tr key={`${it.feed_id}-${i}-${it.at}`}>
                  <td>
                    <span
                      className="az-table__primary gz-rss-title"
                      title={it.title}
                    >
                      {it.title}
                    </span>
                    {it.state === "failed" && (
                      <small className="gz-set-err">
                        {it.detail || "It could not be added"}
                      </small>
                    )}
                  </td>
                  <td>{it.feed_name}</td>
                  <td className="gz-mono">{it.rule || "—"}</td>
                  <td>
                    {it.state === "failed" ? (
                      <Badge tone="bad">Not added</Badge>
                    ) : it.job_id ? (
                      <a
                        href={`#/job/${it.job_id}`}
                        onClick={(e) => {
                          e.preventDefault();
                          navigate("job", it.job_id);
                        }}
                      >
                        {formatDate(it.at)}
                      </a>
                    ) : (
                      formatDate(it.at)
                    )}
                  </td>
                </tr>
              ))}
            </tbody>
          </table>
        </div>
      )}
    </Box>
  );
}
