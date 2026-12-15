import { t } from "../i18n/index.ts";
import { useCallback, useEffect, useState } from "react";
import { api, ApiError } from "../api/client.ts";
import { Badge, Button, IconButton, Modal, Switch } from "../ds/index.ts";
import { formatClock } from "../format.ts";
import { Box, LoadState, type Push } from "./common.tsx";
import { errorText } from "./helpers.ts";
import { ThirdPartyEditor } from "./ThirdPartyEditor.tsx";
import { ThirdPartyRuns } from "./ThirdPartyRuns.tsx";
import {
  appOf,
  appSummary,
  blankIntegration,
  MQTT,
  PROWLARR,
  GROUPS,
  groupLabel,
  rulesSummary,
  type Integration,
  type IntegrationApp,
  type IntegrationList,
  type IntegrationTestResult,
} from "./thirdparty.ts";

function LastBadge({ i }: { i: Integration }) {
  const l = i.last;
  if (!l)
    return <span className="hint">{t("settings.thirdPartyCard.never")}</span>;
  const at = formatClock(l.at);
  if (i.kind === MQTT)
    return l.status === "ok" ? (
      <Badge tone="good">{t("settings.mqtt.connectedAt", { at })}</Badge>
    ) : (
      <Badge tone="bad">{t("settings.mqtt.lostAt", { at })}</Badge>
    );
  if (i.kind === PROWLARR)
    return l.status === "ok" ? (
      <Badge tone="good">{t("settings.prowlarr.okAt", { at })}</Badge>
    ) : (
      <span title={l.error}>
        <Badge tone="bad">{t("settings.prowlarr.failedAt", { at })}</Badge>
      </span>
    );
  const code = l.code ? String(l.code) : t("settings.thirdPartyCard.error");
  if (l.status === "ok") return <Badge tone="good">{`${code} · ${at}`}</Badge>;
  if (l.status === "retrying")
    return (
      <Badge tone="bad">
        {t("settings.thirdPartyCard.retrying", { code, at })}
      </Badge>
    );
  return (
    <Badge tone="bad">
      {t("settings.thirdPartyCard.failed", { code, at })}
    </Badge>
  );
}

/** The address an integration talks to, for the line under its name. */
function address(i: Integration): string {
  return i.custom?.url ?? i.fields["url"] ?? "";
}

/** The add dialog: every app, grouped, with what it does in a line. */
function AddDialog({
  apps,
  onPick,
  onClose,
}: {
  apps: IntegrationApp[];
  onPick: (a: IntegrationApp) => void;
  onClose: () => void;
}) {
  return (
    <Modal
      title={t("settings.thirdPartyCard.add.title")}
      description={t("settings.thirdPartyCard.add.description")}
      onClose={onClose}
      width={560}
      actions={
        <>
          <span className="gz-grow" />
          <Button variant="secondary" size="sm" onClick={onClose}>
            {t("common.cancel")}
          </Button>
        </>
      }
    >
      {GROUPS.map((g) => {
        const inGroup = apps.filter((a) => a.group === g);
        if (inGroup.length === 0) return null;
        return (
          <section key={g} className="gz-int-group" aria-label={groupLabel(g)}>
            <h3 className="gz-int-group__title">{groupLabel(g)}</h3>
            <ul className="gz-int-group__list">
              {inGroup.map((a) => (
                <li key={a.kind}>
                  <button
                    type="button"
                    className="gz-int-pick"
                    onClick={() => onPick(a)}
                  >
                    <span className="gz-int-pick__name">{a.label}</span>
                    <span className="hint">{appSummary(a)}</span>
                  </button>
                </li>
              ))}
            </ul>
          </section>
        );
      })}
    </Modal>
  );
}

/**
 * The 3rd-party integrations: connections to the apps around gonzbd and the
 * actions they run when a job is added, completes or fails. The custom webhook
 * is one kind of them.
 */
export function ThirdPartyCard({ push }: { push: Push }) {
  const [list, setList] = useState<IntegrationList | null>(null);
  const [error, setError] = useState("");
  const [unavailable, setUnavailable] = useState(false);
  const [adding, setAdding] = useState(false);
  const [editing, setEditing] = useState<Integration | null>(null);
  const [testing, setTesting] = useState("");

  const load = useCallback(() => {
    api<IntegrationList>("/api/v1/integrations").then(
      (r) => {
        setList(r);
        setError("");
      },
      (e: unknown) => {
        if (e instanceof ApiError && (e.status === 404 || e.status === 501))
          setUnavailable(true);
        else setError(errorText(e));
      },
    );
  }, []);
  useEffect(load, [load]);

  async function toggle(i: Integration, on: boolean) {
    try {
      await api(`/api/v1/integrations/${i.id}`, {
        method: "PUT",
        body: { ...i, last: undefined, id: undefined, enabled: on },
      });
      load();
    } catch (e) {
      push({
        tone: "bad",
        title: t("settings.thirdPartyCard.toggleFailed", { name: i.name }),
        body: errorText(e),
      });
    }
  }

  async function test(i: Integration) {
    if (!i.id) return;
    setTesting(i.id);
    try {
      const r = await api<IntegrationTestResult>(
        `/api/v1/integrations/${i.id}/test`,
        { method: "POST" },
      );
      push(
        r.ok
          ? {
              tone: "good",
              title: r.read
                ? r.info
                  ? t("settings.thirdPartyCard.test.reachableInfo", {
                      name: i.name,
                      info: r.info,
                    })
                  : t("settings.thirdPartyCard.test.reachable", {
                      name: i.name,
                    })
                : t("settings.thirdPartyCard.test.sent", { name: i.name }),
              body: t("settings.thirdPartyCard.test.body", {
                ms: String(r.run.duration_ms),
              }),
            }
          : {
              tone: "bad",
              title: t("settings.thirdPartyCard.test.failed", { name: i.name }),
              body: r.run.error ?? t("settings.thirdPartyCard.test.noAnswer"),
            },
      );
    } catch (e) {
      push({
        tone: "bad",
        title: t("settings.thirdPartyCard.test.error", { name: i.name }),
        body: errorText(e),
      });
    } finally {
      setTesting("");
      load();
    }
  }

  if (unavailable) return null;
  if (!list)
    return (
      <LoadState
        loading={!error}
        error={error}
        onRetry={load}
        what={t("settings.thirdPartyCard.what")}
      />
    );

  return (
    <>
      <Box
        title={t("settings.thirdPartyCard.title")}
        sub={t("settings.thirdPartyCard.sub")}
        actions={
          <Button size="sm" icon="plus" onClick={() => setAdding(true)}>
            {t("settings.thirdPartyCard.add")}
          </Button>
        }
      >
        {list.integrations.length === 0 ? (
          <p className="hint gz-set-box__empty">
            {t("settings.thirdPartyCard.empty")}
          </p>
        ) : (
          <div className="gz-set-box__scroll">
            <table
              className="az-table gz-t gz-set-table gz-set-fixed"
              style={{ width: "100%" }}
            >
              <caption className="sr-only">
                {t("settings.thirdPartyCard.caption")}
              </caption>
              <thead>
                <tr>
                  <th scope="col" style={{ width: "30%" }}>
                    {t("settings.thirdPartyCard.col.name")}
                  </th>
                  <th scope="col" style={{ width: "32%" }}>
                    {t("settings.thirdPartyCard.col.does")}
                  </th>
                  <th scope="col" style={{ width: "16%" }}>
                    {t("settings.thirdPartyCard.col.last")}
                  </th>
                  <th scope="col" style={{ width: "8%" }}>
                    {t("settings.thirdPartyCard.col.on")}
                  </th>
                  <th scope="col" className="gz-right" style={{ width: "14%" }}>
                    <span className="sr-only">
                      {t("settings.thirdPartyCard.col.actions")}
                    </span>
                  </th>
                </tr>
              </thead>
              <tbody>
                {list.integrations.map((i) => {
                  const app = appOf(list.apps, i.kind);
                  return (
                    <tr
                      key={i.id}
                      className="az-table__row--click"
                      onClick={() => setEditing(i)}
                    >
                      <td>
                        <span className="az-table__primary">{i.name}</span>
                        <small>
                          <Badge tone="neutral">{app.label}</Badge>{" "}
                          <span
                            className="gz-mono gz-set-url"
                            title={address(i)}
                          >
                            {address(i)}
                          </span>
                        </small>
                      </td>
                      <td>
                        <span className="gz-set-events">
                          {rulesSummary(app, i.rules, i.fields)}
                          {i.categories.length > 0
                            ? `: ${i.categories.join(", ")}`
                            : ""}
                        </span>
                      </td>
                      <td>
                        <LastBadge i={i} />
                      </td>
                      <td onClick={(e) => e.stopPropagation()}>
                        <Switch
                          aria-label={t("settings.thirdPartyCard.enableAria", {
                            name: i.name,
                          })}
                          checked={i.enabled}
                          onChange={(e) => void toggle(i, e.target.checked)}
                        />
                      </td>
                      <td
                        className="gz-right"
                        onClick={(e) => e.stopPropagation()}
                      >
                        <span style={{ display: "inline-flex" }}>
                          <IconButton
                            icon="plug-zap"
                            label={t("settings.thirdPartyCard.testAria", {
                              name: i.name,
                            })}
                            disabled={testing === i.id}
                            onClick={() => void test(i)}
                          />
                          <IconButton
                            icon="sliders-horizontal"
                            label={t("settings.thirdPartyCard.editAria", {
                              name: i.name,
                            })}
                            onClick={() => setEditing(i)}
                          />
                        </span>
                      </td>
                    </tr>
                  );
                })}
              </tbody>
            </table>
          </div>
        )}
      </Box>
      <ThirdPartyRuns apps={list.apps} />
      {adding && (
        <AddDialog
          apps={list.apps}
          onClose={() => setAdding(false)}
          onPick={(a) => {
            setAdding(false);
            setEditing(blankIntegration(a));
          }}
        />
      )}
      {editing && (
        <ThirdPartyEditor
          key={editing.id ?? "new"}
          initial={editing}
          list={list}
          push={push}
          onClose={() => setEditing(null)}
          onSaved={() => {
            setEditing(null);
            load();
          }}
          onDeleted={() => {
            setEditing(null);
            load();
          }}
        />
      )}
    </>
  );
}
