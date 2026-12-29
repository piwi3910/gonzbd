import { useState } from "react";
import { api } from "../api/client.ts";
import { signInLink } from "../auth/kioskLink.ts";
import { Button, Input, Modal } from "../ds/index.ts";
import { t } from "../i18n/index.ts";
import type { Push } from "./common.tsx";
import { errorText } from "./helpers.ts";
import type { KioskToken, UserRow } from "./users.ts";
import { copyText } from "../clipboard";

/**
 * The sign-in link of a kiosk, once. Only a hash of the token is stored, so
 * closing this dialog loses it for good.
 */
export function ShownLink({
  shown,
  rotated,
  push,
  onClose,
}: {
  shown: KioskToken;
  rotated: boolean;
  push: Push;
  onClose: () => void;
}) {
  const link = signInLink(shown.signInPath);
  async function copy() {
    try {
      await copyText(link);
      push({ tone: "good", title: t("settings.kioskDialogs.linkCopied") });
    } catch {
      push({
        tone: "warn",
        title: t("settings.kioskDialogs.copyFailed"),
        body: t("settings.kioskDialogs.copyFailed.body"),
      });
    }
  }
  return (
    <Modal
      title={
        rotated
          ? t("settings.kioskDialogs.newLink.title", {
              username: shown.username,
            })
          : t("settings.kioskDialogs.link.title", { username: shown.username })
      }
      description={t("settings.kioskDialogs.link.description")}
      onClose={onClose}
      width={560}
      actions={
        <>
          <Button
            variant="secondary"
            size="sm"
            icon="copy"
            onClick={() => void copy()}
          >
            {t("settings.kioskDialogs.copyLink")}
          </Button>
          <Button size="sm" onClick={onClose}>
            {t("common.done")}
          </Button>
        </>
      }
    >
      <Input
        label={t("settings.kioskDialogs.link.label")}
        mono
        readOnly
        value={link}
        onFocus={(e) => e.target.select()}
        hint={
          rotated
            ? t("settings.kioskDialogs.link.hintRotated")
            : t("settings.kioskDialogs.link.hint")
        }
      />
    </Modal>
  );
}

/** Rotate or revoke a kiosk's token, after confirming what that ends. */
export function TokenAction({
  kind,
  user,
  push,
  onClose,
  onRotated,
  onRevoked,
}: {
  kind: "rotate" | "revoke";
  user: UserRow;
  push: Push;
  onClose: () => void;
  onRotated: (t: KioskToken) => void;
  onRevoked: () => void;
}) {
  const [error, setError] = useState("");
  const [busy, setBusy] = useState(false);
  const rotate = kind === "rotate";

  async function go() {
    setBusy(true);
    setError("");
    try {
      if (rotate) {
        onRotated(
          await api<KioskToken>(`/api/v1/users/${user.id}/token`, {
            method: "POST",
          }),
        );
      } else {
        await api(`/api/v1/users/${user.id}/token`, { method: "DELETE" });
        push({
          tone: "good",
          title: t("settings.kioskDialogs.revoked", {
            username: user.username,
          }),
        });
        onRevoked();
      }
    } catch (e) {
      setError(errorText(e));
      setBusy(false);
    }
  }

  return (
    <Modal
      title={
        rotate
          ? t("settings.kioskDialogs.rotate.title", { username: user.username })
          : t("settings.kioskDialogs.revoke.title", { username: user.username })
      }
      onClose={onClose}
      actions={
        <>
          <Button variant="ghost" onClick={onClose}>
            {t("common.cancel")}
          </Button>
          <Button
            variant="danger"
            icon={rotate ? "refresh-cw" : "trash-2"}
            disabled={busy}
            onClick={() => void go()}
          >
            {rotate
              ? t("settings.kioskDialogs.rotate.action")
              : t("settings.kioskDialogs.revoke.action")}
          </Button>
        </>
      }
    >
      {rotate
        ? t("settings.kioskDialogs.rotate.body", { username: user.username })
        : t("settings.kioskDialogs.revoke.body", { username: user.username })}
      {error && (
        <p className="gz-set-err" role="alert">
          {error}
        </p>
      )}
    </Modal>
  );
}
