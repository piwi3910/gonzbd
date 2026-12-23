import { useCallback, useEffect, useState } from "react";
import { api, ApiError } from "../api/client.ts";
import {
  Button,
  Input,
  SettingsRow,
  SettingsSection,
  Switch,
} from "../ds/index.ts";
import { t } from "../i18n/index.ts";
import type { Push } from "./common.tsx";
import { errorText } from "./helpers.ts";
import { useReadOnly } from "./IntegrationsPane.tsx";

/** What GET /api/v1/settings/qbittorrent returns (GONZBD-231). */
export interface QbitSettings {
  enabled: boolean;
  username: string;
  /** A password is stored; it is never returned. */
  password_set: boolean;
  /** The base URL the API is served below: the "URL base" a client is given, "" for none. */
  path: string;
  version: string;
  webapi_version: string;
}

const PATH = "/api/v1/settings/qbittorrent";

/**
 * qBittorrent-compatible API: lets Sonarr, Radarr and Prowlarr use gonzbd as a qBittorrent download
 * client (GONZBD-231). On by default; it signs in with the user name and password set here, or with a
 * main or per-app API key as the password.
 */
export function QbitSection({ push }: { push: Push }) {
  const viewer = useReadOnly();
  const [s, setS] = useState<QbitSettings | null>(null);
  const [hidden, setHidden] = useState(false);
  const [busy, setBusy] = useState(false);
  const [username, setUsername] = useState("");
  const [password, setPassword] = useState("");

  const load = useCallback(async () => {
    try {
      const v = await api<QbitSettings>(PATH);
      setS(v);
      setUsername(v.username);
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

  async function put(body: object, ok: string) {
    setBusy(true);
    try {
      const v = await api<QbitSettings>(PATH, { method: "PUT", body });
      setS(v);
      setUsername(v.username);
      setPassword("");
      push({ tone: "good", title: ok });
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
    <SettingsSection
      title={t("settings.qbit.title")}
      description={t("settings.qbit.description")}
    >
      <SettingsRow
        label={t("settings.qbit.enable")}
        description={t("settings.qbit.enable.hint")}
      >
        <Switch
          aria-label={t("settings.qbit.enable")}
          checked={!!s?.enabled}
          disabled={off}
          onChange={(e) =>
            void put(
              { enabled: e.target.checked },
              e.target.checked ? t("settings.qbit.on") : t("settings.qbit.off"),
            )
          }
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
          <div
            className="gz-set-grid"
            role="form"
            aria-label={t("settings.qbit.credentials")}
          >
            <Input
              label={t("settings.qbit.username")}
              value={username}
              disabled={off}
              autoComplete="off"
              onChange={(e) => setUsername(e.target.value)}
            />
            <Input
              label={t("settings.qbit.password")}
              type="password"
              value={password}
              disabled={off}
              autoComplete="new-password"
              placeholder={
                s.password_set ? t("settings.qbit.password.stored") : undefined
              }
              hint={t("settings.qbit.password.hint")}
              onChange={(e) => setPassword(e.target.value)}
            />
          </div>
          <div className="gz-set-actions">
            <Button
              size="sm"
              icon="check"
              disabled={off}
              onClick={() =>
                void put(
                  {
                    username,
                    ...(password ? { password } : {}),
                  },
                  t("settings.qbit.saved"),
                )
              }
            >
              {t("settings.qbit.save")}
            </Button>
            {s.password_set && (
              <Button
                size="sm"
                variant="ghost"
                disabled={off}
                onClick={() =>
                  void put({ password: "" }, t("settings.qbit.removed"))
                }
              >
                {t("settings.qbit.removePassword")}
              </Button>
            )}
          </div>
          <p className="hint">{t("settings.qbit.keys")}</p>
        </>
      )}
    </SettingsSection>
  );
}
