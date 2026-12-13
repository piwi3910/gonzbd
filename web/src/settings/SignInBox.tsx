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

const IDLE = [
  { value: "1d", label: "1 day" },
  { value: "7d", label: "7 days" },
  { value: "30d", label: "30 days" },
  { value: "never", label: "Never" },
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
      push({ tone: "good", title: "Idle timeout saved" });
    } catch (e) {
      push({
        tone: "bad",
        title: "Could not save the idle timeout",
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
      push({ tone: "good", title: `Signed out ${s.device}` });
      sessions.reload();
    } catch (e) {
      push({
        tone: "bad",
        title: "Could not sign that session out",
        body: errorText(e),
      });
    }
  }

  return (
    <>
      <SettingsSection
        title="Your sign-in"
        description="Passkeys work with Touch ID, Windows Hello and phones"
      >
        <SettingsRow
          label="Passkeys"
          description={
            keys.error ? (
              <span className="gz-set-err">{keys.error}</span>
            ) : passkeys.length === 0 ? (
              available ? (
                "No passkeys yet"
              ) : (
                "Set GONZBD_PUBLIC_URL to turn passkeys on"
              )
            ) : (
              <span className="gz-set-chips">
                {passkeys.map((p) => (
                  <span key={p.id} className="gz-chip">
                    {p.name}
                    <button
                      type="button"
                      className="gz-chip__x"
                      aria-label={`Remove passkey ${p.name}`}
                      title={`Remove passkey ${p.name}`}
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
            Add passkey
          </Button>
        </SettingsRow>
        <SettingsRow
          label="Password"
          description={`${changedLabel(me?.passwordChangedAt)}; needed only without a passkey`}
        >
          <Button
            variant="secondary"
            size="sm"
            onClick={() => setDialog("password")}
          >
            Change
          </Button>
        </SettingsRow>
        <SettingsRow
          label="Two-factor code"
          description="Asked after a password, never after a passkey"
        >
          <Switch
            aria-label="Two-factor"
            checked={me?.totp === true}
            onChange={(e) => setDialog(e.target.checked ? "enrol" : "disable")}
          />
        </SettingsRow>
        <SettingsRow label="Sign out idle sessions after">
          <div className="gz-set-w gz-set-w--140">
            <Select
              size="sm"
              aria-label="Idle timeout"
              options={IDLE}
              value={idle.data?.idleTimeout ?? "1d"}
              disabled={me?.role === "viewer" || idle.data === null}
              onChange={(e) => void setIdle(e.target.value)}
            />
          </div>
        </SettingsRow>

        <div style={{ paddingTop: 6 }}>
          <span className="az-eyebrow">Active sessions</span>
          {sessions.error && <p className="gz-set-err">{sessions.error}</p>}
          <ul className="gz-set-sessions" aria-label="Active sessions">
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
                      {[s.ip, s.current ? "This session" : ago(s.lastSeenAt)]
                        .filter(Boolean)
                        .join(" · ")}
                    </small>
                  </span>
                </span>
                {s.current ? (
                  <Badge tone="good">Current</Badge>
                ) : (
                  <Button
                    variant="ghost"
                    size="sm"
                    icon="log-out"
                    aria-label={`Sign out ${s.device}`}
                    onClick={() => void signOut(s)}
                  >
                    Sign out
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
            push({ tone: "good", title: `The passkey ${name} was added` });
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
              title: `The passkey ${removing.name} was removed`,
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
            push({ tone: "good", title: "Your password was changed" });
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
            push({ tone: "good", title: "Two-factor is off" });
            reloadMe();
          }}
        />
      )}
    </>
  );
}
