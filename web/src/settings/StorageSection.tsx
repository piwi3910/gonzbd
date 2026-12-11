import { useEffect, useState } from "react";
import { api, ApiError } from "../api/client.ts";
import { formatBytes } from "../format.ts";
import { errorText } from "./helpers.ts";
import { Section } from "./shared.tsx";

export interface StorageDir {
  role: "state" | "temp" | "incomplete" | "complete";
  path: string;
  min_free_bytes: number;
  free_bytes?: number;
  error?: string;
}

const ROLE: Record<string, { label: string; what: string }> = {
  state: { label: "State", what: "settings, queue and history database" },
  temp: { label: "Temporary", what: "scratch space for workers" },
  incomplete: { label: "Incomplete", what: "downloads in progress" },
  complete: { label: "Complete", what: "finished downloads" },
};

/** Read-only: the directories come from the container configuration. */
export function StorageSection() {
  const [dirs, setDirs] = useState<StorageDir[] | null>(null);
  const [error, setError] = useState("");
  const [missing, setMissing] = useState(false);

  useEffect(() => {
    api<{ dirs: StorageDir[] }>("/api/v1/storage").then(
      (r) => setDirs(r.dirs ?? []),
      (e: unknown) => {
        if (e instanceof ApiError && e.status === 404) setMissing(true);
        else setError(errorText(e));
      },
    );
  }, []);

  return (
    <Section id="storage" title="Storage">
      <p className="hint">
        These folders are set in the container configuration (environment
        variables or the config file), so they are shown here but cannot be
        changed from the browser. Map them to storage that Sonarr and Radarr can
        also read.
      </p>
      {error && (
        <p role="alert" className="error-banner">
          {error}
        </p>
      )}
      {missing && (
        <p className="empty">This server does not report its storage yet.</p>
      )}
      {!dirs && !error && !missing && <p role="status">Loading storage...</p>}
      {dirs && (
        <table className="settings-table">
          <caption className="sr-only">
            Configured folders and their free space
          </caption>
          <thead>
            <tr>
              <th scope="col">Folder</th>
              <th scope="col">Path</th>
              <th scope="col">Free space</th>
              <th scope="col">Minimum free</th>
            </tr>
          </thead>
          <tbody>
            {dirs.map((d) => {
              const low =
                d.free_bytes !== undefined &&
                d.min_free_bytes > 0 &&
                d.free_bytes < d.min_free_bytes;
              return (
                <tr key={d.role}>
                  <th scope="row">
                    {ROLE[d.role]?.label ?? d.role}
                    <span className="muted block">{ROLE[d.role]?.what}</span>
                  </th>
                  <td className="path">{d.path}</td>
                  <td>
                    {d.free_bytes !== undefined ? (
                      formatBytes(d.free_bytes)
                    ) : (
                      <span className="bad-text">{d.error}</span>
                    )}
                    {low && (
                      <span className="bad-text block">
                        Below the minimum: running downloads wait for space.
                      </span>
                    )}
                  </td>
                  <td>
                    {d.min_free_bytes > 0
                      ? formatBytes(d.min_free_bytes)
                      : "Not set"}
                  </td>
                </tr>
              );
            })}
          </tbody>
        </table>
      )}
    </Section>
  );
}
