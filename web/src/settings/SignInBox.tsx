import { t } from "../i18n/index.ts";
import { useState } from "react";
import { api, type SessionState } from "../api/client.ts";
import {
  Badge,
  Button,
  Icon,
  Select,
  SettingsRow,
  SettingsSection,
  Switch,
} from "../ds/index.ts";
import type { PasskeyInfo } from "../auth/webauthn.ts";
import type { Push } from "./common.tsx";
import { errorText } from "./helpers.ts";
import { useLoad } from "./hooks.ts";
import {
  AddPasskey,
  ChangePassword,
  DisableTotp,
  EnrolTotp,
  RemovePasskey,
} from "./SignInDialogs.tsx";
import { ago, changedLabel, type SessionRow } from "./users.ts";

type Dialog = "passkey" | "password" | "enrol" | "disable" | "remove" | null;

const idleOptions = () => [
  { value: "1d", label: t("settings.signInBox.idle.1d") },
  { value: "7d", label: t("settings.signInBox.idle.7d") },
  { value: "30d", label: t("settings.signInBox.idle.30d") },
  { value: "never", label: t("settings.signInBox.idle.never") },
];

const isPhone = (device: string) => /iphone|ipad|android|mobile/i.test(device);

/** Your sign-in: passkeys, password, two-factor and where you are signed in. */
export function SignInBox({
  me,
  reloadMe,
  push,
}: {
  me: SessionState | null;
  reloadMe: () => void;
  push: Push;
}) {
  const keys = useLoad<{ passkeys: PasskeyInfo[] }>("/api/v1/auth/passkeys");
  const sessions = useLoad<{ sessions: SessionRow[] }>("/api/v1/sessions");
  const idle = useLoad<{ idleTimeout: string }>("/api/v1/auth/idle-timeout");
  const [dialog, setDialog] = useState<Dialog>(null);
  const [removing, setRemoving] = useState<PasskeyInfo | null>(null);
  const passkeys = keys.data?.passkeys ?? [];
  const available = me?.passkeysAvailable !== false;

  const close = () => setDialog(null);

  async function setIdle(value: string) {
    try {
      await api("/api/v1/auth/idle-timeout", {
        method: "PUT",
        body: { idleTimeout: value },
      });
      push({ tone: "good", title: t("settings.signInBox.idleSaved") });
    } catch (e) {
      push({
        tone: "bad",
        title: t("settings.signInBox.idleFailed"),
        body: errorText(e),
      });
    }
    idle.reload();
  }

  async function signOut(s: SessionRow) {
    try {
      await api(`/api/v1/sessions/${encodeURIComponent(s.id)}`, {
        method: "DELETE",
      });
      push({
        tone: "good",
        title: t("settings.signInBox.signedOut", { device: s.device }),
      });
      sessions.reload();
    } catch (e) {
      push({
        tone: "bad",
        title: t("settings.signInBox.signOutFailed"),
        body: errorText(e),
      });
    }
  }

  return (
    <>
      <SettingsSection
        title={t("settings.signInBox.title")}
        description={t("settings.signInBox.description")}
      >
        <SettingsRow
          label={t("settings.signInBox.passkeys")}
          description={
            keys.error ? (
              <span className="gz-set-err">{keys.error}</span>
            ) : passkeys.length === 0 ? (
              available ? (
                t("settings.signInBox.noPasskeys")
              ) : (
                t("settings.signInBox.needPublicUrl")
              )
            ) : (
              <span className="gz-set-chips">
                {passkeys.map((p) => (
                  <span key={p.id} className="gz-chip">
                    {p.name}
                    <button
                      type="button"
                      className="gz-chip__x"
                      aria-label={t("settings.signInBox.removePasskey", {
                        name: p.name,
                      })}
                      title={t("settings.signInBox.removePasskey", {
                        name: p.name,
                      })}
                      onClick={() => {
                        setRemoving(p);
                        setDialog("remove");
                      }}
                    >
                      <Icon name="x" size={11} />
                    </button>
                  </span>
                ))}
              </span>
            )
          }
        >
          <Button
            variant="secondary"
            size="sm"
            icon="key-round"
            disabled={!available}
            onClick={() => setDialog("passkey")}
          >
            {t("settings.signInBox.addPasskey")}
          </Button>
        </SettingsRow>
        <SettingsRow
          label={t("settings.signInBox.password")}
          description={t("settings.signInBox.passwordHint", {
            changed: changedLabel(me?.passwordChangedAt),
          })}
        >
          <Button
            variant="secondary"
            size="sm"
            onClick={() => setDialog("password")}
          >
            {t("settings.signInBox.change")}
          </Button>
        </SettingsRow>
        <SettingsRow
          label={t("settings.signInBox.twoFactor")}
          description={t("settings.signInBox.twoFactorHint")}
        >
          <Switch
            aria-label={t("settings.signInBox.twoFactor.aria")}
            checked={me?.totp === true}
            onChange={(e) => setDialog(e.target.checked ? "enrol" : "disable")}
          />
        </SettingsRow>
        <SettingsRow label={t("settings.signInBox.idleLabel")}>
          <div className="gz-set-w gz-set-w--140">
            <Select
              size="sm"
              aria-label={t("settings.signInBox.idle.aria")}
              options={idleOptions()}
              value={idle.data?.idleTimeout ?? "1d"}
              disabled={
                me?.role === "viewer" ||
                me?.role === "user" ||
                idle.data === null
              }
              onChange={(e) => void setIdle(e.target.value)}
            />
          </div>
        </SettingsRow>

        <div style={{ paddingTop: 6 }}>
          <span className="az-eyebrow">
            {t("settings.signInBox.activeSessions")}
          </span>
          {sessions.error && <p className="gz-set-err">{sessions.error}</p>}
          <ul
            className="gz-set-sessions"
            aria-label={t("settings.signInBox.activeSessions")}
          >
            {(sessions.data?.sessions ?? []).map((s) => (
              <li key={s.id} className="gz-row">
                <span className="gz-set-session">
                  <Icon
                    name={isPhone(s.device) ? "smartphone" : "monitor"}
                    size={18}
                  />
                  <span>
                    <b>{s.device}</b>
                    <small>
                      {[
                        s.ip,
                        s.current
                          ? t("settings.signInBox.thisSession")
                          : ago(s.lastSeenAt),
                      ]
                        .filter(Boolean)
                        .join(" · ")}
                    </small>
                  </span>
                </span>
                {s.current ? (
                  <Badge tone="good">{t("settings.signInBox.current")}</Badge>
                ) : (
                  <Button
                    variant="ghost"
                    size="sm"
                    icon="log-out"
                    aria-label={t("settings.signInBox.signOutAria", {
                      device: s.device,
                    })}
                    onClick={() => void signOut(s)}
                  >
                    {t("settings.signInBox.signOut")}
                  </Button>
                )}
              </li>
            ))}
          </ul>
        </div>
      </SettingsSection>

      {dialog === "passkey" && (
        <AddPasskey
          needCode={me?.totp === true}
          onClose={close}
          onDone={(name) => {
            close();
            push({
              tone: "good",
              title: t("settings.signInBox.passkeyAdded", { name }),
            });
            keys.reload();
            reloadMe();
          }}
        />
      )}
      {dialog === "remove" && removing && (
        <RemovePasskey
          passkey={removing}
          needCode={me?.totp === true}
          onClose={close}
          onDone={() => {
            close();
            push({
              tone: "good",
              title: t("settings.signInBox.passkeyRemoved", {
                name: removing.name,
              }),
            });
            keys.reload();
            reloadMe();
          }}
        />
      )}
      {dialog === "password" && (
        <ChangePassword
          onClose={close}
          onDone={() => {
            close();
            push({
              tone: "good",
              title: t("settings.signInBox.passwordChanged"),
            });
            reloadMe();
          }}
        />
      )}
      {dialog === "enrol" && (
        <EnrolTotp
          push={push}
          onClose={close}
          onDone={() => {
            close();
            reloadMe();
          }}
        />
      )}
      {dialog === "disable" && (
        <DisableTotp
          onClose={close}
          onDone={() => {
            close();
            push({ tone: "good", title: t("settings.signInBox.twoFactorOff") });
            reloadMe();
          }}
        />
      )}
    </>
  );
}
