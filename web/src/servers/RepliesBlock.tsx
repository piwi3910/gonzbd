import { useId, useState } from "react";
import type { ServerReply } from "../api/types.ts";
import { Button } from "../ds/index.ts";
import { formatNumber } from "../format.ts";
import { t } from "../i18n/index.ts";
import { explainReply, replyHead, replyLabel, replyLine } from "./replies.ts";

/**
 * What a server answered that was not a success: one status line and, behind
 * Details, the table of distinct replies with their meaning. Nothing is shown
 * for a server with nothing to report.
 */
export function RepliesBlock({
  replies,
  name,
  endpoints,
}: {
  replies: ServerReply[] | undefined;
  name: string;
  /** The server's endpoints, to name the one that gave a reply (GONZBD-247). */
  endpoints?: { id: string; label: string }[];
}) {
  const [open, setOpen] = useState(false);
  const id = useId();
  const line = replyLine(replies);
  if (!line || !replies) return null;
  const named = new Map((endpoints ?? []).map((e) => [e.id, e.label]));
  const byEndpoint = replies.some((r) => r.endpoint);
  return (
    <div className="gz-replies" data-testid="server-replies">
      <div className="gz-row">
        <span className="gz-replies__line">{line}</span>
        <span className="gz-grow" />
        <Button
          variant="ghost"
          size="sm"
          aria-expanded={open}
          aria-controls={id}
          aria-label={`${open ? t("servers.replies.hide") : t("servers.replies.details")}: ${name}`}
          onClick={() => setOpen(!open)}
        >
          {open ? t("servers.replies.hide") : t("servers.replies.details")}
        </Button>
      </div>
      {open && (
        <div
          id={id}
          className="gz-scroll"
          role="region"
          aria-label={`${t("servers.replies.title")}: ${name}`}
          tabIndex={0}
        >
          <table className="az-table gz-srvt">
            <thead>
              <tr>
                <th scope="col">{t("servers.replies.col.reply")}</th>
                {byEndpoint && (
                  <th scope="col">{t("servers.replies.col.endpoint")}</th>
                )}
                <th scope="col">{t("servers.replies.col.what")}</th>
                <th scope="col" style={{ textAlign: "right" }}>
                  {t("servers.replies.col.hour")}
                </th>
                <th scope="col" style={{ textAlign: "right" }}>
                  {t("servers.replies.col.total")}
                </th>
                <th scope="col">{t("servers.replies.col.last")}</th>
              </tr>
            </thead>
            <tbody>
              {replies.map((r) => (
                <tr key={`${r.kind}-${replyHead(r)}-${r.endpoint ?? ""}`}>
                  <td className="gz-mono">{replyLabel(r)}</td>
                  {byEndpoint && (
                    <td>
                      {r.endpoint ? (named.get(r.endpoint) ?? r.endpoint) : "—"}
                    </td>
                  )}
                  <td>
                    {explainReply(r)}
                    {r.text && (
                      <>
                        {" "}
                        <span className="gz-mono">“{r.text}”</span>
                      </>
                    )}
                  </td>
                  <td className="gz-mono" style={{ textAlign: "right" }}>
                    {formatNumber(r.count_hour)}
                  </td>
                  <td className="gz-mono" style={{ textAlign: "right" }}>
                    {formatNumber(r.count_total)}
                  </td>
                  <td className="gz-mono">
                    {new Date(r.last_seen).toLocaleString()}
                    {r.last_job_id ? ` · ${r.last_job_id}` : ""}
                  </td>
                </tr>
              ))}
            </tbody>
          </table>
        </div>
      )}
    </div>
  );
}
