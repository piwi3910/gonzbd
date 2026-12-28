import {
  useCallback,
  useEffect,
  useMemo,
  useRef,
  useState,
  type ReactNode,
} from "react";
import { api } from "../api/client.ts";
import type { Account, ServerEntry, TestResult } from "../api/types.ts";
import { Alert, Button, EmptyState, Modal, Skeleton } from "../ds/index.ts";
import { useLive } from "../events/useEventStream.ts";
import { t } from "../i18n/index.ts";
import { navigate } from "../router.ts";
import { PageHead } from "../shell/PageHead.tsx";
import { RankingCard } from "../forecast/RankingCard.tsx";
import { ServerVolumeCard } from "../dashboard/ServerVolume.tsx";
import { AccountsCard } from "./AccountsCard.tsx";
import { EndpointTunerCard } from "./EndpointTunerCard.tsx";
import { ProviderHoursCard } from "./ProviderHours.tsx";
import { ServerCard, type TestState } from "./ServerCard.tsx";
import { allowedConnections } from "./model.ts";
import { ServerForm } from "./ServerForm.tsx";
import { TunerCard } from "./TunerCard.tsx";
import {
  useAccounts,
  useForecasts,
  useServerSeries,
} from "./useServerExtras.ts";
import { useServerStats } from "./useServerStats.ts";
import { useServerTuning } from "./useServerTuning.ts";
import "../queue/queue.css";
import "./servers.css";

const message = (e: unknown) =>
  e instanceof Error ? e.message : t("common.somethingWentWrong");

type Deleting =
  | { kind: "server"; server: ServerEntry }
  | { kind: "account"; account: Account };

/** The Usenet page: the servers, and below them what `children` adds (the indexers and the settings of Usenet). */
export function Servers({ children }: { children?: ReactNode }) {
  const live = useLive();
  const [servers, setServers] = useState<ServerEntry[]>([]);
  const [loaded, setLoaded] = useState(false);
  const [error, setError] = useState("");
  const [editing, setEditing] = useState<ServerEntry | null>(null);
  const [formKey, setFormKey] = useState(0);
  const [focusTick, setFocusTick] = useState(0);
  const [deleting, setDeleting] = useState<Deleting | null>(null);
  const [tests, setTests] = useState<Record<string, TestState>>({});
  const [tunerId, setTunerId] = useState("");
  const tuner = useRef<HTMLDivElement>(null);

  const load = useCallback(async () => {
    try {
      const list = await api<ServerEntry[]>("/api/v1/servers");
      setServers(Array.isArray(list) ? list : []);
      setError("");
    } catch (e) {
      setError(message(e));
    } finally {
      setLoaded(true);
    }
  }, []);

  useEffect(() => {
    void load();
  }, [load, live.refetchTick]);

  const ids = useMemo(
    () => servers.map((s) => s.id ?? "").filter(Boolean),
    [servers],
  );
  const stats = useServerStats(ids);
  const { tuning, apply } = useServerTuning(ids);
  const series = useServerSeries(ids);
  const forecasts = useForecasts(servers);
  const { accounts, reload: reloadAccounts } = useAccounts();

  const selected =
    servers.find((s) => s.id === tunerId) ??
    servers.find((s) => s.role === "primary" && s.enabled) ??
    servers[0];

  async function remove(s: ServerEntry) {
    setDeleting(null);
    try {
      await api(`/api/v1/servers/${encodeURIComponent(s.id ?? "")}`, {
        method: "DELETE",
      });
      await load();
      reloadAccounts();
    } catch (e) {
      setError(
        t("servers.page.error.delete", {
          name: s.name || s.host,
          error: message(e),
        }),
      );
    }
  }

  async function removeAccount(a: Account) {
    setDeleting(null);
    try {
      await api(`/api/v1/accounts/${encodeURIComponent(a.id ?? "")}`, {
        method: "DELETE",
      });
      await load();
      reloadAccounts();
    } catch (e) {
      setError(
        t("servers.page.error.deleteAccount", {
          name: a.name,
          error: message(e),
        }),
      );
    }
  }

  async function toggle(s: ServerEntry, enabled: boolean) {
    // Optimistic: the switch moves at once and snaps back if the save fails.
    setServers((l) => l.map((x) => (x.id === s.id ? { ...x, enabled } : x)));
    try {
      await api(`/api/v1/servers/${encodeURIComponent(s.id ?? "")}`, {
        method: "PUT",
        body: { ...s, enabled },
      });
    } catch (e) {
      setError(
        t("servers.page.error.change", {
          name: s.name || s.host,
          error: message(e),
        }),
      );
    }
    await load();
  }

  /** The server's "Let tuning reorder the addresses" switch; the form's other fields stay as they are. */
  async function setEndpointTuning(s: ServerEntry, on: boolean) {
    await api(`/api/v1/servers/${encodeURIComponent(s.id ?? "")}`, {
      method: "PUT",
      body: { ...s, endpoint_tuning: on },
    });
    await load();
  }

  async function test(s: ServerEntry) {
    const id = s.id ?? "";
    setTests((t) => ({ ...t, [id]: "pending" }));
    try {
      const r = await api<TestResult>(
        `/api/v1/servers/${encodeURIComponent(id)}/test`,
        { method: "POST" },
      );
      setTests((t) => ({ ...t, [id]: r }));
    } catch (e) {
      setTests((t) => ({ ...t, [id]: message(e) }));
    }
  }

  function startAdd() {
    setEditing(null);
    setFormKey((k) => k + 1);
    setFocusTick((t) => t + 1);
  }

  function startEdit(s: ServerEntry) {
    setEditing(s);
    setFocusTick((t) => t + 1);
  }

  function formDone() {
    setEditing(null);
    setFormKey((k) => k + 1);
  }

  function showTuning(s: ServerEntry) {
    setTunerId(s.id ?? "");
    setTimeout(
      () =>
        tuner.current?.scrollIntoView?.({
          block: "nearest",
          behavior: "smooth",
        }),
      0,
    );
  }

  const tunerOn = ids.some((id) => tuning[id]);
  const sub = loaded
    ? t("servers.page.sub", {
        servers: servers.length,
        conns: allowedConnections(servers, accounts),
        tuner: tunerOn ? "on" : "off",
      })
    : undefined;

  return (
    <>
      <PageHead
        eyebrow={t("servers.page.eyebrow")}
        title={t("app.route.usenet")}
        sub={sub}
        actions={
          <>
            <Button
              variant="secondary"
              size="sm"
              icon="folder-input"
              onClick={() => navigate("import")}
            >
              {t("servers.page.import")}
            </Button>
            <Button
              variant="secondary"
              size="sm"
              icon="plug"
              disabled={servers.length === 0}
              onClick={() => servers.forEach((s) => void test(s))}
            >
              {t("servers.page.testAll")}
            </Button>
            <Button size="sm" icon="plus" onClick={startAdd}>
              {t("servers.page.add")}
            </Button>
          </>
        }
      />
      {error && (
        <Alert tone="bad" title={t("common.somethingWentWrong")}>
          {error}
        </Alert>
      )}

      <div className="gz-srvlayout">
        <div className="gz-srvmain">
          {!loaded ? (
            <div
              className="gz-srvgrid"
              role="status"
              aria-label={t("servers.page.loading")}
            >
              {[0, 1].map((i) => (
                <div key={i} className="az-card gz-srv">
                  <Skeleton lines={5} />
                </div>
              ))}
            </div>
          ) : servers.length === 0 ? (
            <section className="az-card gz-panel">
              <EmptyState
                icon="server"
                title={t("servers.page.empty.title")}
                description={t("servers.page.empty.description")}
                action={
                  <Button size="sm" icon="plus" onClick={startAdd}>
                    {t("servers.page.add")}
                  </Button>
                }
              />
            </section>
          ) : (
            <div className="gz-srvgrid">
              {servers.map((s, i) => (
                <ServerCard
                  key={s.id}
                  server={s}
                  index={i}
                  stats={stats[s.id ?? ""]}
                  tuning={tuning[s.id ?? ""]}
                  series={series[s.id ?? ""]}
                  forecast={forecasts[s.id ?? ""]}
                  test={tests[s.id ?? ""]}
                  onTest={() => void test(s)}
                  onEdit={() => startEdit(s)}
                  onTuningLog={() => showTuning(s)}
                  onToggle={(on) => void toggle(s, on)}
                  onDelete={() => setDeleting({ kind: "server", server: s })}
                />
              ))}
            </div>
          )}

          {loaded && servers.length > 0 && (
            <>
              <AccountsCard
                accounts={accounts}
                servers={servers}
                onChanged={() => {
                  reloadAccounts();
                  void load();
                }}
                onDelete={(a) => setDeleting({ kind: "account", account: a })}
              />
              <ServerVolumeCard />
              <RankingCard />
              <div ref={tuner}>
                {selected && (
                  <TunerCard
                    key={selected.id}
                    server={selected}
                    tuning={tuning[selected.id ?? ""]}
                    onChange={apply}
                  />
                )}
              </div>
              {selected && (
                <ProviderHoursCard
                  key={`hours-${selected.id}`}
                  server={selected}
                  servers={servers}
                  onSelect={setTunerId}
                />
              )}
              {selected && (selected.endpoints?.length ?? 0) > 1 && (
                <EndpointTunerCard
                  key={`ep-${selected.id}`}
                  server={selected}
                  onLock={(on) => setEndpointTuning(selected, on)}
                  onChanged={() => void load()}
                />
              )}
            </>
          )}
        </div>
        <div className="gz-srvside">
          <ServerForm
            key={editing?.id ?? `new-${formKey}`}
            server={editing}
            accounts={accounts}
            focusTick={focusTick}
            onCancel={formDone}
            onSaved={() => {
              formDone();
              reloadAccounts();
              void load();
            }}
          />
        </div>
      </div>

      {children}

      {deleting && (
        <Modal
          title={
            deleting.kind === "server"
              ? t("servers.page.delete.server.title")
              : t("servers.page.delete.account.title")
          }
          width={420}
          onClose={() => setDeleting(null)}
          actions={
            <>
              <Button
                variant="secondary"
                size="sm"
                onClick={() => setDeleting(null)}
              >
                {t("common.cancel")}
              </Button>
              <Button
                variant="danger"
                size="sm"
                icon="trash-2"
                onClick={() =>
                  void (deleting.kind === "server"
                    ? remove(deleting.server)
                    : removeAccount(deleting.account))
                }
              >
                {deleting.kind === "server"
                  ? t("servers.page.delete.server.confirm")
                  : t("servers.page.delete.account.confirm")}
              </Button>
            </>
          }
        >
          {deleting.kind === "server" ? (
            <p>
              <strong>{deleting.server.name || deleting.server.host}</strong>{" "}
              {t("servers.page.delete.server.body")}
            </p>
          ) : (
            <p>
              {t("servers.page.delete.account.bodyBefore")}{" "}
              <strong>{deleting.account.name}</strong>{" "}
              {t("servers.page.delete.account.bodyAfter")}
            </p>
          )}
        </Modal>
      )}
    </>
  );
}
