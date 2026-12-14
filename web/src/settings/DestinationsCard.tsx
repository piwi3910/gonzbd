import { useEffect, useState } from "react";
import { api } from "../api/client.ts";
import { Alert, Badge, Button, IconButton, Modal } from "../ds/index.ts";
import { KIND, madeLabel, sizeLabel, type BackupItem } from "./backup.ts";
import { Box, LoadState, type Push } from "./common.tsx";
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
        title: "Backup downloaded",
        body: `${b.name} is in the backup list; check it and restore.`,
      });
      onFetched(it);
    } catch (e) {
      push({ tone: "bad", title: "Could not download", body: errorText(e) });
    } finally {
      setBusy("");
    }
  }

  return (
    <Modal
      title={`Backups on ${dest.name}`}
      description="Download one into the backup list, then restore it as usual."
      width={860}
      onClose={onClose}
      actions={
        <Button variant="secondary" onClick={onClose}>
          Close
        </Button>
      }
    >
      {error && (
        <Alert tone="bad" title="Could not list the backups there">
          {error}
        </Alert>
      )}
      {!error && !items && (
        <p className="gz-set-note" role="status">
          Connecting to {dest.name}…
        </p>
      )}
      {items && items.length === 0 && (
        <p className="gz-set-note">
          No gonzbd backups are stored on this destination yet.
        </p>
      )}
      {items && items.length > 0 && (
        <div
          className="gz-set-box__scroll"
          tabIndex={0}
          role="region"
          aria-label={`Backups on ${dest.name}, newest first`}
        >
          <table
            className="az-table gz-t gz-set-table gz-set-fixed"
            style={{ width: "100%" }}
          >
            <caption className="sr-only">
              Backups on {dest.name}, newest first
            </caption>
            <thead>
              <tr>
                <th scope="col" style={{ width: "38%" }}>
                  File
                </th>
                <th scope="col" style={{ width: "17%" }}>
                  Made
                </th>
                <th scope="col" className="gz-right" style={{ width: "10%" }}>
                  Size
                </th>
                <th scope="col" style={{ width: "17%" }}>
                  Kind
                </th>
                <th scope="col" className="gz-right" style={{ width: "18%" }}>
                  <span className="sr-only">Actions</span>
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
                        aria-label={`${b.local ? "Restore" : "Download"} ${b.name}`}
                        onClick={() => void fetchOne(b)}
                      >
                        {b.local ? "Restore" : "Download"}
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
        title: "Upload started",
        body: `The newest backup is being copied to ${d.name}.`,
      });
      window.setTimeout(reload, 4000);
    } catch (e) {
      push({ tone: "bad", title: "Could not upload", body: errorText(e) });
    }
  }

  async function remove() {
    const d = deleting;
    if (!d) return;
    try {
      await api(`/api/v1/backup-destinations/${d.id}`, { method: "DELETE" });
      push({ tone: "good", title: "Destination removed", body: d.name });
      reload();
    } catch (e) {
      push({ tone: "bad", title: "Could not remove", body: errorText(e) });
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
        title="Remote destinations"
        sub="Every backup is copied here after it is written, so a lost disk does not take the backups with it."
        actions={
          <Button size="sm" icon="plus" onClick={() => setEditing("new")}>
            Add destination
          </Button>
        }
      >
        {!list.data ? (
          <div style={{ padding: 18 }}>
            <LoadState
              loading={list.loading}
              error={list.error}
              onRetry={list.reload}
              what="the destinations"
            />
          </div>
        ) : list.data.destinations.length === 0 ? (
          <p className="gz-set-note" style={{ padding: "18px 22px" }}>
            No remote destinations. Add an SFTP, FTP, SMB, S3, WebDAV or mounted
            folder destination to keep copies off this server.
          </p>
        ) : (
          <div
            className="gz-set-box__scroll"
            tabIndex={0}
            role="region"
            aria-label="Remote destinations"
          >
            <table
              className="az-table gz-t gz-set-table gz-set-fixed"
              style={{ width: "100%" }}
            >
              <caption className="sr-only">Remote destinations</caption>
              <thead>
                <tr>
                  <th scope="col" style={{ width: "36%" }}>
                    Destination
                  </th>
                  <th scope="col" style={{ width: "13%" }}>
                    Type
                  </th>
                  <th scope="col" style={{ width: "33%" }}>
                    Last upload
                  </th>
                  <th scope="col" className="gz-right" style={{ width: "18%" }}>
                    <span className="sr-only">Actions</span>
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
                              <Badge tone="neutral">Off</Badge>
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
                            label={`Upload the newest backup to ${d.name}`}
                            onClick={() => void uploadNow(d)}
                          />
                          <IconButton
                            icon="history"
                            label={`Backups on ${d.name}`}
                            onClick={() => setBrowsing(d)}
                          />
                          <IconButton
                            icon="pencil"
                            label={`Edit ${d.name}`}
                            onClick={() => setEditing(d)}
                          />
                          <IconButton
                            icon="trash-2"
                            label={`Remove ${d.name}`}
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
          title={`Remove ${deleting.name}?`}
          onClose={() => setDeleting(null)}
          actions={
            <>
              <Button variant="ghost" onClick={() => setDeleting(null)}>
                Cancel
              </Button>
              <Button
                variant="danger"
                icon="trash-2"
                onClick={() => void remove()}
              >
                Remove destination
              </Button>
            </>
          }
        >
          gonzbd stops copying backups there. The backups already stored on the
          destination are not deleted.
        </Modal>
      )}
    </>
  );
}
