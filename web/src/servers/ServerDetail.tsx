import { useMemo, useRef, useState } from "react";
import { api } from "../api/client.ts";
import type { ServerEntry, TestResult } from "../api/types.ts";
import { Alert, Button, Modal } from "../ds/index.ts";
import { t } from "../i18n/index.ts";
import { EndpointTunerCard } from "./EndpointTunerCard.tsx";
import { ProviderHoursCard } from "./ProviderHours.tsx";
import { ServerCard, type TestState } from "./ServerCard.tsx";
import { ServerForm } from "./ServerForm.tsx";
import { TunerCard } from "./TunerCard.tsx";
import { useForecasts, useServerSeries } from "./useServerExtras.ts";
import { errorMessage, useServerList } from "./useServerList.ts";
import { useServerStats } from "./useServerStats.ts";
import { useServerTuning } from "./useServerTuning.ts";
import "../queue/queue.css";
import "./servers.css";

/**
 * Everything the Usenet page kept for one server, in the pane of the Sources page: the card with its
 * live figures, test, switch and delete; the editor; adaptive tuning with its log and undo; the hours
 * of the day; the tuning of the endpoints. `server` is the id of a saved server, or null for a new one.
 */
export function ServerDetail({
  id,
  onChanged,
  onGone,
  onOpen,
}: {
  id: string | null;
  /** Called after a save, a switch or a test, so the list shows the new state. */
  onChanged: () => void;
  /** Called when the server was deleted, or the add form was left or saved. */
  onGone: () => void;
  /** Called when the hours editor picks another server. */
  onOpen: (id: string) => void;
}) {
  const data = useServerList();
  const { servers, accounts } = data;
  const server = id ? servers.find((s) => s.id === id) : undefined;
  const ids = useMemo(() => (id ? [id] : []), [id]);
  const stats = useServerStats(ids);
  const { tuning, apply } = useServerTuning(ids);
  const series = useServerSeries(ids);
  const forecasts = useForecasts(servers.filter((s) => s.id === id));
  const [editing, setEditing] = useState(id === null);
  const [deleting, setDeleting] = useState(false);
  const [test, setTest] = useState<TestState>();
  const [error, setError] = useState("");
  const tuner = useRef<HTMLDivElement>(null);

  const changed = () => {
    void data.load();
    data.reloadAccounts();
    onChanged();
  };

  async function runTest(s: ServerEntry) {
    setTest("pending");
    try {
      const r = await api<TestResult>(
        `/api/v1/servers/${encodeURIComponent(s.id ?? "")}/test`,
        { method: "POST" },
      );
      setTest(r);
    } catch (e) {
      setTest(errorMessage(e));
    }
    onChanged();
  }

  async function toggle(s: ServerEntry, enabled: boolean) {
    try {
      await api(`/api/v1/servers/${encodeURIComponent(s.id ?? "")}`, {
        method: "PUT",
        body: { ...s, enabled },
      });
      setError("");
    } catch (e) {
      setError(
        t("servers.page.error.change", {
          name: s.name || s.host,
          error: errorMessage(e),
        }),
      );
    }
    changed();
  }

  async function remove(s: ServerEntry) {
    setDeleting(false);
    try {
      await api(`/api/v1/servers/${encodeURIComponent(s.id ?? "")}`, {
        method: "DELETE",
      });
      data.reloadAccounts();
      onGone();
    } catch (e) {
      setError(
        t("servers.page.error.delete", {
          name: s.name || s.host,
          error: errorMessage(e),
        }),
      );
    }
  }

  async function setEndpointTuning(s: ServerEntry, on: boolean) {
    await api(`/api/v1/servers/${encodeURIComponent(s.id ?? "")}`, {
      method: "PUT",
      body: { ...s, endpoint_tuning: on },
    });
    changed();
  }

  if (id === null)
    return (
      <ServerForm
        key="new"
        server={null}
        accounts={accounts}
        focusTick={1}
        onCancel={() => onGone()}
        onSaved={() => {
          data.reloadAccounts();
          onChanged();
          onGone();
        }}
      />
    );
  if (!server) return null;
  const sid = server.id ?? "";
  return (
    <div className="gz2-src-stack" data-testid="server-detail">
      {error && (
        <Alert tone="bad" title={t("common.somethingWentWrong")}>
          {error}
        </Alert>
      )}
      <ServerCard
        server={server}
        index={0}
        stats={stats[sid]}
        tuning={tuning[sid]}
        series={series[sid]}
        forecast={forecasts[sid]}
        test={test}
        onTest={() => void runTest(server)}
        onEdit={() => setEditing((e) => !e)}
        onTuningLog={() =>
          tuner.current?.scrollIntoView?.({
            block: "nearest",
            behavior: "smooth",
          })
        }
        onToggle={(on) => void toggle(server, on)}
        onDelete={() => setDeleting(true)}
      />
      {editing && (
        <ServerForm
          key={sid}
          server={server}
          accounts={accounts}
          focusTick={1}
          onCancel={() => setEditing(false)}
          onSaved={() => {
            setEditing(false);
            changed();
          }}
        />
      )}
      <div ref={tuner}>
        <TunerCard
          key={sid}
          server={server}
          tuning={tuning[sid]}
          onChange={apply}
        />
      </div>
      <ProviderHoursCard
        key={`hours-${sid}`}
        server={server}
        servers={servers}
        onSelect={onOpen}
      />
      {(server.endpoints?.length ?? 0) > 1 && (
        <EndpointTunerCard
          key={`ep-${sid}`}
          server={server}
          onLock={(on) => setEndpointTuning(server, on)}
          onChanged={changed}
        />
      )}
      {deleting && (
        <Modal
          title={t("servers.page.delete.server.title")}
          width={420}
          onClose={() => setDeleting(false)}
          actions={
            <>
              <Button
                variant="secondary"
                size="sm"
                onClick={() => setDeleting(false)}
              >
                {t("common.cancel")}
              </Button>
              <Button
                variant="danger"
                size="sm"
                icon="trash-2"
                onClick={() => void remove(server)}
              >
                {t("servers.page.delete.server.confirm")}
              </Button>
            </>
          }
        >
          <p>
            <strong>{server.name || server.host}</strong>{" "}
            {t("servers.page.delete.server.body")}
          </p>
        </Modal>
      )}
    </div>
  );
}
