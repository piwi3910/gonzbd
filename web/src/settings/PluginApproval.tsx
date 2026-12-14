import { useId, useState } from "react";
import { Alert, Badge, Button, Checkbox, Modal, Switch } from "../ds/index.ts";
import { t } from "../i18n/index.ts";
import {
  capabilityText,
  describeRequested,
  isEmpty,
  type Requested,
  type Verification,
} from "./plugins.ts";

/** The list of what a plugin asks for; what is new since the last approval is marked. */
export function RequestList({
  requested,
  newly,
  entry,
}: {
  requested: Requested;
  newly?: Requested;
  entry?: string;
}) {
  const isNew = (kind: keyof Requested, v: string) =>
    newly !== undefined && newly[kind].includes(v);
  const mark = (on: boolean) =>
    on ? (
      <Badge tone="warn">{t("settings.pluginMgr.approve.new")}</Badge>
    ) : null;
  return (
    <div className="gz-plug-asks">
      {requested.capabilities.length === 0 ? (
        <p className="gz-set-note">{t("settings.pluginMgr.approve.nothing")}</p>
      ) : (
        <ul
          className="gz-plug-caps"
          aria-label={t("settings.pluginMgr.approve.asks")}
        >
          {requested.capabilities.map((c) => {
            const { name, hint } = capabilityText(c);
            return (
              <li key={c} data-testid={`cap-${c}`}>
                <b>{name}</b> <code className="gz-mono">{c}</code>{" "}
                {mark(isNew("capabilities", c))}
                {hint && <small>{hint}</small>}
              </li>
            );
          })}
        </ul>
      )}
      {requested.hosts.length > 0 && (
        <p className="gz-plug-line">
          <b>{t("settings.pluginMgr.approve.hosts")}</b>{" "}
          {requested.hosts.map((h) => (
            <span key={h} className="gz-plug-chip">
              <code className="gz-mono">{h}</code>
              {mark(isNew("hosts", h))}
            </span>
          ))}
        </p>
      )}
      {requested.hooks.length > 0 && (
        <p className="gz-plug-line">
          <b>{t("settings.pluginMgr.approve.hooks")}</b>{" "}
          {requested.hooks.map((h) => (
            <span key={h} className="gz-plug-chip">
              <code className="gz-mono">{h}</code>
              {mark(isNew("hooks", h))}
            </span>
          ))}
        </p>
      )}
      {requested.ui.length > 0 && (
        <p className="gz-plug-line">
          <b>{t("settings.pluginMgr.approve.ui")}</b>{" "}
          {requested.ui.map((u) => (
            <span key={u} className="gz-plug-chip">
              <code className="gz-mono">{u}</code>
              {mark(isNew("ui", u))}
            </span>
          ))}
        </p>
      )}
      {entry && (
        <p className="gz-set-note">
          {t("settings.pluginMgr.approve.entry", { entry })}
        </p>
      )}
    </div>
  );
}

/** How the signature of a package fared, with the warning an unsigned one earns. */
export function SignatureBox({
  sig,
  remote,
}: {
  sig: Verification;
  remote?: boolean;
}) {
  if (sig.state === "valid")
    return (
      <Alert tone="good" icon="shield-check">
        {t("settings.pluginMgr.sigBox.valid", {
          signer: sig.signer || sig.key_id || "",
          id: sig.key_id ?? "",
        })}
      </Alert>
    );
  if (sig.state === "unknown_key")
    return (
      <Alert
        tone="warn"
        icon="shield-alert"
        title={t("settings.pluginMgr.sigBox.unknown.title")}
      >
        {t("settings.pluginMgr.sigBox.unknown", { id: sig.key_id ?? "" })}
      </Alert>
    );
  return (
    <Alert
      tone="warn"
      icon="shield-alert"
      title={t("settings.pluginMgr.sigBox.unsigned.title")}
    >
      {remote
        ? t("settings.pluginMgr.sigBox.remote")
        : t("settings.pluginMgr.sigBox.unsigned")}
    </Alert>
  );
}

export interface ApprovalProps {
  title: string;
  requested: Requested;
  /** What was not approved before; absent for a first approval. */
  newly?: Requested;
  signature?: Verification;
  entry?: string;
  remote?: boolean;
  /** An update of a running plugin. */
  wasRunning?: boolean;
  /** Offer to switch the plugin on afterwards. */
  offerEnable?: boolean;
  confirmLabel: string;
  /** What the unsigned confirmation says. */
  acceptLabel?: string;
  busy: boolean;
  error: string;
  onConfirm: (o: { acceptUnsigned: boolean; enable: boolean }) => void;
  onCancel: () => void;
}

/** The dialog in which the admin approves what a plugin asks for before it is installed, updated or enabled. */
export function ApprovalDialog(p: ApprovalProps) {
  const id = useId();
  const [approved, setApproved] = useState(false);
  const [unsigned, setUnsigned] = useState(false);
  const [enable, setEnable] = useState(false);
  const needsUnsigned =
    p.signature !== undefined && p.signature.state !== "valid";
  const more = p.newly !== undefined && !isEmpty(p.newly);
  const ready = approved && (!needsUnsigned || unsigned) && !p.busy;
  return (
    <Modal
      className="gz-plug-modal"
      title={p.title}
      onClose={p.onCancel}
      width={560}
      actions={
        <>
          <Button variant="secondary" size="sm" onClick={p.onCancel}>
            {t("common.cancel")}
          </Button>
          <Button
            size="sm"
            icon="check"
            disabled={!ready}
            onClick={() =>
              p.onConfirm({ acceptUnsigned: unsigned, enable: enable })
            }
          >
            {p.confirmLabel}
          </Button>
        </>
      }
    >
      <div className="gz-plug-approve">
        {p.error && <Alert tone="bad">{p.error}</Alert>}
        {p.signature && <SignatureBox sig={p.signature} remote={p.remote} />}
        {more && (
          <Alert tone="warn" icon="triangle-alert">
            {t("settings.pluginMgr.approve.newIntro", {
              what: describeRequested(p.newly!),
            })}
          </Alert>
        )}
        <h3 className="gz-plug-h">{t("settings.pluginMgr.approve.asks")}</h3>
        <RequestList requested={p.requested} newly={p.newly} entry={p.entry} />
        {p.wasRunning && (
          <p className="gz-set-note">
            {t("settings.pluginMgr.approve.wasRunning")}
          </p>
        )}
        <Checkbox
          id={`${id}-approve`}
          label={
            more
              ? t("settings.pluginMgr.approve.checkMore")
              : t("settings.pluginMgr.approve.check")
          }
          checked={approved}
          onChange={(e) => setApproved(e.target.checked)}
        />
        {needsUnsigned && (
          <Checkbox
            id={`${id}-unsigned`}
            label={p.acceptLabel ?? t("settings.pluginMgr.sigBox.accept")}
            checked={unsigned}
            onChange={(e) => setUnsigned(e.target.checked)}
          />
        )}
        {p.offerEnable && (
          <Switch
            label={t("settings.pluginMgr.approve.enableAfter")}
            checked={enable}
            onChange={(e) => setEnable(e.target.checked)}
          />
        )}
      </div>
    </Modal>
  );
}
