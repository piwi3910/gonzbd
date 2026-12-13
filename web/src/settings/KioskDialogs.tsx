import { useState } from "react";
import { api } from "../api/client.ts";
import { signInLink } from "../auth/kioskLink.ts";
import { Button, Input, Modal } from "../ds/index.ts";
import type { Push } from "./common.tsx";
import { errorText } from "./helpers.ts";
import type { KioskToken, UserRow } from "./users.ts";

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
      await navigator.clipboard.writeText(link);
      push({ tone: "good", title: "Link copied" });
    } catch {
      push({
        tone: "warn",
        title: "Could not copy",
        body: "Select the link and copy it by hand.",
      });
    }
  }
  return (
    <Modal
      title={
        rotated
          ? `New sign-in link for ${shown.username}`
          : `Sign-in link for ${shown.username}`
      }
      description="Copy it now. It is shown only once; gonzbd keeps just a hash and cannot show it again."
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
            Copy link
          </Button>
          <Button size="sm" onClick={onClose}>
            Done
          </Button>
        </>
      }
    >
      <Input
        label="Sign-in link"
        mono
        readOnly
        value={link}
        onFocus={(e) => e.target.select()}
        hint={
          rotated
            ? "The old link stopped working and the kiosk was signed out. Open this one on the display."
            : "Open it once on the display. It signs in as a viewer and then removes the token from the address."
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
        push({ tone: "good", title: `${user.username}'s token was revoked` });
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
          ? `Rotate the token of ${user.username}?`
          : `Revoke the token of ${user.username}?`
      }
      onClose={onClose}
      actions={
        <>
          <Button variant="ghost" onClick={onClose}>
            Cancel
          </Button>
          <Button
            variant="danger"
            icon={rotate ? "refresh-cw" : "trash-2"}
            disabled={busy}
            onClick={() => void go()}
          >
            {rotate ? "Rotate token" : "Revoke token"}
          </Button>
        </>
      }
    >
      {rotate
        ? `The current link stops working and ${user.username} is signed out at once. You get a new link to open on the display.`
        : `${user.username} is signed out at once and cannot sign in until you rotate the token to make a new link.`}
      {error && (
        <p className="gz-set-err" role="alert">
          {error}
        </p>
      )}
    </Modal>
  );
}
