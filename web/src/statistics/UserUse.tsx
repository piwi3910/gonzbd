import { useEffect, useState } from "react";
import { api } from "../api/client.ts";
import { formatBytes, formatNumber } from "../format.ts";
import { t } from "../i18n/index.ts";
import { perPeriod } from "../settings/quota.ts";
import { rangeBounds, type RangeValue } from "./model.ts";

/** GET /api/v1/stats/users: what each owner of jobs downloaded (GONZBD-242). */
export interface UserUseRow {
  user_id: number;
  username?: string;
  bytes: number;
  period?: string;
  allowance: number;
  completed: number;
  failed: number;
}

/**
 * "Use per user": an admin sees every owner, a user its own row. The card
 * loads on its own and stays out of the way when the call fails.
 */
export function UserUseCard({ range }: { range: RangeValue }) {
  const [rows, setRows] = useState<UserUseRow[] | null>(null);
  useEffect(() => {
    let alive = true;
    const { from, to } = rangeBounds(range);
    api<{ users: UserUseRow[] }>(
      `/api/v1/stats/users?from=${from}&to=${to}`,
    ).then(
      (r) => alive && setRows(r.users),
      () => alive && setRows(null),
    );
    return () => {
      alive = false;
    };
  }, [range]);
  if (!rows) return null;
  return (
    <section className="az-card gz-st-table" aria-labelledby="stats-users">
      <div className="gz-st-tablehead">
        <h2 id="stats-users" className="gz-st-title">
          {t("statistics.users.title")}
        </h2>
      </div>
      <div style={{ overflowX: "auto" }}>
        <table className="az-table gz-st-t">
          <thead>
            <tr>
              <th scope="col">{t("statistics.users.col.user")}</th>
              <th scope="col" style={{ textAlign: "right" }}>
                {t("statistics.users.col.bytes")}
              </th>
              <th scope="col" style={{ textAlign: "right" }}>
                {t("statistics.users.col.allowance")}
              </th>
              <th scope="col" style={{ textAlign: "right" }}>
                {t("statistics.users.col.completed")}
              </th>
              <th scope="col" style={{ textAlign: "right" }}>
                {t("statistics.users.col.failed")}
              </th>
            </tr>
          </thead>
          <tbody>
            {rows.length === 0 && (
              <tr>
                <td colSpan={5}>{t("statistics.users.empty")}</td>
              </tr>
            )}
            {rows.map((u) => (
              <tr key={u.user_id}>
                <td>
                  {u.username ||
                    (u.user_id === 0
                      ? t("statistics.users.system")
                      : `#${u.user_id}`)}
                </td>
                <td className="gz-st-num">{formatBytes(u.bytes)}</td>
                <td className="gz-st-num">
                  {u.allowance > 0
                    ? `${formatBytes(u.allowance)} ${perPeriod(u.period ?? "day")}`
                    : t("statistics.users.none")}
                </td>
                <td className="gz-st-num">{formatNumber(u.completed)}</td>
                <td className="gz-st-num">{formatNumber(u.failed)}</td>
              </tr>
            ))}
          </tbody>
        </table>
      </div>
    </section>
  );
}
