import { useState } from "react";
import { api } from "../api/client.ts";
import type { ServerTuning } from "../api/types.ts";
import { formatDate } from "../format.ts";

const SHOWN = 5;

const message = (e: unknown) =>
  e instanceof Error ? e.message : "Something went wrong";

const STATE_TEXT: Record<string, string> = {
  starting: "starting",
  probing: "testing a change",
  holding: "holding",
  settled: "at the useful level",
  idle: "waiting for enough queued work",
  pinned: "pinned by you",
};

/**
 * The adaptive connection tuning of one server: the connections in use now
 * against the configured ceiling, a control to pin the count, and the latest
 * decisions with their reasons.
 */
export function Tuning({
  id,
  name,
  tuning,
  onChange,
}: {
  id: string;
  name: string;
  tuning: ServerTuning;
  onChange: (t: ServerTuning) => void;
}) {
  const [value, setValue] = useState("");
  const [error, setError] = useState("");
  const [busy, setBusy] = useState(false);
  const pinned = tuning.override !== null;

  async function save(override: number | null) {
    setBusy(true);
    setError("");
    try {
      const t = await api<ServerTuning>(
        `/api/v1/servers/${encodeURIComponent(id)}/tuning`,
        {
          method: "PUT",
          body: { override },
        },
      );
      onChange(t);
      setValue("");
    } catch (e) {
      setError(message(e));
    } finally {
      setBusy(false);
    }
  }

  function pin() {
    const n = Number(value);
    if (!Number.isInteger(n) || n < 1 || n > tuning.ceiling) {
      setError(`Enter a whole number from 1 to ${tuning.ceiling}`);
      return;
    }
    void save(n);
  }

  const recent = tuning.decisions.slice(0, SHOWN);
  const older = tuning.decisions.slice(SHOWN);
  return (
    <div
      className="tuning"
      role="group"
      aria-label={`Connection tuning for ${name}`}
    >
      <p className="stats">
        <strong>Connections in use: {tuning.tuned}</strong> of {tuning.ceiling}{" "}
        allowed
        <span className="muted">
          {" "}
          &middot; {STATE_TEXT[tuning.state] ?? tuning.state}
        </span>
        {pinned && <span className="badge">pinned at {tuning.override}</span>}
      </p>
      <div className="tuning-pin">
        <label>
          <span className="muted">Pin connections</span>{" "}
          <input
            type="number"
            min={1}
            max={tuning.ceiling}
            value={value}
            onChange={(e) => setValue(e.target.value)}
            aria-label={`Pin connections for ${name}`}
            aria-invalid={error !== "" || undefined}
          />
        </label>
        <button
          type="button"
          onClick={pin}
          disabled={busy || value === ""}
          aria-label={`Pin ${name} to this many connections`}
        >
          Pin
        </button>
        {pinned && (
          <button
            type="button"
            onClick={() => void save(null)}
            disabled={busy}
            aria-label={`Release the pin on ${name}`}
          >
            Release pin
          </button>
        )}
        {error && (
          <span role="alert" className="bad-text">
            {error}
          </span>
        )}
      </div>
      {tuning.decisions.length === 0 ? (
        <p className="muted">No tuning decisions yet.</p>
      ) : (
        <>
          <h4 className="tuning-h">Recent tuning decisions</h4>
          <ul className="decisions">
            {recent.map((d) => (
              <Decision key={d.at + d.kind + d.to} d={d} />
            ))}
          </ul>
          {older.length > 0 && (
            <details>
              <summary>{older.length} older decisions</summary>
              <ul className="decisions">
                {older.map((d) => (
                  <Decision key={d.at + d.kind + d.to} d={d} />
                ))}
              </ul>
            </details>
          )}
        </>
      )}
    </div>
  );
}

function Decision({ d }: { d: ServerTuning["decisions"][number] }) {
  return (
    <li>
      <span className="muted">{formatDate(d.at)}</span>{" "}
      <strong>{d.from > 0 ? `${d.from} → ${d.to}` : `${d.to}`}</strong>{" "}
      {d.reason}
    </li>
  );
}
