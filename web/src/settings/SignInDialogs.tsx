import { useState } from "react";
import { api } from "../api/client.ts";
import { isCancelled, passkeyRegister } from "../auth/webauthn.ts";
import { Button, Input, Modal } from "../ds/index.ts";
import { errorText } from "./helpers.ts";
import type { Push } from "./common.tsx";

const Err = ({ text }: { text: string }) =>
  text ? (
    <p className="gz-set-err" role="alert">
      {text}
    </p>
  ) : null;

export function AddPasskey({
  onClose,
  onDone,
}: {
  onClose: () => void;
  onDone: (name: string) => void;
}) {
  const [name, setName] = useState("");
  const [error, setError] = useState("");
  const [busy, setBusy] = useState(false);

  async function create() {
    setBusy(true);
    setError("");
    try {
      onDone((await passkeyRegister(name)).name);
    } catch (e) {
      if (!isCancelled(e)) setError(errorText(e));
      setBusy(false);
    }
  }

  return (
    <Modal
      title="Add a passkey"
      description="Your device asks for Touch ID, Windows Hello, a PIN or a security key."
      onClose={onClose}
      width={440}
      actions={
        <>
          <Button variant="ghost" size="sm" onClick={onClose}>
            Cancel
          </Button>
          <Button
            size="sm"
            icon="key-round"
            disabled={busy}
            onClick={() => void create()}
          >
            Create passkey
          </Button>
        </>
      }
    >
      <div className="gz-set-form">
        <Input
          label="Name"
          placeholder="MacBook Pro"
          hint="So you can tell your passkeys apart. Optional."
          autoComplete="off"
          value={name}
          onChange={(e) => setName(e.target.value)}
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
      return setError("The new password must be at least 8 characters");
    if (next !== confirm) return setError("The new passwords do not match");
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
      title="Change password"
      onClose={onClose}
      width={440}
      actions={
        <>
          <Button variant="ghost" size="sm" onClick={onClose}>
            Cancel
          </Button>
          <Button size="sm" disabled={busy} onClick={() => void save()}>
            Change password
          </Button>
        </>
      }
    >
      <div className="gz-set-form">
        <Input
          label="Current password"
          type="password"
          autoComplete="current-password"
          value={current}
          onChange={(e) => setCurrent(e.target.value)}
        />
        <Input
          label="New password"
          type="password"
          autoComplete="new-password"
          value={next}
          onChange={(e) => setNext(e.target.value)}
        />
        <Input
          label="Confirm new password"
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
      setEnrol(await api("/api/v1/auth/totp/enrol", { method: "POST" }));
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
      await navigator.clipboard.writeText((codes ?? []).join("\n"));
      push({ tone: "good", title: "Recovery codes copied" });
    } catch {
      push({ tone: "warn", title: "Could not copy the recovery codes" });
    }
  }

  if (codes)
    return (
      <Modal
        title="Save your recovery codes"
        description="Each code signs you in once if you lose your authenticator. They are shown only now."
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
              Copy codes
            </Button>
            <Button size="sm" onClick={onDone}>
              I saved them
            </Button>
          </>
        }
      >
        <ul className="gz-set-codes" aria-label="Recovery codes">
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
      title="Turn on two-factor"
      description="Add this account to an authenticator app, then enter the code it shows."
      onClose={onClose}
      width={500}
      actions={
        <>
          <Button variant="ghost" size="sm" onClick={onClose}>
            Cancel
          </Button>
          {enrol ? (
            <Button
              size="sm"
              disabled={busy || code.trim().length < 6}
              onClick={() => void confirm()}
            >
              Confirm code
            </Button>
          ) : (
            <Button size="sm" disabled={busy} onClick={() => void start()}>
              Start
            </Button>
          )}
        </>
      }
    >
      {enrol ? (
        <div className="gz-set-form">
          <Input
            label="Secret"
            mono
            readOnly
            value={enrol.secret}
            hint="Type it into your authenticator app if you cannot open the link below."
            onFocus={(e) => e.target.select()}
          />
          <Input
            label="Setup link (otpauth)"
            mono
            readOnly
            value={enrol.otpauthUrl}
            onFocus={(e) => e.target.select()}
          />
          <Input
            label="Code from the app"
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
            After a password, sign-in asks for a 6-digit code. A passkey never
            does.
          </p>
          <Err text={error} />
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
      title="Turn off two-factor?"
      description="Enter your password to confirm. Your recovery codes stop working."
      onClose={onClose}
      width={440}
      actions={
        <>
          <Button variant="ghost" size="sm" onClick={onClose}>
            Cancel
          </Button>
          <Button
            variant="danger"
            size="sm"
            disabled={busy || !password}
            onClick={() => void disable()}
          >
            Turn off
          </Button>
        </>
      }
    >
      <div className="gz-set-form">
        <Input
          label="Password"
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
