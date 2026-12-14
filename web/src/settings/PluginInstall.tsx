import { useId, useState, type SyntheticEvent } from "react";
import { api } from "../api/client.ts";
import { Alert, Badge, Button, Input, Modal, Tabs } from "../ds/index.ts";
import { t } from "../i18n/index.ts";
import { errorText } from "./helpers.ts";
import type { CatalogueItem, CatalogueView, Staged } from "./plugins.ts";

type Tab = "file" | "catalogue" | "url";

/** The install dialog: a package file, a catalogue or the address of a remote plugin. It stages the package; the caller shows the approval. */
export function PluginInstall({
  onStaged,
  onClose,
}: {
  onStaged: (s: Staged) => void;
  onClose: () => void;
}) {
  const [tab, setTab] = useState<Tab>("file");
  const [error, setError] = useState("");
  const [busy, setBusy] = useState(false);

  async function stage(body: unknown) {
    setError("");
    setBusy(true);
    try {
      onStaged(
        await api<Staged>("/api/v1/plugin-installs", { method: "POST", body }),
      );
    } catch (e) {
      setError(errorText(e));
    } finally {
      setBusy(false);
    }
  }

  return (
    <Modal
      className="gz-plug-modal"
      title={t("settings.pluginMgr.install.title")}
      description={t("settings.pluginMgr.install.sub")}
      onClose={onClose}
      width={620}
    >
      <div className="gz-plug-install">
        <Tabs
          value={tab}
          onChange={(id) => {
            setTab(id as Tab);
            setError("");
          }}
          items={[
            { id: "file", label: t("settings.pluginMgr.install.tab.file") },
            {
              id: "catalogue",
              label: t("settings.pluginMgr.install.tab.catalogue"),
            },
            { id: "url", label: t("settings.pluginMgr.install.tab.url") },
          ]}
        />
        {error && <Alert tone="bad">{error}</Alert>}
        {tab === "file" && (
          <FileTab
            busy={busy}
            onError={setError}
            onStaged={(s) => {
              setError("");
              onStaged(s);
            }}
            setBusy={setBusy}
          />
        )}
        {tab === "catalogue" && <CatalogueTab busy={busy} stage={stage} />}
        {tab === "url" && <UrlTab busy={busy} stage={stage} />}
      </div>
    </Modal>
  );
}

function FileTab({
  busy,
  setBusy,
  onError,
  onStaged,
}: {
  busy: boolean;
  setBusy: (b: boolean) => void;
  onError: (e: string) => void;
  onStaged: (s: Staged) => void;
}) {
  const id = useId();
  const [file, setFile] = useState<File | null>(null);
  const [sig, setSig] = useState<File | null>(null);

  async function submit(e: SyntheticEvent) {
    e.preventDefault();
    if (!file) {
      onError(t("settings.pluginMgr.install.chooseFile"));
      return;
    }
    onError("");
    setBusy(true);
    try {
      const body = new FormData();
      if (sig) body.append("signature", await sig.text());
      body.append("file", file, file.name);
      onStaged(
        await api<Staged>("/api/v1/plugin-installs", { method: "POST", body }),
      );
    } catch (err) {
      onError(errorText(err));
    } finally {
      setBusy(false);
    }
  }

  return (
    <form className="gz-plug-form" onSubmit={(e) => void submit(e)} noValidate>
      <div className="gz-plug-field">
        <label htmlFor={`${id}-file`}>
          {t("settings.pluginMgr.install.file")}
        </label>
        <input
          id={`${id}-file`}
          type="file"
          accept=".zip,.tgz,.gz,application/zip,application/gzip"
          onChange={(e) => setFile(e.target.files?.[0] ?? null)}
        />
        <small className="hint">
          {t("settings.pluginMgr.install.file.hint")}
        </small>
      </div>
      <div className="gz-plug-field">
        <label htmlFor={`${id}-sig`}>
          {t("settings.pluginMgr.install.sigFile")}
        </label>
        <input
          id={`${id}-sig`}
          type="file"
          accept=".sig,.json,application/json"
          onChange={(e) => setSig(e.target.files?.[0] ?? null)}
        />
        <small className="hint">
          {t("settings.pluginMgr.install.sigFile.hint")}
        </small>
      </div>
      <div className="gz-plug-actions">
        <Button type="submit" size="sm" icon="package" disabled={busy}>
          {busy
            ? t("settings.pluginMgr.install.checking")
            : t("settings.pluginMgr.install.check")}
        </Button>
      </div>
    </form>
  );
}

function CatalogueTab({
  busy,
  stage,
}: {
  busy: boolean;
  stage: (body: unknown) => Promise<void>;
}) {
  const [url, setUrl] = useState("");
  const [view, setView] = useState<CatalogueView | null>(null);
  const [error, setError] = useState("");
  const [loading, setLoading] = useState(false);

  async function load(e: SyntheticEvent) {
    e.preventDefault();
    setError("");
    setLoading(true);
    try {
      setView(
        await api<CatalogueView>("/api/v1/plugin-catalogue", {
          method: "POST",
          body: { url: url.trim() },
        }),
      );
    } catch (err) {
      setView(null);
      setError(errorText(err));
    } finally {
      setLoading(false);
    }
  }

  function pick(p: CatalogueItem) {
    void stage({
      source: "catalogue",
      url: url.trim(),
      id: p.id,
      version: p.latest.version,
    });
  }

  return (
    <div className="gz-plug-form">
      <form className="gz-plug-row" onSubmit={(e) => void load(e)} noValidate>
        <Input
          label={t("settings.pluginMgr.install.catalogueUrl")}
          mono
          autoComplete="off"
          spellCheck={false}
          placeholder="https://plugins.example/catalogue.json"
          value={url}
          hint={t("settings.pluginMgr.install.catalogueUrl.hint")}
          onChange={(e) => setUrl(e.target.value)}
        />
        <Button
          type="submit"
          size="sm"
          variant="secondary"
          icon="refresh-cw"
          disabled={loading || url.trim() === ""}
        >
          {t("settings.pluginMgr.install.load")}
        </Button>
      </form>
      {error && <Alert tone="bad">{error}</Alert>}
      {view &&
        (view.plugins.length === 0 ? (
          <p className="hint">
            {t("settings.pluginMgr.install.catalogue.empty")}
          </p>
        ) : (
          <ul
            className="gz-plug-cat"
            aria-label={t("settings.pluginMgr.install.catalogue.aria")}
          >
            {view.plugins.map((p) => (
              <li key={p.id}>
                <div>
                  <b>{p.name}</b>{" "}
                  <span className="hint">{p.latest.version}</span>{" "}
                  {p.latest.signed ? (
                    <Badge tone="good" icon="shield-check">
                      {t("settings.pluginMgr.install.catalogue.signed")}
                    </Badge>
                  ) : (
                    <Badge tone="warn">
                      {t("settings.pluginMgr.install.catalogue.unsigned")}
                    </Badge>
                  )}
                  {p.installed_version && (
                    <Badge>
                      {t("settings.pluginMgr.install.catalogue.installed", {
                        version: p.installed_version,
                      })}
                    </Badge>
                  )}
                  {p.description && <small>{p.description}</small>}
                </div>
                <Button
                  size="sm"
                  variant="secondary"
                  disabled={
                    busy ||
                    (p.installed_version !== undefined && !p.update_available)
                  }
                  onClick={() => pick(p)}
                >
                  {p.update_available
                    ? t("settings.pluginMgr.install.catalogue.update", {
                        version: p.latest.version,
                      })
                    : t("settings.pluginMgr.install.catalogue.pick", {
                        version: p.latest.version,
                      })}
                </Button>
              </li>
            ))}
          </ul>
        ))}
    </div>
  );
}

function UrlTab({
  busy,
  stage,
}: {
  busy: boolean;
  stage: (body: unknown) => Promise<void>;
}) {
  const [url, setUrl] = useState("");
  const [need, setNeed] = useState(false);
  function submit(e: SyntheticEvent) {
    e.preventDefault();
    if (url.trim() === "") {
      setNeed(true);
      return;
    }
    setNeed(false);
    void stage({ source: "url", url: url.trim() });
  }
  return (
    <form className="gz-plug-form" onSubmit={submit} noValidate>
      <Input
        label={t("settings.pluginMgr.install.url")}
        mono
        autoComplete="off"
        spellCheck={false}
        placeholder="https://plugin.lan/gonzbd-plugin.json"
        value={url}
        error={need ? t("settings.pluginMgr.install.needUrl") : undefined}
        hint={t("settings.pluginMgr.install.url.hint")}
        onChange={(e) => setUrl(e.target.value)}
      />
      <div className="gz-plug-actions">
        <Button type="submit" size="sm" icon="link" disabled={busy}>
          {t("settings.pluginMgr.install.fetch")}
        </Button>
      </div>
    </form>
  );
}
