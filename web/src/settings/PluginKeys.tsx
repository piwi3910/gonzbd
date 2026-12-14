import { useState, type SyntheticEvent } from "react";
import { api } from "../api/client.ts";
import { Alert, Badge, Button, IconButton, Input, Modal } from "../ds/index.ts";
import { t } from "../i18n/index.ts";
import type { Push } from "./common.tsx";
import { errorText } from "./helpers.ts";
import { useLoad } from "./hooks.ts";
import type { TrustKey } from "./plugins.ts";

/** The keys plugin signatures are checked against: the built-in first-party key and the ones the admin added. */
export function PluginKeys({
  push,
  viewer,
  onClose,
}: {
  push: Push;
  viewer: boolean;
  onClose: () => void;
}) {
  const list = useLoad<{ keys: TrustKey[] }>("/api/v1/plugin-trust-keys");
  const [pub, setPub] = useState("");
  const [label, setLabel] = useState("");
  const [error, setError] = useState("");
  const [busy, setBusy] = useState(false);

  async function add(e: SyntheticEvent) {
    e.preventDefault();
    setError("");
    setBusy(true);
    try {
      await api("/api/v1/plugin-trust-keys", {
        method: "POST",
        body: { public_key: pub.trim(), label: label.trim() },
      });
      push({ tone: "good", title: t("settings.pluginMgr.keys.added") });
      setPub("");
      setLabel("");
      list.reload();
    } catch (err) {
      setError(errorText(err));
    } finally {
      setBusy(false);
    }
  }

  async function remove(k: TrustKey) {
    try {
      await api(`/api/v1/plugin-trust-keys/${k.id}`, { method: "DELETE" });
      push({ tone: "good", title: t("settings.pluginMgr.keys.removed") });
      list.reload();
    } catch (err) {
      setError(errorText(err));
    }
  }

  return (
    <Modal
      className="gz-plug-modal"
      title={t("settings.pluginMgr.keys.title")}
      description={t("settings.pluginMgr.keys.sub")}
      onClose={onClose}
      width={620}
    >
      <div className="gz-plug-form">
        {error && <Alert tone="bad">{error}</Alert>}
        <ul
          className="gz-plug-keys"
          aria-label={t("settings.pluginMgr.keys.title")}
        >
          {(list.data?.keys ?? []).map((k) => (
            <li key={k.id}>
              <div>
                <b>
                  {k.first_party
                    ? t("settings.pluginMgr.keys.firstParty")
                    : k.label || t("settings.pluginMgr.keys.noLabel")}
                </b>{" "}
                {k.first_party && <Badge tone="good">gonzbd</Badge>}
                <small className="gz-mono">
                  {t("settings.pluginMgr.keys.id", { id: k.id })}
                </small>
              </div>
              {!k.first_party && (
                <IconButton
                  icon="trash-2"
                  label={t("settings.pluginMgr.keys.remove.aria", {
                    label: k.label || k.id,
                  })}
                  disabled={viewer}
                  onClick={() => void remove(k)}
                />
              )}
            </li>
          ))}
        </ul>
        <form className="gz-plug-form" onSubmit={(e) => void add(e)} noValidate>
          <h3 className="gz-plug-h">{t("settings.pluginMgr.keys.add")}</h3>
          <Input
            label={t("settings.pluginMgr.keys.public")}
            mono
            autoComplete="off"
            spellCheck={false}
            value={pub}
            hint={t("settings.pluginMgr.keys.public.hint")}
            onChange={(e) => setPub(e.target.value)}
          />
          <Input
            label={t("settings.pluginMgr.keys.label")}
            placeholder={t("settings.pluginMgr.keys.label.placeholder")}
            value={label}
            onChange={(e) => setLabel(e.target.value)}
          />
          <div className="gz-plug-actions">
            <Button
              type="submit"
              size="sm"
              icon="key-round"
              disabled={busy || viewer || pub.trim() === ""}
            >
              {t("settings.pluginMgr.keys.add")}
            </Button>
          </div>
        </form>
      </div>
    </Modal>
  );
}
