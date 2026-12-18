import { useEffect, useState } from "react";
import { api } from "../api/client.ts";
import { Badge } from "../ds/index.ts";
import { useLive } from "../events/useEventStream.ts";
import { t } from "../i18n/index.ts";
import {
  dscpClassLabel,
  dscpEffectLabel,
  type DscpSettings,
} from "../settings/dscp.ts";

const POLL_MS = 30000;

/**
 * Per traffic class: whether DSCP marking is on and whether the system
 * accepted the mark (GONZBD-258). Hidden by a server without the setting.
 */
export function DscpCard() {
  const live = useLive();
  const [d, setD] = useState<DscpSettings | null>(null);
  useEffect(() => {
    let off = false;
    const load = () =>
      api<DscpSettings>("/api/v1/settings/network/dscp").then(
        (v) => {
          if (!off) setD(v);
        },
        () => undefined,
      );
    void load();
    const timer = setInterval(() => void load(), POLL_MS);
    return () => {
      off = true;
      clearInterval(timer);
    };
  }, [live.refetchTick]);
  if (!d) return null;
  return (
    <section className="az-card gz-dg-panel" aria-labelledby="dg-dscp">
      <div className="gz-dg-head">
        <div>
          <h2 id="dg-dscp" className="gz-dg-title">
            {t("diagnostics.dscp.title")}
          </h2>
          <p className="gz-dg-sub">
            {d.enabled ? t("diagnostics.dscp.sub") : t("diagnostics.dscp.off")}
          </p>
        </div>
        <div className="gz-dg-actions">
          <a
            className="az-btn az-btn--secondary az-btn--sm"
            href="#/settings/network"
          >
            {t("diagnostics.dscp.settings")}
          </a>
        </div>
      </div>
      <ul className="gz-hl" aria-label={t("diagnostics.dscp.title")}>
        {d.classes.map((c) => {
          const s = dscpEffectLabel(c);
          return (
            <li
              key={c.class}
              className="gz-hl__item gz-hl__item--wide"
              data-testid={`dscp-${c.class}`}
            >
              <Badge tone={s.tone} dot>
                {s.text}
              </Badge>
              <div className="gz-hl__body">
                <strong className="gz-hl__title">
                  {dscpClassLabel(c.class)}
                </strong>
                <p className="gz-hl__detail">
                  {c.on
                    ? `${t("diagnostics.dscp.value")}: ${c.dscp}${
                        c.effect === "refused" && c.error ? `. ${c.error}` : ""
                      } (${t("diagnostics.dscp.counts", { marked: c.marked, refused: c.refused })})`
                    : t("dscp.status.off")}
                </p>
              </div>
            </li>
          );
        })}
      </ul>
    </section>
  );
}
