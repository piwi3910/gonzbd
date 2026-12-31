import { t } from "../i18n/index.ts";
import { useEffect, useState } from "react";
import { api } from "../api/client.ts";
import { Alert, Badge, Button, IconButton, Modal } from "../ds/index.ts";
import { KIND, madeLabel, sizeLabel, type BackupItem } from "./backup.ts";
import { LoadState, type Push } from "./common.tsx";
import { V2Box as Box } from "./V2Box.tsx";
import { DestinationEditor } from "./DestinationEditor.tsx";
import {
  kindLabel,
  lastText,
  retentionText,
  type DestList,
  type Destination,
  type RemoteBackup,
} from "./destinations.ts";
import { errorText } from "./helpers.ts";
import { useLoad } from "./hooks.ts";

/** The backups on one destination, to download one and restore it. */
function RemoteBackups({
  dest,
  onClose,
  onFetched,
  push,
}: {
  dest: Destination;
  onClose: () => void;
  onFetched: (b: BackupItem) => void;
  push: Push;
}) {
  const [items, setItems] = useState<RemoteBackup[] | null>(null);
  const [error, setError] = useState("");
  const [busy, setBusy] = useState("");
  useEffect(() => {
    let off = false;
    api<{ backups: RemoteBackup[] }>(
      `/api/v1/backup-destinations/${dest.id}/backups`,
    ).then(
      (r) => !off && setItems(r.backups),
      (e: unknown) => !off && setError(errorText(e)),
    );
    return () => {
      off = true;
    };
  }, [dest.id]);

  async function fetchOne(b: RemoteBackup) {
    setBusy(b.name);
    try {
      const it = await api<BackupItem>(
        `/api/v1/backup-destinations/${dest.id}/backups/${encodeURIComponent(b.name)}/fetch`,
        { method: "POST" },
      );
      push({
        tone: "good",
        title: t("settings.destinationsCard.fetched"),
        body: t("settings.destinationsCard.fetchedBody", { name: b.name }),
      });
      onFetched(it);
    } catch (e) {
      push({
        tone: "bad",
        title: t("settings.destinationsCard.couldNotDownload"),
        body: errorText(e),
      });
    } finally {
      setBusy("");
    }
  }

  return (
    <Modal
      title={t("settings.destinationsCard.remote.title", { name: dest.name })}
      description={t("settings.destinationsCard.remote.description")}
      width={860}
      onClose={onClose}
      actions={
        <Button variant="secondary" onClick={onClose}>
          {t("common.close")}
        </Button>
      }
    >
      {error && (
        <Alert tone="bad" title={t("settings.destinationsCard.couldNotList")}>
          {error}
        </Alert>
      )}
      {!error && !items && (
        <p className="gz-set-note" role="status">
          {t("settings.destinationsCard.connecting", { name: dest.name })}
        </p>
      )}
      {items && items.length === 0 && (
        <p className="gz-set-note">
          {t("settings.destinationsCard.noneStored")}
        </p>
      )}
      {items && items.length > 0 && (
        <div
          className="gz-set-box__scroll"
          tabIndex={0}
          role="region"
          aria-label={t("settings.destinationsCard.remote.newestFirst", {
            name: dest.name,
          })}
        >
          <table
            className="az-table gz-t gz-set-table gz-set-fixed"
            style={{ width: "100%" }}
          >
            <caption className="sr-only">
              {t("settings.destinationsCard.remote.newestFirst", {
                name: dest.name,
              })}
            </caption>
            <thead>
              <tr>
                <th scope="col" style={{ width: "38%" }}>
                  {t("settings.destinationsCard.col.file")}
                </th>
                <th scope="col" style={{ width: "17%" }}>
                  {t("settings.destinationsCard.col.made")}
                </th>
                <th scope="col" className="gz-right" style={{ width: "10%" }}>
                  {t("settings.destinationsCard.col.size")}
                </th>
                <th scope="col" style={{ width: "17%" }}>
                  {t("settings.destinationsCard.col.kind")}
                </th>
                <th scope="col" className="gz-right" style={{ width: "18%" }}>
                  <span className="sr-only">
                    {t("settings.destinationsCard.col.actions")}
                  </span>
                </th>
              </tr>
            </thead>
            <tbody>
              {items.map((b) => {
                const k = KIND[b.kind] ?? { label: b.kind, tone: "neutral" };
                return (
                  <tr key={b.name}>
                    <td>
                      <span className="gz-mono" style={{ fontSize: 12 }}>
                        {b.name}
                      </span>
                    </td>
                    <td>
                      <span className="gz-mono" style={{ fontSize: 12 }}>
                        {madeLabel(b.created_at)}
                      </span>
                    </td>
                    <td className="gz-right">
                      <span className="gz-mono" style={{ fontSize: 12 }}>
                        {sizeLabel(b.size)}
                      </span>
                    </td>
                    <td>
                      <Badge tone={k.tone}>{k.label}</Badge>
                    </td>
                    <td className="gz-right">
                      <Button
                        size="sm"
                        variant="secondary"
                        icon="cloud-download"
                        disabled={busy !== ""}
                        aria-label={
                          b.local
                            ? t("settings.destinationsCard.restoreFile", {
                                name: b.name,
                              })
                            : t("settings.destinationsCard.downloadFile", {
                                name: b.name,
                              })
                        }
                        onClick={() => void fetchOne(b)}
                      >
                        {b.local
                          ? t("settings.destinationsCard.restore")
                          : t("settings.destinationsCard.download")}
                      </Button>
                    </td>
                  </tr>
                );
              })}
            </tbody>
          </table>
        </div>
      )}
    </Modal>
  );
}

/** Remote destinations: where every backup is copied to after it is written. */
export function DestinationsCard({
  push,
  tick,
  onFetched,
}: {
  push: Push;
  tick: number;
  /** A backup was downloaded from a destination; the restore dialog opens on it. */
  onFetched: (b: BackupItem) => void;
}) {
  const list = useLoad<DestList>("/api/v1/backup-destinations");
  const [editing, setEditing] = useState<Destination | "new" | null>(null);
  const [browsing, setBrowsing] = useState<Destination | null>(null);
  const [deleting, setDeleting] = useState<Destination | null>(null);
  const reload = list.reload;
  useEffect(() => {
    if (tick > 0) reload();
  }, [tick, reload]);

  async function uploadNow(d: Destination) {
    try {
      await api(`/api/v1/backup-destinations/${d.id}/upload`, {
        method: "POST",
      });
      push({
        tone: "good",
        title: t("settings.destinationsCard.uploadStarted"),
        body: t("settings.destinationsCard.uploadStartedBody", {
          name: d.name,
        }),
      });
      window.setTimeout(reload, 4000);
    } catch (e) {
      push({
        tone: "bad",
        title: t("settings.destinationsCard.couldNotUpload"),
        body: errorText(e),
      });
    }
  }

  async function remove() {
    const d = deleting;
    if (!d) return;
    try {
      await api(`/api/v1/backup-destinations/${d.id}`, { method: "DELETE" });
      push({
        tone: "good",
        title: t("settings.destinationsCard.removed"),
        body: d.name,
      });
      reload();
    } catch (e) {
      push({
        tone: "bad",
        title: t("settings.destinationsCard.couldNotRemove"),
        body: errorText(e),
      });
    } finally {
      setDeleting(null);
    }
  }

  if (editing)
    return (
      <DestinationEditor
        dest={editing === "new" ? null : editing}
        push={push}
        onClose={() => setEditing(null)}
        onSaved={() => {
          setEditing(null);
          reload();
        }}
      />
    );

  return (
    <>
      <Box
        title={t("settings.destinationsCard.title")}
        sub={t("settings.destinationsCard.sub")}
        actions={
          <Button size="sm" icon="plus" onClick={() => setEditing("new")}>
            {t("settings.destinationsCard.add")}
          </Button>
        }
      >
        {!list.data ? (
          <div style={{ padding: 18 }}>
            <LoadState
              loading={list.loading}
              error={list.error}
              onRetry={list.reload}
              what={t("settings.destinationsCard.what")}
            />
          </div>
        ) : list.data.destinations.length === 0 ? (
          <p className="gz-set-note" style={{ padding: "18px 22px" }}>
            {t("settings.destinationsCard.empty")}
          </p>
        ) : (
          <div
            className="gz-set-box__scroll"
            tabIndex={0}
            role="region"
            aria-label={t("settings.destinationsCard.title")}
          >
            <table
              className="az-table gz-t gz-set-table gz-set-fixed"
              style={{ width: "100%" }}
            >
              <caption className="sr-only">
                {t("settings.destinationsCard.title")}
              </caption>
              <thead>
                <tr>
                  <th scope="col" style={{ width: "36%" }}>
                    {t("settings.destinationsCard.col.destination")}
                  </th>
                  <th scope="col" style={{ width: "13%" }}>
                    {t("settings.destinationsCard.col.type")}
                  </th>
                  <th scope="col" style={{ width: "33%" }}>
                    {t("settings.destinationsCard.col.lastUpload")}
                  </th>
                  <th scope="col" className="gz-right" style={{ width: "18%" }}>
                    <span className="sr-only">
                      {t("settings.destinationsCard.col.actions")}
                    </span>
                  </th>
                </tr>
              </thead>
              <tbody>
                {list.data.destinations.map((d) => {
                  const last = lastText(d.last);
                  return (
                    <tr key={d.id}>
                      <td>
                        <div style={{ color: "var(--az-text)" }}>
                          {d.name}
                          {!d.enabled && (
                            <>
                              {" "}
                              <Badge tone="neutral">
                                {t("settings.destinationsCard.off")}
                              </Badge>
                            </>
                          )}
                        </div>
                        <span className="gz-mono gz-dest-loc">
                          {d.location}
                        </span>
                        <span className="gz-dest-loc">{retentionText(d)}</span>
                      </td>
                      <td>
                        <Badge tone="info">{kindLabel(d.kind)}</Badge>
                      </td>
                      <td>
                        <Badge tone={last.tone}>{last.text}</Badge>{" "}
                        {d.last.at && (
                          <span className="gz-mono" style={{ fontSize: 12 }}>
                            {madeLabel(d.last.at)}
                          </span>
                        )}
                        {d.last.status === "ok" && d.last.file && (
                          <div className="gz-set-note gz-dest-loc">
                            {d.last.file}
                          </div>
                        )}
                        {d.last.status === "failed" && d.last.error && (
                          <div className="gz-set-err">{d.last.error}</div>
                        )}
                      </td>
                      <td className="gz-right">
                        <span className="gz-set-btnrow">
                          <IconButton
                            icon="cloud-upload"
                            label={t("settings.destinationsCard.uploadNewest", {
                              name: d.name,
                            })}
                            onClick={() => void uploadNow(d)}
                          />
                          <IconButton
                            icon="history"
                            label={t("settings.destinationsCard.backupsOn", {
                              name: d.name,
                            })}
                            onClick={() => setBrowsing(d)}
                          />
                          <IconButton
                            icon="pencil"
                            label={t("settings.destinationsCard.edit", {
                              name: d.name,
                            })}
                            onClick={() => setEditing(d)}
                          />
                          <IconButton
                            icon="trash-2"
                            label={t("settings.destinationsCard.remove", {
                              name: d.name,
                            })}
                            onClick={() => setDeleting(d)}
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

      {browsing && (
        <RemoteBackups
          dest={browsing}
          push={push}
          onClose={() => setBrowsing(null)}
          onFetched={(b) => {
            setBrowsing(null);
            onFetched(b);
          }}
        />
      )}

      {deleting && (
        <Modal
          title={t("settings.destinationsCard.removeTitle", {
            name: deleting.name,
          })}
          onClose={() => setDeleting(null)}
          actions={
            <>
              <Button variant="ghost" onClick={() => setDeleting(null)}>
                {t("common.cancel")}
              </Button>
              <Button
                variant="danger"
                icon="trash-2"
                onClick={() => void remove()}
              >
                {t("settings.destinationsCard.removeButton")}
              </Button>
            </>
          }
        >
          {t("settings.destinationsCard.removeBody")}
        </Modal>
      )}
    </>
  );
}
