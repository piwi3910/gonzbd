import { useState } from "react";
import { api } from "../api/client.ts";
import type { ServerEntry, ServerTuning } from "../api/types.ts";
import { Badge, Button, Input, SegmentedControl } from "../ds/index.ts";
import { formatSpeed, locale, useSpeedMode } from "../format.ts";
import { t } from "../i18n/index.ts";
import { decisionBadge } from "./model.ts";

const SHOWN = 5;

const message = (e: unknown) =>
  e instanceof Error ? e.message : t("common.somethingWentWrong");

const clock = (iso: string) =>
  new Date(iso).toLocaleTimeString(locale(), {
    hour: "2-digit",
    minute: "2-digit",
    second: "2-digit",
    hourCycle: "h23",
  });

/**
 * The tuner's recent decisions for one server, with the Auto and Pin switch.
 * Pin holds the connection count where it is (or at the number given); Auto
 * lets the tuner decide again.
 */
export function TunerCard({
  server,
  tuning,
  onChange,
}: {
  server: ServerEntry;
  tuning: ServerTuning | undefined;
  onChange: (t: ServerTuning) => void;
}) {
  useSpeedMode();
  const name = server.name || server.host;
  const [error, setError] = useState("");
  const [busy, setBusy] = useState(false);
  const [count, setCount] = useState("");
  const [all, setAll] = useState(false);
  const mode = tuning?.mode ?? (tuning?.override != null ? "pin" : "auto");

  async function put(body: object) {
    setBusy(true);
    setError("");
    try {
      const next = await api<ServerTuning>(
        `/api/v1/servers/${encodeURIComponent(server.id ?? "")}/tuning`,
        { method: "PUT", body },
      );
      onChange(next);
      setCount("");
    } catch (e) {
      setError(message(e));
    } finally {
      setBusy(false);
    }
  }

  function pinAt() {
    const n = Number(count);
    if (!tuning || !Number.isInteger(n) || n < 1 || n > tuning.ceiling) {
      setError(
        tuning
          ? t("servers.tunerCard.error.range", { max: tuning.ceiling })
          : t("servers.tunerCard.error.rangeNoCeiling"),
      );
      return;
    }
    void put({ mode: "pin", connections: n });
  }

  const decisions = tuning?.decisions ?? [];
  const rows = all ? decisions : decisions.slice(0, SHOWN);
  return (
    <section className="az-card gz-tablecard" aria-labelledby="tuner-h">
      <div className="gz-cardhead">
        <div className="gz-row gz-row--wrap">
          <div>
            <h2 id="tuner-h" className="gz-h2">
              {t("servers.tunerCard.title", { name })}
            </h2>
            <p className="gz-h2sub">
              {t("servers.tunerCard.sub", {
                seconds: Math.round(tuning?.window_seconds ?? 60),
              })}
            </p>
          </div>
          {tuning && (
            <div className="gz-tuner__ctl">
              {mode === "pin" && (
                <>
                  <Input
                    size="sm"
                    mono
                    inputMode="numeric"
                    aria-label={t("servers.tunerCard.pinned.aria", { name })}
                    placeholder={String(tuning.override ?? tuning.tuned)}
                    value={count}
                    style={{ width: 84 }}
                    onChange={(e) => setCount(e.target.value)}
                  />
                  <Button
                    variant="secondary"
                    size="sm"
                    disabled={busy || count === ""}
                    onClick={pinAt}
                    aria-label={t("servers.tunerCard.set.aria", { name })}
                  >
                    {t("servers.tunerCard.set")}
                  </Button>
                </>
              )}
              <SegmentedControl
                aria-label={t("servers.tunerCard.mode.aria")}
                options={[
                  { value: "auto", label: t("servers.tunerCard.mode.auto") },
                  { value: "pin", label: t("servers.tunerCard.mode.pin") },
                ]}
                value={mode}
                onChange={(m) => {
                  if (m !== mode && !busy) void put({ mode: m });
                }}
              />
            </div>
          )}
        </div>
        {error && (
          <p role="alert" className="gz-form__err">
            {error}
          </p>
        )}
      </div>
      {!tuning ? (
        <p className="gz-empty">
          {server.enabled
            ? t("servers.tunerCard.notRunning")
            : t("servers.tunerCard.disabled")}
        </p>
      ) : decisions.length === 0 ? (
        <p className="gz-empty">{t("servers.tunerCard.none")}</p>
      ) : (
        <div
          className="gz-scroll"
          role="region"
          aria-label={t("servers.tunerCard.table.aria", { name })}
          tabIndex={0}
        >
          <table className="az-table gz-srvt">
            <thead>
              <tr>
                <th scope="col" style={{ width: "12%" }}>
                  {t("servers.tunerCard.col.time")}
                </th>
                <th scope="col" style={{ width: "14%" }}>
                  {t("servers.tunerCard.col.connections")}
                </th>
                <th scope="col" style={{ width: "12%" }}>
                  {t("servers.tunerCard.col.decision")}
                </th>
                <th scope="col" style={{ width: "44%" }}>
                  {t("servers.tunerCard.col.reason")}
                </th>
                <th scope="col" style={{ width: "18%", textAlign: "right" }}>
                  {t("servers.tunerCard.col.goodput")}
                </th>
              </tr>
            </thead>
            <tbody>
              {rows.map((d) => {
                const b = decisionBadge(d);
                return (
                  <tr key={d.at + d.kind + d.to}>
                    <td>
                      <span className="gz-mono gz-t__sm">{clock(d.at)}</span>
                    </td>
                    <td>
                      <span className="gz-mono gz-t__sm gz-t__strong">
                        {d.from > 0 ? `${d.from} → ${d.to}` : d.to || "—"}
                      </span>
                    </td>
                    <td>
                      <Badge tone={b.tone}>{b.label}</Badge>
                    </td>
                    <td>{d.reason}</td>
                    <td style={{ textAlign: "right" }}>
                      <span className="gz-mono gz-t__sm">
                        {d.goodput_bytes_per_sec > 0
                          ? formatSpeed(d.goodput_bytes_per_sec)
                          : "—"}
                      </span>
                    </td>
                  </tr>
                );
              })}
            </tbody>
          </table>
          {decisions.length > SHOWN && (
            <div className="gz-foot">
              <Button
                variant="ghost"
                size="sm"
                aria-expanded={all}
                onClick={() => setAll((a) => !a)}
              >
                {all
                  ? t("servers.tunerCard.fewer")
                  : t("servers.tunerCard.older", {
                      count: decisions.length - SHOWN,
                    })}
              </Button>
            </div>
          )}
        </div>
      )}
    </section>
  );
}
