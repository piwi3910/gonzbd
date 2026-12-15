import { t } from "../i18n/index.ts";
import { Fragment, useCallback, useEffect, useRef, useState } from "react";
import { api, ApiError } from "../api/client.ts";
import {
  Alert,
  Badge,
  Button,
  Select,
  SettingsSection,
  Skeleton,
} from "../ds/index.ts";
import { useLive } from "../events/useEventStream.ts";
import { errorText } from "./helpers.ts";
import {
  TRIGGER_LABELS,
  MQTT,
  mqttActionLabel,
  PROWLARR,
  triggerLabel,
  type IntegrationApp,
  type IntegrationRun,
  type IntegrationRunsPage,
} from "./thirdparty.ts";
import { logTime, RESULT_LABELS, RESULT_TONES } from "./notifLog.ts";

/**
 * The delivery history of the integrations: one row per attempt of an action,
 * what ran, for which job, when and how it answered. A failed run can be run
 * again.
 */
export function ThirdPartyRuns({ apps }: { apps: IntegrationApp[] }) {
  const live = useLive();
  const [f, setF] = useState({ integration: "", trigger: "", result: "" });
  const [page, setPage] = useState<IntegrationRunsPage | null>(null);
  const [rows, setRows] = useState<IntegrationRun[]>([]);
  const [next, setNext] = useState(0);
  const [open, setOpen] = useState<Set<number>>(new Set());
  const [error, setError] = useState("");
  const [note, setNote] = useState("");
  const [unavailable, setUnavailable] = useState(false);
  const [busy, setBusy] = useState(0);
  const seq = useRef(0);

  const load = useCallback(
    async (before?: number) => {
      const mine = ++seq.current;
      const q = new URLSearchParams();
      if (f.integration) q.set("integration", f.integration);
      if (f.trigger) q.set("trigger", f.trigger);
      if (f.result) q.set("result", f.result);
      if (before) q.set("before", String(before));
      try {
        const p = await api<IntegrationRunsPage>(
          `/api/v1/integrations/runs${q.size ? `?${q}` : ""}`,
        );
        if (mine !== seq.current) return;
        setPage(p);
        setRows((old) => (before ? [...old, ...p.runs] : p.runs));
        setNext(p.next ?? 0);
        setError("");
      } catch (e) {
        if (mine !== seq.current) return;
        if (e instanceof ApiError && (e.status === 404 || e.status === 501))
          setUnavailable(true);
        else setError(errorText(e));
      }
    },
    [f],
  );
  useEffect(() => {
    void load();
  }, [load, live.refetchTick, live.stream.integrationsTick]);

  async function rerun(id: number) {
    setBusy(id);
    setNote("");
    try {
      await api(`/api/v1/integrations/runs/${id}/rerun`, { method: "POST" });
      setNote(t("settings.thirdPartyRuns.queued"));
      window.setTimeout(() => void load(), 600);
    } catch (e) {
      setError(errorText(e));
    } finally {
      setBusy(0);
    }
  }

  const toggle = (id: number) =>
    setOpen((o) => {
      const n = new Set(o);
      if (n.has(id)) n.delete(id);
      else n.add(id);
      return n;
    });
  const appName = (kind: string) =>
    apps.find((a) => a.kind === kind)?.label ?? kind;
  const actionName = (r: IntegrationRun) =>
    r.kind === MQTT
      ? mqttActionLabel(r.action)
      : r.kind === PROWLARR && r.action === "sync"
        ? t("settings.prowlarr.action.sync")
        : (apps
            .find((a) => a.kind === r.kind)
            ?.actions.find((a) => a.key === r.action)?.label ??
          (r.action === "status"
            ? t("settings.thirdPartyRuns.connectionTest")
            : r.action));

  if (unavailable) return null;
  return (
    <div id="integration-runs" className="gz-notifications">
      <SettingsSection
        title={t("settings.thirdPartyRuns.title")}
        description={t("settings.thirdPartyRuns.description")}
        footerNote={t("settings.thirdPartyRuns.footerNote")}
      >
        <div className="gz-nlog__filters">
          <Select
            label={t("settings.thirdPartyRuns.filter.integration")}
            value={f.integration}
            options={[
              {
                value: "",
                label: t("settings.thirdPartyRuns.filter.allIntegrations"),
              },
              ...(page?.integrations ?? []).map((w) => ({
                value: w.id,
                label: w.name,
              })),
            ]}
            onChange={(e) => setF({ ...f, integration: e.target.value })}
          />
          <Select
            label={t("settings.thirdPartyRuns.filter.trigger")}
            value={f.trigger}
            options={[
              {
                value: "",
                label: t("settings.thirdPartyRuns.filter.allTriggers"),
              },
              ...Object.entries(TRIGGER_LABELS).map(([value, label]) => ({
                value,
                label,
              })),
            ]}
            onChange={(e) => setF({ ...f, trigger: e.target.value })}
          />
          <Select
            label={t("settings.thirdPartyRuns.filter.result")}
            value={f.result}
            options={[
              {
                value: "",
                label: t("settings.thirdPartyRuns.filter.allResults"),
              },
              ...(["ok", "failed", "retrying", "skipped"] as const).map(
                (r) => ({ value: r, label: RESULT_LABELS[r] }),
              ),
            ]}
            onChange={(e) => setF({ ...f, result: e.target.value })}
          />
        </div>
        {error && (
          <Alert tone="bad" title={t("settings.thirdPartyRuns.title")}>
            {error}
          </Alert>
        )}
        {note && <Alert tone="good" title={note} />}
        {!page && !error && <Skeleton height={80} />}
        {page && rows.length === 0 && (
          <p className="hint">
            {f.integration || f.trigger || f.result
              ? t("settings.thirdPartyRuns.empty.filtered")
              : t("settings.thirdPartyRuns.empty.none")}
          </p>
        )}
        {rows.length > 0 && (
          <div className="gz-set-box__scroll">
            <table className="az-table gz-t gz-set-table">
              <caption className="sr-only">
                {t("settings.thirdPartyRuns.caption")}
              </caption>
              <thead>
                <tr>
                  <th scope="col">{t("settings.thirdPartyRuns.col.when")}</th>
                  <th scope="col">{t("settings.thirdPartyRuns.col.app")}</th>
                  <th scope="col">
                    {t("settings.thirdPartyRuns.col.trigger")}
                  </th>
                  <th scope="col">{t("settings.thirdPartyRuns.col.action")}</th>
                  <th scope="col">
                    {t("settings.thirdPartyRuns.col.request")}
                  </th>
                  <th scope="col">{t("settings.thirdPartyRuns.col.result")}</th>
                  <th scope="col" className="gz-right">
                    {t("settings.thirdPartyRuns.col.took")}
                  </th>
                  <th scope="col">
                    {t("settings.thirdPartyRuns.col.attempt")}
                  </th>
                  <th scope="col">
                    <span className="sr-only">
                      {t("settings.thirdPartyRuns.col.actions")}
                    </span>
                  </th>
                </tr>
              </thead>
              <tbody>
                {rows.map((d) => (
                  <Fragment key={d.id}>
                    <tr>
                      <td>
                        <span className="gz-mono">{logTime(d.at)}</span>
                      </td>
                      <td>
                        {d.integration_name}
                        <small>{appName(d.kind)}</small>
                      </td>
                      <td>{triggerLabel(d.trigger)}</td>
                      <td>
                        {actionName(d)}
                        {d.job_name && <small>{d.job_name}</small>}
                      </td>
                      <td>
                        <span className="gz-mono gz-hook-resp">
                          {d.http_method} {d.target}
                        </span>
                        {d.signed && (
                          <Badge tone="neutral">
                            {t("settings.thirdPartyRuns.signed")}
                          </Badge>
                        )}
                      </td>
                      <td>
                        <Badge tone={RESULT_TONES[d.status]}>
                          {RESULT_LABELS[d.status]}
                        </Badge>{" "}
                        <span className="gz-mono">{d.response_code || ""}</span>
                      </td>
                      <td className="gz-right">
                        <span className="gz-mono">{d.duration_ms} ms</span>
                      </td>
                      <td>{d.attempt}</td>
                      <td className="gz-right">
                        <Button
                          variant="ghost"
                          size="sm"
                          aria-expanded={open.has(d.id)}
                          aria-label={t("settings.thirdPartyRuns.detailsAria", {
                            time: logTime(d.at),
                          })}
                          onClick={() => toggle(d.id)}
                        >
                          {t("settings.thirdPartyRuns.details")}
                        </Button>
                        {(d.status === "failed" || d.status === "skipped") &&
                          d.trigger !== "test" &&
                          d.kind !== MQTT &&
                          d.kind !== PROWLARR && (
                            <Button
                              variant="secondary"
                              size="sm"
                              icon="rotate-cw"
                              disabled={busy === d.id}
                              aria-label={t(
                                "settings.thirdPartyRuns.rerunAria",
                                {
                                  name: d.integration_name,
                                },
                              )}
                              onClick={() => void rerun(d.id)}
                            >
                              {t("settings.thirdPartyRuns.rerun")}
                            </Button>
                          )}
                      </td>
                    </tr>
                    {open.has(d.id) && (
                      <tr>
                        <td colSpan={9}>
                          <dl className="gz-nlog__detail">
                            <dt>{t("settings.thirdPartyRuns.requestBody")}</dt>
                            <dd>
                              <pre>
                                {d.request || t("settings.thirdPartyRuns.none")}
                              </pre>
                            </dd>
                            <dt>{t("settings.thirdPartyRuns.response")}</dt>
                            <dd>
                              <pre>
                                {[
                                  d.reason,
                                  d.response_code
                                    ? `HTTP ${d.response_code}`
                                    : "",
                                  d.error,
                                  d.response_body,
                                ]
                                  .filter(Boolean)
                                  .join("\n") ||
                                  t("settings.thirdPartyRuns.none")}
                              </pre>
                            </dd>
                          </dl>
                        </td>
                      </tr>
                    )}
                  </Fragment>
                ))}
              </tbody>
            </table>
          </div>
        )}
        {next > 0 && (
          <Button variant="secondary" size="sm" onClick={() => void load(next)}>
            {t("settings.thirdPartyRuns.loadMore")}
          </Button>
        )}
      </SettingsSection>
    </div>
  );
}
