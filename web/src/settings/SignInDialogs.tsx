import { t } from "../i18n/index.ts";
import { useState } from "react";
import { api } from "../api/client.ts";
import { isCancelled, passkeyRegister } from "../auth/webauthn.ts";
import { Button, Input, Modal } from "../ds/index.ts";
import { errorText } from "./helpers.ts";
import type { Push } from "./common.tsx";
import { copyText } from "../clipboard";

const Err = ({ text }: { text: string }) =>
  text ? (
    <p className="gz-set-err" role="alert">
      {text}
    </p>
  ) : null;

/** The current password, and the two-factor code when it is on: asked before anything that adds or removes a way to sign in. */
export function ReauthFields({
  password,
  setPassword,
  code,
  setCode,
  needCode,
}: {
  password: string;
  setPassword: (v: string) => void;
  code: string;
  setCode: (v: string) => void;
  needCode: boolean;
}) {
  return (
    <>
      <Input
        label={t("settings.signInDialogs.currentPassword")}
        type="password"
        autoComplete="current-password"
        value={password}
        onChange={(e) => setPassword(e.target.value)}
      />
      {needCode && (
        <Input
          label={t("settings.signInDialogs.twoFactorCode")}
          inputMode="numeric"
          autoComplete="one-time-code"
          maxLength={6}
          mono
          value={code}
          onChange={(e) => setCode(e.target.value.replace(/\D/g, ""))}
        />
      )}
    </>
  );
}

export const reauthBody = (
  password: string,
  code: string,
  needCode: boolean,
) => ({
  password,
  ...(needCode ? { totp: code.trim() } : {}),
});

export function AddPasskey({
  needCode,
  onClose,
  onDone,
}: {
  needCode: boolean;
  onClose: () => void;
  onDone: (name: string) => void;
}) {
  const [name, setName] = useState("");
  const [password, setPassword] = useState("");
  const [code, setCode] = useState("");
  const [error, setError] = useState("");
  const [busy, setBusy] = useState(false);

  async function create() {
    setBusy(true);
    setError("");
    try {
      onDone(
        (await passkeyRegister(name, reauthBody(password, code, needCode)))
          .name,
      );
    } catch (e) {
      if (!isCancelled(e)) setError(errorText(e));
      setBusy(false);
    }
  }

  return (
    <Modal
      title={t("settings.signInDialogs.addPasskey.title")}
      description={t("settings.signInDialogs.addPasskey.description")}
      onClose={onClose}
      width={440}
      actions={
        <>
          <Button variant="ghost" size="sm" onClick={onClose}>
            {t("common.cancel")}
          </Button>
          <Button
            size="sm"
            icon="key-round"
            disabled={busy || !password || (needCode && code.length < 6)}
            onClick={() => void create()}
          >
            {t("settings.signInDialogs.createPasskey")}
          </Button>
        </>
      }
    >
      <div className="gz-set-form">
        <Input
          label={t("settings.signInDialogs.name")}
          placeholder={t("settings.signInDialogs.name.placeholder")}
          hint={t("settings.signInDialogs.name.hint")}
          autoComplete="off"
          value={name}
          onChange={(e) => setName(e.target.value)}
        />
        <ReauthFields
          password={password}
          setPassword={setPassword}
          code={code}
          setCode={setCode}
          needCode={needCode}
        />
        <Err text={error} />
      </div>
    </Modal>
  );
}

/** Removes a passkey after the password (and two-factor code) is entered again. */
export function RemovePasskey({
  passkey,
  needCode,
  onClose,
  onDone,
}: {
  passkey: { id: string; name: string };
  needCode: boolean;
  onClose: () => void;
  onDone: () => void;
}) {
  const [password, setPassword] = useState("");
  const [code, setCode] = useState("");
  const [error, setError] = useState("");
  const [busy, setBusy] = useState(false);

  async function remove() {
    setBusy(true);
    setError("");
    try {
      await api(`/api/v1/auth/passkeys/${encodeURIComponent(passkey.id)}`, {
        method: "DELETE",
        body: reauthBody(password, code, needCode),
      });
      onDone();
    } catch (e) {
      setError(errorText(e));
      setBusy(false);
    }
  }

  return (
    <Modal
      title={t("settings.signInDialogs.removePasskey.title", {
        name: passkey.name,
      })}
      description={t("settings.signInDialogs.removePasskey.description")}
      onClose={onClose}
      width={440}
      actions={
        <>
          <Button variant="ghost" size="sm" onClick={onClose}>
            {t("common.cancel")}
          </Button>
          <Button
            variant="danger"
            size="sm"
            disabled={busy || !password || (needCode && code.length < 6)}
            onClick={() => void remove()}
          >
            {t("settings.signInDialogs.removePasskey")}
          </Button>
        </>
      }
    >
      <div className="gz-set-form">
        <ReauthFields
          password={password}
          setPassword={setPassword}
          code={code}
          setCode={setCode}
          needCode={needCode}
        />
        <Err text={error} />
      </div>
    </Modal>
  );
}

export function ChangePassword({
  onClose,
  onDone,
}: {
  onClose: () => void;
  onDone: () => void;
}) {
  const [current, setCurrent] = useState("");
  const [next, setNext] = useState("");
  const [confirm, setConfirm] = useState("");
  const [error, setError] = useState("");
  const [busy, setBusy] = useState(false);

  async function save() {
    if (next.length < 8)
      return setError(t("settings.signInDialogs.password.tooShort"));
    if (next !== confirm) {
      return setError(t("settings.signInDialogs.password.mismatch"));
    }
    setBusy(true);
    setError("");
    try {
      await api("/api/v1/auth/password", {
        method: "POST",
        body: { currentPassword: current, newPassword: next },
      });
      onDone();
    } catch (e) {
      setError(errorText(e));
      setBusy(false);
    }
  }

  return (
    <Modal
      title={t("settings.signInDialogs.changePassword")}
      onClose={onClose}
      width={440}
      actions={
        <>
          <Button variant="ghost" size="sm" onClick={onClose}>
            {t("common.cancel")}
          </Button>
          <Button size="sm" disabled={busy} onClick={() => void save()}>
            {t("settings.signInDialogs.changePassword")}
          </Button>
        </>
      }
    >
      <div className="gz-set-form">
        <Input
          label={t("settings.signInDialogs.currentPassword")}
          type="password"
          autoComplete="current-password"
          value={current}
          onChange={(e) => setCurrent(e.target.value)}
        />
        <Input
          label={t("settings.signInDialogs.newPassword")}
          type="password"
          autoComplete="new-password"
          value={next}
          onChange={(e) => setNext(e.target.value)}
        />
        <Input
          label={t("settings.signInDialogs.confirmPassword")}
          type="password"
          autoComplete="new-password"
          value={confirm}
          onChange={(e) => setConfirm(e.target.value)}
        />
        <Err text={error} />
      </div>
    </Modal>
  );
}

/** Turns two-factor on: the secret, a code to prove it works, then the recovery codes once. */
export function EnrolTotp({
  push,
  onClose,
  onDone,
}: {
  push: Push;
  onClose: () => void;
  onDone: () => void;
}) {
  const [password, setPassword] = useState("");
  const [enrol, setEnrol] = useState<{
    secret: string;
    otpauthUrl: string;
  } | null>(null);
  const [codes, setCodes] = useState<string[] | null>(null);
  const [code, setCode] = useState("");
  const [error, setError] = useState("");
  const [busy, setBusy] = useState(false);

  async function start() {
    setBusy(true);
    setError("");
    try {
      setEnrol(
        await api("/api/v1/auth/totp/enrol", {
          method: "POST",
          body: { password },
        }),
      );
    } catch (e) {
      setError(errorText(e));
    } finally {
      setBusy(false);
    }
  }

  async function confirm() {
    setBusy(true);
    setError("");
    try {
      const r = await api<{ recoveryCodes: string[] }>(
        "/api/v1/auth/totp/confirm",
        { method: "POST", body: { code: code.trim() } },
      );
      setCodes(r.recoveryCodes);
      setEnrol(null);
      setCode("");
    } catch (e) {
      setError(errorText(e));
    } finally {
      setBusy(false);
    }
  }

  async function copyCodes() {
    try {
      await copyText((codes ?? []).join("\n"));
      push({ tone: "good", title: t("settings.signInDialogs.codesCopied") });
    } catch {
      push({
        tone: "warn",
        title: t("settings.signInDialogs.codesCopyFailed"),
      });
    }
  }

  if (codes)
    return (
      <Modal
        title={t("settings.signInDialogs.recovery.title")}
        description={t("settings.signInDialogs.recovery.description")}
        onClose={onDone}
        width={460}
        actions={
          <>
            <Button
              variant="secondary"
              size="sm"
              icon="copy"
              onClick={() => void copyCodes()}
            >
              {t("settings.signInDialogs.recovery.copy")}
            </Button>
            <Button size="sm" onClick={onDone}>
              {t("settings.signInDialogs.recovery.saved")}
            </Button>
          </>
        }
      >
        <ul
          className="gz-set-codes"
          aria-label={t("settings.signInDialogs.recovery.aria")}
        >
          {codes.map((c) => (
            <li key={c} className="gz-mono">
              {c}
            </li>
          ))}
        </ul>
      </Modal>
    );

  return (
    <Modal
      title={t("settings.signInDialogs.enrol.title")}
      description={t("settings.signInDialogs.enrol.description")}
      onClose={onClose}
      width={500}
      actions={
        <>
          <Button variant="ghost" size="sm" onClick={onClose}>
            {t("common.cancel")}
          </Button>
          {enrol ? (
            <Button
              size="sm"
              disabled={busy || code.trim().length < 6}
              onClick={() => void confirm()}
            >
              {t("settings.signInDialogs.enrol.confirm")}
            </Button>
          ) : (
            <Button
              size="sm"
              disabled={busy || !password}
              onClick={() => void start()}
            >
              {t("settings.signInDialogs.enrol.start")}
            </Button>
          )}
        </>
      }
    >
      {enrol ? (
        <div className="gz-set-form">
          <Input
            label={t("settings.signInDialogs.enrol.secret")}
            mono
            readOnly
            value={enrol.secret}
            hint={t("settings.signInDialogs.enrol.secret.hint")}
            onFocus={(e) => e.target.select()}
          />
          <Input
            label={t("settings.signInDialogs.enrol.link")}
            mono
            readOnly
            value={enrol.otpauthUrl}
            onFocus={(e) => e.target.select()}
          />
          <Input
            label={t("settings.signInDialogs.enrol.appCode")}
            inputMode="numeric"
            autoComplete="one-time-code"
            maxLength={6}
            mono
            value={code}
            onChange={(e) => setCode(e.target.value.replace(/\D/g, ""))}
          />
          <Err text={error} />
        </div>
      ) : (
        <>
          <p className="gz-set-note">
            {t("settings.signInDialogs.enrol.note")}
          </p>
          <div className="gz-set-form">
            <ReauthFields
              password={password}
              setPassword={setPassword}
              code=""
              setCode={() => undefined}
              needCode={false}
            />
            <Err text={error} />
          </div>
        </>
      )}
    </Modal>
  );
}

export function DisableTotp({
  onClose,
  onDone,
}: {
  onClose: () => void;
  onDone: () => void;
}) {
  const [password, setPassword] = useState("");
  const [error, setError] = useState("");
  const [busy, setBusy] = useState(false);

  async function disable() {
    setBusy(true);
    setError("");
    try {
      await api("/api/v1/auth/totp/disable", {
        method: "POST",
        body: { password },
      });
      onDone();
    } catch (e) {
      setError(errorText(e));
      setBusy(false);
    }
  }

  return (
    <Modal
      title={t("settings.signInDialogs.disable.title")}
      description={t("settings.signInDialogs.disable.description")}
      onClose={onClose}
      width={440}
      actions={
        <>
          <Button variant="ghost" size="sm" onClick={onClose}>
            {t("common.cancel")}
          </Button>
          <Button
            variant="danger"
            size="sm"
            disabled={busy || !password}
            onClick={() => void disable()}
          >
            {t("settings.signInDialogs.disable.button")}
          </Button>
        </>
      }
    >
      <div className="gz-set-form">
        <Input
          label={t("settings.signInDialogs.password")}
          type="password"
          autoComplete="current-password"
          value={password}
          onChange={(e) => setPassword(e.target.value)}
        />
        <Err text={error} />
      </div>
    </Modal>
  );
}
