import { useCallback, useEffect, useState } from "react";
import { api, ApiError } from "../api/client.ts";
import { IconButton, SettingsRow, Switch } from "../ds/index.ts";
import { t } from "../i18n/index.ts";
import type { Push } from "./common.tsx";
import { errorText } from "./helpers.ts";
import { useReadOnly } from "./IntegrationsPane.tsx";
import { KEY_SCOPES, type KeysState } from "./keys.tsx";

/** What GET /api/v1/settings/qbittorrent returns (GONZBD-231). It has no sign-in of its own (GONZBD-290). */
export interface QbitSettings {
  enabled: boolean;
  /** The base URL the API is served below: the "URL base" a client is given, "" for none. */
  path: string;
  version: string;
  webapi_version: string;
}

const PATH = "/api/v1/settings/qbittorrent";

/**
 * The qBittorrent-compatible API (GONZBD-231) as rows of the API access section: the switch, the
 * address to enter in Sonarr, Radarr or Prowlarr, and how to sign in. The API has no credentials of its
 * own: any user name, and an API key (main or per-app) as the password (GONZBD-290). `keys` is the
 * section's key state, so the copy button is the one of the main key above.
 */
export function QbitRows({ push, keys }: { push: Push; keys: KeysState }) {
  const viewer = useReadOnly();
  const [s, setS] = useState<QbitSettings | null>(null);
  const [hidden, setHidden] = useState(false);
  const [busy, setBusy] = useState(false);

  const load = useCallback(async () => {
    try {
      setS(await api<QbitSettings>(PATH));
    } catch (e) {
      if (
        e instanceof ApiError &&
        (e.status === 403 || e.status === 404 || e.status === 501)
      )
        setHidden(true);
      else
        push({
          tone: "bad",
          title: t("settings.qbit.loadFailed"),
          body: errorText(e),
        });
    }
  }, [push]);
  useEffect(() => {
    void load();
  }, [load]);

  async function setEnabled(enabled: boolean) {
    setBusy(true);
    try {
      setS(await api<QbitSettings>(PATH, { method: "PUT", body: { enabled } }));
      push({
        tone: "good",
        title: enabled ? t("settings.qbit.on") : t("settings.qbit.off"),
      });
    } catch (e) {
      push({
        tone: "bad",
        title: t("settings.qbit.saveFailed"),
        body: errorText(e),
      });
    } finally {
      setBusy(false);
    }
  }

  if (hidden) return null;
  const off = !s || busy || viewer;
  const { hostname, port, protocol } = window.location;
  const shownPort = port || (protocol === "https:" ? "443" : "80");
  return (
    <>
      <SettingsRow
        label={t("settings.qbit.enable")}
        description={t("settings.qbit.enable.hint")}
      >
        <Switch
          aria-label={t("settings.qbit.enable")}
          checked={!!s?.enabled}
          disabled={off}
          onChange={(e) => void setEnabled(e.target.checked)}
        />
      </SettingsRow>
      {s?.enabled && (
        <>
          <SettingsRow
            label={t("settings.qbit.address")}
            description={t("settings.qbit.address.hint")}
          >
            <dl className="gz-set-mono" data-testid="qbit-address">
              <dt>{t("settings.qbit.host")}</dt>
              <dd data-testid="qbit-host">{hostname}</dd>
              <dt>{t("settings.qbit.port")}</dt>
              <dd data-testid="qbit-port">{shownPort}</dd>
              <dt>{t("settings.qbit.urlBase")}</dt>
              <dd data-testid="qbit-base">
                {s.path || t("settings.qbit.urlBase.empty")}
              </dd>
            </dl>
          </SettingsRow>
          <SettingsRow
            label={t("settings.qbit.credentials")}
            description={t("settings.qbit.keys")}
          >
            {!viewer && (
              <IconButton
                icon="copy"
                label={t("settings.keys.copy", {
                  name: KEY_SCOPES.main.label,
                })}
                onClick={() => void keys.copy("main")}
              />
            )}
          </SettingsRow>
        </>
      )}
    </>
  );
}
