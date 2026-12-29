import { useEffect, useState } from "react";
import { api } from "../api/client.ts";
import type { PeerCountries } from "../api/types.ts";
import { Alert, Button } from "../ds/index.ts";
import { useLive } from "../events/useEventStream.ts";
import { formatNumber, formatSpeed, useSpeedMode } from "../format.ts";
import { t, useLanguage } from "../i18n/index.ts";

/** How many countries the ranked list shows; the table has all of them. */
export const PEERS_LIST_LIMIT = 8;

export type PeersState =
  | { status: "loading" }
  | { status: "error" }
  | { status: "ready"; data: PeerCountries };

/**
 * GET /api/v1/torrents/peers/countries (GONZBD-334), then the stream topic "torrents.peer_countries". Nothing
 * is asked unless the layout holds the card.
 */
export function usePeerCountries(enabled: boolean): {
  state: PeersState;
  reload: () => void;
} {
  const live = useLive();
  const [state, setState] = useState<PeersState>({ status: "loading" });
  const [tick, setTick] = useState(0);
  useEffect(() => {
    if (!enabled) return;
    let on = true;
    void api<PeerCountries>("/api/v1/torrents/peers/countries").then(
      (data) => on && setState({ status: "ready", data }),
      () => on && setState({ status: "error" }),
    );
    return () => {
      on = false;
    };
  }, [enabled, live.refetchTick, tick]);
  // What the stream pushed last is newer than what the first read answered.
  const pushed = live.stream.peerCountries;
  return {
    state: enabled && pushed ? { status: "ready", data: pushed } : state,
    reload: () => {
      setState({ status: "loading" });
      setTick((n) => n + 1);
    },
  };
}

/** The name of a country in the language in force; an unknown code shows as it is, no code the unknown label. */
export function countryName(code: string, language: string): string {
  if (code === "") return t("dashboard.peersMap.unknown");
  try {
    return (
      new Intl.DisplayNames([language], { type: "region" }).of(code) ?? code
    );
  } catch {
    return code;
  }
}

/** Peers of the torrents by country: a ranked list, or the same as a table; no map. */
export function PeersMapCard({
  state,
  onRetry,
}: {
  state: PeersState;
  onRetry: () => void;
}) {
  useSpeedMode();
  const language = useLanguage();
  const [table, setTable] = useState(false);
  const data = state.status === "ready" ? state.data : null;
  const rows = data?.countries ?? [];
  const max = rows[0]?.peers ?? 1;
  const name = (c: string) => countryName(c, language);
  return (
    <section className="az-card gz-panel" aria-labelledby="dash-peers-map">
      <div className="gz-row">
        <h2 id="dash-peers-map" className="gz-panel__title">
          {t("dashboard.peersMap.title")}
        </h2>
        {rows.length > 0 && (
          <Button
            variant="secondary"
            size="sm"
            aria-pressed={table}
            onClick={() => setTable((v) => !v)}
          >
            {t(
              table
                ? "dashboard.peersMap.asList"
                : "dashboard.peersMap.asTable",
            )}
          </Button>
        )}
      </div>
      {state.status === "loading" && (
        <p className="gz-panel__sub" role="status">
          {t("common.loading")}
        </p>
      )}
      {state.status === "error" && (
        <Alert tone="bad" title={t("dashboard.peersMap.error")}>
          <Button variant="secondary" size="sm" onClick={onRetry}>
            {t("common.retry")}
          </Button>
        </Alert>
      )}
      {data && rows.length === 0 && (
        <p className="gz-panel__sub">{t("dashboard.peersMap.empty")}</p>
      )}
      {rows.length > 0 && !table && (
        <ol
          className="gz-protolist"
          aria-label={t("dashboard.peersMap.listAria")}
        >
          {rows.slice(0, PEERS_LIST_LIMIT).map((r) => (
            <li key={r.country} className="gz-row" data-country={r.country}>
              <span className="gz-protolist__name">{name(r.country)}</span>
              <progress
                className="gz-peers-bar"
                value={r.peers}
                max={max}
                aria-hidden="true"
              />
              <span className="gz-mono gz-strong">{formatNumber(r.peers)}</span>
            </li>
          ))}
        </ol>
      )}
      {rows.length > 0 && table && (
        // A table that can scroll is reachable by keyboard: the wrapper takes focus.
        <div
          className="az-table-wrap gz-peers-table"
          role="region"
          aria-label={t("dashboard.peersMap.tableAria")}
          tabIndex={0}
        >
          <table className="az-table">
            <thead>
              <tr>
                <th scope="col">{t("dashboard.peersMap.colCountry")}</th>
                <th scope="col" style={{ textAlign: "right" }}>
                  {t("dashboard.peersMap.colPeers")}
                </th>
                <th scope="col" style={{ textAlign: "right" }}>
                  {t("dashboard.peersMap.colUp")}
                </th>
                <th scope="col" style={{ textAlign: "right" }}>
                  {t("dashboard.peersMap.colDown")}
                </th>
              </tr>
            </thead>
            <tbody>
              {rows.map((r) => (
                <tr key={r.country}>
                  <th scope="row">{name(r.country)}</th>
                  <td className="gz-mono" style={{ textAlign: "right" }}>
                    {formatNumber(r.peers)}
                  </td>
                  <td className="gz-mono" style={{ textAlign: "right" }}>
                    {formatSpeed(r.up_bps)}
                  </td>
                  <td className="gz-mono" style={{ textAlign: "right" }}>
                    {formatSpeed(r.down_bps)}
                  </td>
                </tr>
              ))}
            </tbody>
          </table>
        </div>
      )}
      {data && !data.attribution.available && rows.length > 0 && (
        <p className="gz-panel__sub">{t("dashboard.peersMap.noData")}</p>
      )}
      {data && (
        <p className="gz-panel__sub">
          {t("dashboard.peersMap.dataBy")}{" "}
          <a href={data.attribution.source_url} rel="noreferrer noopener">
            {data.attribution.source}
          </a>{" "}
          · {data.attribution.licence}
        </p>
      )}
    </section>
  );
}
