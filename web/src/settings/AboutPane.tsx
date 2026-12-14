import { t } from "../i18n/index.ts";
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
    return (
      <span className="gz-set-update">{t("settings.aboutPane.checkOff")}</span>
    );
  if (!u.checked_at)
    return (
      <span className="gz-set-update">
        {t("settings.aboutPane.notChecked")}
        <small>{t("settings.aboutPane.firstCheck")}</small>
      </span>
    );
  return (
    <span className="gz-set-update">
      {u.newer ? (
        <strong>
          {t("settings.aboutPane.available", { latest: u.latest ?? "" })}
        </strong>
      ) : u.latest ? (
        <span>{t("settings.aboutPane.upToDate", { version })}</span>
      ) : (
        <span>{t("settings.aboutPane.noInfo")}</span>
      )}
      {u.newer && u.url && (
        <a href={u.url} target="_blank" rel="noopener noreferrer">
          {t("settings.aboutPane.releaseNotes")}
        </a>
      )}
      <small>
        {u.ok
          ? t("settings.aboutPane.lastChecked", {
              when: formatDate(u.checked_at),
            })
          : t("settings.aboutPane.lastCheckedFailed", {
              when: formatDate(u.checked_at),
            })}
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
        what={t("settings.aboutPane.what")}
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
        title: enabled
          ? t("settings.aboutPane.checkOn")
          : t("settings.aboutPane.checkTurnedOff"),
      });
    } catch (e) {
      push({
        tone: "bad",
        title: t("common.couldNotSave"),
        body: errorText(e),
      });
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
          title={t("settings.aboutPane.alertTitle", {
            latest: data.updates.latest ?? "",
          })}
        >
          {t("settings.aboutPane.alertBody", { version: data.version })}
        </Alert>
      )}
      <SettingsSection
        title={t("settings.aboutPane.version.title")}
        description={t("settings.aboutPane.version.description")}
      >
        <SettingsRow label={t("settings.aboutPane.version.title")}>
          <span className="gz-set-mono">{data.version}</span>
        </SettingsRow>
        <SettingsRow label={t("settings.aboutPane.commit")}>
          <span className="gz-set-mono">{dash(data.commit)}</span>
        </SettingsRow>
        <SettingsRow label={t("settings.aboutPane.buildDate")}>
          <span className="gz-set-mono">{dash(data.build_date)}</span>
        </SettingsRow>
        <SettingsRow label={t("settings.aboutPane.goVersion")}>
          <span className="gz-set-mono">{data.go_version}</span>
        </SettingsRow>
        <SettingsRow label={t("settings.aboutPane.platform")}>
          <span className="gz-set-mono">
            {data.os}/{data.arch}
          </span>
        </SettingsRow>
      </SettingsSection>
      <SettingsSection
        title={t("settings.aboutPane.updates.title")}
        description={t("settings.aboutPane.updates.description")}
      >
        <SettingsRow
          label={t("settings.aboutPane.check")}
          description={t("settings.aboutPane.check.hint")}
        >
          <Switch
            aria-label={t("settings.aboutPane.check")}
            checked={data.updates.enabled}
            disabled={busy}
            onChange={(e) => void toggle(e.target.checked)}
          />
        </SettingsRow>
        <SettingsRow label={t("settings.aboutPane.latest")}>
          <Found u={data.updates} version={data.version} />
        </SettingsRow>
      </SettingsSection>
    </>
  );
}
