import { useState } from "react";
import { api } from "../api/client.ts";
import { Alert, SettingsRow, SettingsSection, Switch } from "../ds/index.ts";
import { formatDate } from "../format.ts";
import { LoadState, type Push } from "./common.tsx";
import { errorText } from "./helpers.ts";
import { useLoad } from "./hooks.ts";
import type { About, UpdateStatus } from "./instance.ts";
import "./instance.css";

const dash = (s: string) => s || "—";

/** What the update check found, in words. */
function Found({ u, version }: { u: UpdateStatus; version: string }) {
  if (!u.enabled)
    return <span className="gz-set-update">The check is off</span>;
  if (!u.checked_at)
    return (
      <span className="gz-set-update">
        Not checked yet
        <small>The first check runs shortly</small>
      </span>
    );
  return (
    <span className="gz-set-update">
      {u.newer ? (
        <strong>Version {u.latest} is available</strong>
      ) : u.latest ? (
        <span>You are up to date ({version})</span>
      ) : (
        <span>No release information yet</span>
      )}
      {u.newer && u.url && (
        <a href={u.url} target="_blank" rel="noopener noreferrer">
          Release notes
        </a>
      )}
      <small>
        Last checked {formatDate(u.checked_at)}
        {u.ok ? "" : "; the release server could not be reached"}
      </small>
    </span>
  );
}

/** Version and build, the opt-in update check and the licences. */
export function AboutPane({ push }: { push: Push }) {
  const a = useLoad<About>("/api/v1/about");
  const [busy, setBusy] = useState(false);
  const data = a.data;
  if (!data) {
    return (
      <LoadState
        loading={a.loading}
        error={a.error}
        onRetry={a.reload}
        what="the version details"
      />
    );
  }

  async function toggle(enabled: boolean) {
    setBusy(true);
    try {
      const updates = await api<UpdateStatus>("/api/v1/settings/updates", {
        method: "PUT",
        body: { enabled },
      });
      a.set({ ...data!, updates });
      push({
        tone: "good",
        title: enabled ? "Update check turned on" : "Update check turned off",
      });
    } catch (e) {
      push({ tone: "bad", title: "Could not save", body: errorText(e) });
    } finally {
      setBusy(false);
    }
  }

  return (
    <>
      {data.updates.newer && (
        <Alert
          tone="info"
          icon="download"
          title={`gonzbd ${data.updates.latest} is available`}
        >
          You are running {data.version}.
        </Alert>
      )}
      <SettingsSection title="Version" description="The build running now">
        <SettingsRow label="Version">
          <span className="gz-set-mono">{data.version}</span>
        </SettingsRow>
        <SettingsRow label="Commit">
          <span className="gz-set-mono">{dash(data.commit)}</span>
        </SettingsRow>
        <SettingsRow label="Build date">
          <span className="gz-set-mono">{dash(data.build_date)}</span>
        </SettingsRow>
        <SettingsRow label="Go version">
          <span className="gz-set-mono">{data.go_version}</span>
        </SettingsRow>
        <SettingsRow label="Platform">
          <span className="gz-set-mono">
            {data.os}/{data.arch}
          </span>
        </SettingsRow>
      </SettingsSection>
      <SettingsSection
        title="Updates"
        description="Find out when a new release is published"
      >
        <SettingsRow
          label="Check for new releases"
          description="Off by default. When on, gonzbd asks the project's GitHub releases once a day, through the outbound proxy if one is set. The request carries only gonzbd/<version>; nothing about you or this installation. Turn on the Update available event under Notifications to be told"
        >
          <Switch
            aria-label="Check for new releases"
            checked={data.updates.enabled}
            disabled={busy}
            onChange={(e) => void toggle(e.target.checked)}
          />
        </SettingsRow>
        <SettingsRow label="Latest release">
          <Found u={data.updates} version={data.version} />
        </SettingsRow>
      </SettingsSection>
      <SettingsSection
        title="Licences"
        description="Third-party components built into gonzbd"
      >
        {data.licences.map((l) => (
          <SettingsRow key={l.name} label={l.name} description={l.note}>
            <span className="gz-set-mono">{l.licence}</span>
          </SettingsRow>
        ))}
      </SettingsSection>
    </>
  );
}
