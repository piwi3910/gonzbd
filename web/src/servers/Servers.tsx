import { useCallback, useEffect, useMemo, useRef, useState } from "react";
import { api } from "../api/client.ts";
import type { Account, ServerEntry, TestResult } from "../api/types.ts";
import { Alert, Button, EmptyState, Modal, Skeleton } from "../ds/index.ts";
import { useLive } from "../events/useEventStream.ts";
import { navigate } from "../router.ts";
import { PageHead } from "../shell/PageHead.tsx";
import { AccountsCard } from "./AccountsCard.tsx";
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
  e instanceof Error ? e.message : "Something went wrong";

type Deleting =
  | { kind: "server"; server: ServerEntry }
  | { kind: "account"; account: Account };

export function Servers() {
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
      setError(`Could not delete ${s.name || s.host}: ${message(e)}`);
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
      setError(`Could not delete the account ${a.name}: ${message(e)}`);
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
      setError(`Could not change ${s.name || s.host}: ${message(e)}`);
    }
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
    ? `${servers.length} ${servers.length === 1 ? "server" : "servers"} · ${allowedConnections(servers, accounts)} connections allowed · tuner ${tunerOn ? "on" : "off"} · missing articles retry on fallback servers by priority`
    : undefined;

  return (
    <>
      <PageHead
        eyebrow="Sources"
        title="Servers"
        sub={sub}
        actions={
          <>
            <Button
              variant="secondary"
              size="sm"
              icon="folder-input"
              onClick={() => navigate("import")}
            >
              Import from SABnzbd
            </Button>
            <Button
              variant="secondary"
              size="sm"
              icon="plug"
              disabled={servers.length === 0}
              onClick={() => servers.forEach((s) => void test(s))}
            >
              Test all
            </Button>
            <Button size="sm" icon="plus" onClick={startAdd}>
              Add server
            </Button>
          </>
        }
      />
      {error && (
        <Alert tone="bad" title="Something went wrong">
          {error}
        </Alert>
      )}

      <div className="gz-srvlayout">
        <div className="gz-srvmain">
          {!loaded ? (
            <div
              className="gz-srvgrid"
              role="status"
              aria-label="Loading servers"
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
                title="No servers yet"
                description="Add your Usenet provider to start downloading."
                action={
                  <Button size="sm" icon="plus" onClick={startAdd}>
                    Add server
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

      {deleting && (
        <Modal
          title={
            deleting.kind === "server"
              ? "Delete this server?"
              : "Delete this account?"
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
                Cancel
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
                  ? "Delete server"
                  : "Delete account"}
              </Button>
            </>
          }
        >
          {deleting.kind === "server" ? (
            <p>
              <strong>{deleting.server.name || deleting.server.host}</strong>{" "}
              will be removed. Jobs already downloaded are not affected.
            </p>
          ) : (
            <p>
              The account <strong>{deleting.account.name}</strong> is removed.
              Its servers stay and each uses its own connection limit.
            </p>
          )}
        </Modal>
      )}
    </>
  );
}
