import { useEffect, useState } from "react";
import { api } from "../api/client.ts";
import { Switch } from "../ds/index.ts";
import { formatNumber } from "../format.ts";
import { t } from "../i18n/index.ts";
import "./forecast.css";

interface Ranking {
  enabled: boolean;
  min_samples: number;
}

const message = (e: unknown) =>
  e instanceof Error ? e.message : t("common.somethingWentWrong");

/**
 * The switch of automatic server ranking (GONZBD-204): off by default. It
 * leaves the card out when the server does not answer.
 */
export function RankingCard() {
  const [state, setState] = useState<Ranking | null>(null);
  const [error, setError] = useState("");
  const [busy, setBusy] = useState(false);
  useEffect(() => {
    let alive = true;
    api<Ranking>("/api/v1/servers/ranking").then(
      (r) => alive && setState(r),
      () => undefined,
    );
    return () => {
      alive = false;
    };
  }, []);
  if (!state) return null;
  const change = async (enabled: boolean) => {
    setBusy(true);
    try {
      setState(
        await api<Ranking>("/api/v1/servers/ranking", {
          method: "PUT",
          body: { enabled },
        }),
      );
      setError("");
    } catch (e) {
      setError(`${t("forecast.ranking.error")}: ${message(e)}`);
    } finally {
      setBusy(false);
    }
  };
  return (
    <section className="az-card gz-panel" aria-labelledby="rank-h">
      <div className="gz-cardhead gz-cardhead--bare">
        <div>
          <h2 id="rank-h" className="gz-h2">
            {t("forecast.ranking.title")}
          </h2>
          <p className="gz-h2sub">{t("forecast.ranking.help")}</p>
        </div>
      </div>
      <div className="gz-fc-rank">
        <Switch
          label={t("forecast.ranking.switch")}
          labelPosition="end"
          checked={state.enabled}
          disabled={busy}
          onChange={(e) => void change(e.target.checked)}
        />
        <p className="gz-fc-note">
          {t("forecast.ranking.evidence", {
            min: formatNumber(state.min_samples),
          })}
        </p>
        {error && <p className="gz-fc-bad">{error}</p>}
      </div>
    </section>
  );
}
