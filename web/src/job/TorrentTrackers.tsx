import { useCallback, useEffect, useRef, useState } from "react";
import { api, ApiError } from "../api/client.ts";
import type { JobState, Tracker, TrackerList } from "../api/types.ts";
import { Badge, Button, Input, Modal } from "../ds/index.ts";
import { t } from "../i18n/index.ts";

/** A running torrent's trackers refresh at this pace; the list is cheap and the announces are slow. */
const POLL_MS = 5000;

const TONE = {
  working: "good",
  updating: "info",
  not_contacted: "neutral",
  error: "bad",
} as const;

/** The server's own explanation of a refusal, else the status text. */
const reason = (e: unknown) =>
  e instanceof ApiError
    ? e.detail || e.message
    : e instanceof Error
      ? e.message
      : t("common.somethingWentWrong");

/**
 * The trackers of a torrent job (GONZBD-249): their tier, status and the peers
 * the last announce returned, with add, edit, remove and re-announce. The
 * server redacts the addresses, so an edit asks for the whole new address.
 */
export function TorrentTrackers({
  jobId,
  state,
  notify,
}: {
  jobId: string;
  state: JobState;
  notify: (n: { tone: "good" | "bad"; title: string; body?: string }) => void;
}) {
  const base = `/api/v1/jobs/${encodeURIComponent(jobId)}/torrent`;
  const readOnly = state === "cancelled";
  const [list, setList] = useState<TrackerList | null>(null);
  const [failed, setFailed] = useState(false);
  const [busy, setBusy] = useState(false);
  const [url, setUrl] = useState("");
  const [addError, setAddError] = useState("");
  const [editing, setEditing] = useState<Tracker | null>(null);
  const [editUrl, setEditUrl] = useState("");
  const [editError, setEditError] = useState("");
  const [removing, setRemoving] = useState<Tracker | null>(null);
  const alive = useRef(true);
  useEffect(() => {
    alive.current = true;
    return () => {
      alive.current = false;
    };
  }, []);

  const load = useCallback(async () => {
    try {
      const l = await api<TrackerList>(`${base}/trackers`);
      if (!alive.current) return;
      setList(l);
      setFailed(false);
    } catch {
      if (alive.current) setFailed(true);
    }
  }, [base]);

  useEffect(() => {
    void load();
  }, [load, state]);
  const running = list?.running ?? false;
  useEffect(() => {
    if (!running) return;
    const timer = setInterval(() => void load(), POLL_MS);
    return () => clearInterval(timer);
  }, [running, load]);

  /** Sends one change; the answer is the new list. Returns false after showing why it failed. */
  async function send(
    path: string,
    method: string,
    body: unknown,
    onError: (e: unknown) => void,
  ): Promise<boolean> {
    setBusy(true);
    try {
      const l = await api<TrackerList>(`${base}${path}`, { method, body });
      if (alive.current) setList(l);
      return true;
    } catch (e) {
      onError(e);
      return false;
    } finally {
      if (alive.current) setBusy(false);
    }
  }

  async function add() {
    const value = url.trim();
    if (value === "") return;
    setAddError("");
    const ok = await send("/trackers", "POST", { url: value }, (e) =>
      setAddError(reason(e)),
    );
    if (ok && alive.current) setUrl("");
  }

  async function saveEdit() {
    if (!editing || editUrl.trim() === "") return;
    setEditError("");
    const ok = await send(
      `/trackers/${encodeURIComponent(editing.id)}`,
      "PATCH",
      { url: editUrl.trim() },
      (e) => setEditError(reason(e)),
    );
    if (ok && alive.current) setEditing(null);
  }

  async function confirmRemove() {
    if (!removing) return;
    const ok = await send(
      `/trackers/${encodeURIComponent(removing.id)}`,
      "DELETE",
      undefined,
      (e) =>
        notify({
          tone: "bad",
          title: t("job.torrent.trackers.removeFailed"),
          body: reason(e),
        }),
    );
    if (alive.current && ok) setRemoving(null);
  }

  async function reannounce() {
    await send("/reannounce", "POST", undefined, (e) =>
      notify({
        tone: "bad",
        title: t("job.torrent.trackers.reannounceFailed"),
        body: reason(e),
      }),
    );
  }

  const dash = "–";
  const trackers = list?.trackers ?? [];
  return (
    <div className="gz-trackers">
      <div className="gz-trackers__bar">
        <form
          className="gz-trackers__add"
          onSubmit={(e) => {
            e.preventDefault();
            void add();
          }}
        >
          <Input
            size="sm"
            label={t("job.torrent.trackers.url")}
            placeholder="udp://tracker.example.org:6969/announce"
            value={url}
            disabled={readOnly || busy}
            error={addError || undefined}
            onChange={(e) => setUrl(e.target.value)}
          />
          <Button
            size="sm"
            type="submit"
            icon="plus"
            disabled={readOnly || busy || url.trim() === ""}
          >
            {t("job.torrent.trackers.add")}
          </Button>
        </form>
        <Button
          size="sm"
          variant="secondary"
          icon="refresh-cw"
          disabled={readOnly || busy || !running}
          onClick={() => void reannounce()}
        >
          {t("job.torrent.trackers.reannounce")}
        </Button>
      </div>
      {list && !running && (
        <p className="gz-panel__sub gz-trackers__note">
          {t("job.torrent.trackers.notRunning")}
        </p>
      )}
      {failed && (
        <p className="gz-panel__sub gz-trackers__note" role="alert">
          {t("job.torrent.trackers.loadFailed")}
        </p>
      )}
      {list && trackers.length === 0 && (
        <p className="gz-panel__sub gz-trackers__note">
          {t("job.torrent.trackers.empty")}
        </p>
      )}
      {trackers.length > 0 && (
        <div className="gz-scroll">
          <table className="az-table gz-tt">
            <thead>
              <tr>
                <th scope="col">{t("job.torrent.trackers.tier")}</th>
                <th scope="col">{t("job.torrent.trackers.address")}</th>
                <th scope="col">{t("job.torrent.trackers.status")}</th>
                <th scope="col" className="gz-ft__size">
                  {t("job.torrent.trackers.peers")}
                </th>
                <th scope="col" className="gz-ft__size">
                  {t("job.torrent.trackers.seeds")}
                </th>
                <th scope="col" className="gz-ft__size">
                  {t("job.torrent.trackers.leeches")}
                </th>
                <th scope="col">{t("job.torrent.trackers.actions")}</th>
              </tr>
            </thead>
            <tbody>
              {trackers.map((tr) => (
                <tr key={tr.id}>
                  <td>{tr.tier}</td>
                  <td className="gz-ft__name">{tr.url}</td>
                  <td>
                    <span title={tr.message || undefined}>
                      <Badge tone={TONE[tr.status]}>
                        {/* i18n: job.torrent.trackers.status.* */}
                        {t(`job.torrent.trackers.status.${tr.status}`)}
                      </Badge>
                    </span>
                    {tr.status === "error" && tr.message && (
                      <div className="gz-panel__sub">{tr.message}</div>
                    )}
                  </td>
                  <td className="gz-ft__size">{tr.peers ?? dash}</td>
                  <td className="gz-ft__size">{tr.seeds ?? dash}</td>
                  <td className="gz-ft__size">{tr.leeches ?? dash}</td>
                  <td>
                    <div className="gz-trackers__row">
                      <Button
                        size="sm"
                        variant="ghost"
                        aria-label={t("job.torrent.trackers.editTracker", {
                          url: tr.url,
                        })}
                        disabled={readOnly || busy}
                        onClick={() => {
                          setEditing(tr);
                          setEditUrl("");
                          setEditError("");
                        }}
                      >
                        {t("common.edit")}
                      </Button>
                      <Button
                        size="sm"
                        variant="ghost"
                        aria-label={t("job.torrent.trackers.removeTracker", {
                          url: tr.url,
                        })}
                        disabled={readOnly || busy}
                        onClick={() => setRemoving(tr)}
                      >
                        {t("common.remove")}
                      </Button>
                    </div>
                  </td>
                </tr>
              ))}
            </tbody>
          </table>
        </div>
      )}
      <p className="gz-panel__sub gz-trackers__note">
        {t("job.torrent.trackers.hint")}
      </p>
      {editing && (
        <Modal
          title={t("job.torrent.trackers.editTitle")}
          description={t("job.torrent.trackers.editDescription", {
            url: editing.url,
          })}
          onClose={() => setEditing(null)}
          width={460}
          actions={
            <>
              <Button
                variant="secondary"
                size="sm"
                onClick={() => setEditing(null)}
              >
                {t("common.cancel")}
              </Button>
              <Button
                size="sm"
                disabled={busy || editUrl.trim() === ""}
                onClick={() => void saveEdit()}
              >
                {t("common.save")}
              </Button>
            </>
          }
        >
          <form
            onSubmit={(e) => {
              e.preventDefault();
              void saveEdit();
            }}
          >
            <Input
              label={t("job.torrent.trackers.newUrl")}
              value={editUrl}
              error={editError || undefined}
              onChange={(e) => setEditUrl(e.target.value)}
            />
          </form>
        </Modal>
      )}
      {removing && (
        <Modal
          title={t("job.torrent.trackers.removeTitle")}
          description={t("job.torrent.trackers.removeBody", {
            url: removing.url,
          })}
          onClose={() => setRemoving(null)}
          width={460}
          actions={
            <>
              <Button
                variant="secondary"
                size="sm"
                onClick={() => setRemoving(null)}
              >
                {t("common.cancel")}
              </Button>
              <Button
                variant="danger"
                size="sm"
                disabled={busy}
                onClick={() => void confirmRemove()}
              >
                {t("common.remove")}
              </Button>
            </>
          }
        />
      )}
    </div>
  );
}
