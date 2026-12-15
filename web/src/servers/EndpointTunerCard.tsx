import { useCallback, useEffect, useState } from "react";
import { api } from "../api/client.ts";
import type { EndpointTuning, ServerEntry } from "../api/types.ts";
import { Badge, Button, Switch } from "../ds/index.ts";
import { formatPercent, formatSpeed, locale, useSpeedMode } from "../format.ts";
import { t } from "../i18n/index.ts";

const POLL_MS = 5000;
const SHOWN = 5;

const message = (e: unknown) =>
  e instanceof Error ? e.message : t("common.somethingWentWrong");

const when = (iso: string) =>
  new Date(iso).toLocaleString(locale(), {
    month: "short",
    day: "numeric",
    hour: "2-digit",
    minute: "2-digit",
    hourCycle: "h23",
  });

/** Polls the endpoint tuning of a server with several addresses. */
export function useEndpointTuning(id: string, active: boolean) {
  const [tuning, setTuning] = useState<EndpointTuning>();
  const load = useCallback(async () => {
    try {
      setTuning(
        await api<EndpointTuning>(
          `/api/v1/servers/${encodeURIComponent(id)}/endpoints/tuning`,
        ),
      );
    } catch {
      setTuning(undefined);
    }
  }, [id]);
  useEffect(() => {
    if (!active) return;
    void load();
    const timer = setInterval(() => {
      if (document.visibilityState !== "hidden") void load();
    }, POLL_MS);
    return () => clearInterval(timer);
  }, [active, load]);
  return { tuning, apply: setTuning, reload: load };
}

/**
 * The tuner's changes to the order of a server's addresses: each with the
 * numbers behind it, an Undo for the newest, and the server's switch "Let
 * tuning reorder the addresses" that keeps the order as it is.
 */
export function EndpointTunerCard({
  server,
  onLock,
  onChanged,
}: {
  server: ServerEntry;
  /** Turns the server's endpoint_tuning switch. */
  onLock: (enabled: boolean) => Promise<void>;
  /** The order changed: the server list should be read again. */
  onChanged: () => void;
}) {
  useSpeedMode();
  const name = server.name || server.host;
  const many = (server.endpoints?.length ?? 0) > 1;
  const { tuning, apply } = useEndpointTuning(server.id ?? "", many);
  const [error, setError] = useState("");
  const [busy, setBusy] = useState(false);
  const [all, setAll] = useState(false);
  if (!many) return null;

  const labels = new Map(
    (server.endpoints ?? []).map((e) => [
      e.id ?? "",
      e.label || `${e.host}:${e.port}`,
    ]),
  );
  const decisions = tuning?.decisions ?? [];
  const rows = all ? decisions : decisions.slice(0, SHOWN);
  const enabled = tuning?.enabled ?? server.endpoint_tuning ?? true;

  async function undo() {
    setBusy(true);
    setError("");
    try {
      apply(
        await api<EndpointTuning>(
          `/api/v1/servers/${encodeURIComponent(server.id ?? "")}/endpoints/tuning/undo`,
          { method: "POST" },
        ),
      );
      onChanged();
    } catch (e) {
      setError(message(e));
    } finally {
      setBusy(false);
    }
  }

  async function lock(on: boolean) {
    setBusy(true);
    setError("");
    try {
      await onLock(on);
    } catch (e) {
      setError(message(e));
    } finally {
      setBusy(false);
    }
  }

  return (
    <section
      className="az-card gz-tablecard"
      aria-labelledby="eptuner-h"
      data-testid="endpoint-tuner"
    >
      <div className="gz-cardhead">
        <div className="gz-row gz-row--wrap">
          <div>
            <h2 id="eptuner-h" className="gz-h2">
              {t("servers.endpointTuner.title", { name })}
            </h2>
            <p className="gz-h2sub">{t("servers.endpointTuner.sub")}</p>
          </div>
          <Switch
            label={t("servers.endpoints.tuning")}
            checked={enabled}
            disabled={busy}
            onChange={(e) => void lock(e.target.checked)}
          />
        </div>
        {error && (
          <p role="alert" className="gz-form__err">
            {error}
          </p>
        )}
      </div>
      {decisions.length === 0 ? (
        <p className="gz-empty">
          {enabled
            ? t("servers.endpointTuner.none")
            : t("servers.endpointTuner.locked")}
        </p>
      ) : (
        <div
          className="gz-scroll"
          role="region"
          aria-label={t("servers.endpointTuner.table.aria", { name })}
          tabIndex={0}
        >
          <table className="az-table gz-srvt gz-eptable">
            <thead>
              <tr>
                <th scope="col" style={{ width: "16%" }}>
                  {t("servers.tunerCard.col.time")}
                </th>
                <th scope="col" style={{ width: "22%" }}>
                  {t("servers.endpointTuner.col.order")}
                </th>
                <th scope="col">{t("servers.tunerCard.col.reason")}</th>
                <th scope="col" style={{ width: "14%" }} />
              </tr>
            </thead>
            <tbody>
              {rows.map((d, i) => (
                <tr key={d.id || d.at}>
                  <td>
                    <span className="gz-mono gz-t__sm">{when(d.at)}</span>
                  </td>
                  <td>
                    <span className="gz-t__sm">
                      {d.order_after
                        .map((id) => labels.get(id) ?? id)
                        .join(" → ")}
                    </span>
                  </td>
                  <td>
                    {d.reason}
                    <ul className="gz-eptest">
                      {d.figures.map((f) => (
                        <li key={f.id} className="gz-mono">
                          {t("servers.endpointTuner.figure", {
                            name: f.label || labels.get(f.id) || f.id,
                            requests: f.requests,
                            errors: formatPercent(f.error_rate, 1),
                            speed:
                              f.speed_bytes_per_sec > 0
                                ? formatSpeed(f.speed_bytes_per_sec)
                                : "—",
                            downs: f.downs,
                          })}
                        </li>
                      ))}
                    </ul>
                  </td>
                  <td style={{ textAlign: "right" }}>
                    {d.undone ? (
                      <Badge tone="neutral">
                        {t("servers.endpointTuner.undone")}
                      </Badge>
                    ) : (
                      i === 0 &&
                      tuning?.can_undo && (
                        <Button
                          variant="secondary"
                          size="sm"
                          disabled={busy}
                          onClick={() => void undo()}
                          aria-label={t("servers.endpointTuner.undo.aria", {
                            name,
                          })}
                        >
                          {t("servers.endpointTuner.undo")}
                        </Button>
                      )
                    )}
                  </td>
                </tr>
              ))}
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
