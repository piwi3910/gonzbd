import { useState } from "react";
import { api } from "../api/client.ts";
import type { ServerEntry, ServerTuning } from "../api/types.ts";
import { Badge, Button, Input, SegmentedControl } from "../ds/index.ts";
import { formatSpeed, useSpeedMode } from "../format.ts";
import { decisionBadge } from "./model.ts";

const SHOWN = 5;

const message = (e: unknown) =>
  e instanceof Error ? e.message : "Something went wrong";

const clock = (iso: string) =>
  new Date(iso).toLocaleTimeString([], {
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
      const t = await api<ServerTuning>(
        `/api/v1/servers/${encodeURIComponent(server.id ?? "")}/tuning`,
        { method: "PUT", body },
      );
      onChange(t);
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
        `Enter a whole number from 1 to ${tuning?.ceiling ?? "the ceiling"}`,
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
              Tuner decisions · {name}
            </h2>
            <p className="gz-h2sub">
              Measured every {Math.round(tuning?.window_seconds ?? 60)} s with
              hysteresis; overrides pin the count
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
                    aria-label={`Pinned connections for ${name}`}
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
                    aria-label={`Pin ${name} to this many connections`}
                  >
                    Set
                  </Button>
                </>
              )}
              <SegmentedControl
                aria-label="Tuning mode"
                options={[
                  { value: "auto", label: "Auto" },
                  { value: "pin", label: "Pin" },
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
            ? "Adaptive tuning is not running for this server."
            : "Tuning pauses while this server is disabled."}
        </p>
      ) : decisions.length === 0 ? (
        <p className="gz-empty">No tuning decisions yet.</p>
      ) : (
        <div
          className="gz-scroll"
          role="region"
          aria-label={`Tuning decisions of ${name}`}
          tabIndex={0}
        >
          <table className="az-table gz-srvt">
            <thead>
              <tr>
                <th scope="col" style={{ width: "12%" }}>
                  Time
                </th>
                <th scope="col" style={{ width: "14%" }}>
                  Connections
                </th>
                <th scope="col" style={{ width: "12%" }}>
                  Decision
                </th>
                <th scope="col" style={{ width: "44%" }}>
                  Reason
                </th>
                <th scope="col" style={{ width: "18%", textAlign: "right" }}>
                  Goodput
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
                {all ? "Show fewer" : `Show ${decisions.length - SHOWN} older`}
              </Button>
            </div>
          )}
        </div>
      )}
    </section>
  );
}
