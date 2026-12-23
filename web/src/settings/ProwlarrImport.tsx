import { useState } from "react";
import { api, ApiError } from "../api/client.ts";
import {
  Alert,
  Badge,
  Button,
  Checkbox,
  Input,
  SettingsSection,
} from "../ds/index.ts";
import { t } from "../i18n/index.ts";
import type { Push } from "./common.tsx";
import { errorText } from "./helpers.ts";
import type { Indexer, ProwlarrIndexer } from "./indexers.ts";

/**
 * Import from Prowlarr: its address and API key list its usenet and torrent
 * indexers; the chosen ones are added pointing at Prowlarr's own Newznab or
 * Torznab address for each.
 */
export function ProwlarrImport({
  push,
  viewer,
  onClose,
  onImported,
}: {
  push: Push;
  viewer: boolean;
  onClose: () => void;
  onImported: () => void;
}) {
  const [url, setUrl] = useState("");
  const [key, setKey] = useState("");
  const [list, setList] = useState<ProwlarrIndexer[] | null>(null);
  const [picked, setPicked] = useState<Set<number>>(new Set());
  const [errors, setErrors] = useState<Record<string, string>>({});
  const [error, setError] = useState("");
  const [busy, setBusy] = useState(false);

  function fail(e: unknown) {
    if (e instanceof ApiError && e.field)
      setErrors({ [e.field]: e.detail || e.message });
    else setError(errorText(e));
  }

  async function load() {
    setErrors({});
    setError("");
    setBusy(true);
    try {
      const r = await api<{ indexers: ProwlarrIndexer[] }>(
        "/api/v1/indexers/prowlarr/list",
        { method: "POST", body: { url: url.trim(), api_key: key.trim() } },
      );
      setList(r.indexers);
      setPicked(
        new Set(r.indexers.filter((i) => !i.imported).map((i) => i.id)),
      );
    } catch (e) {
      setList(null);
      fail(e);
    } finally {
      setBusy(false);
    }
  }

  async function run() {
    setError("");
    setBusy(true);
    try {
      const r = await api<{
        imported: Indexer[];
        skipped: number;
        error?: string;
      }>("/api/v1/indexers/prowlarr/import", {
        method: "POST",
        body: { url: url.trim(), api_key: key.trim(), ids: [...picked] },
      });
      push({
        tone: r.error ? "warn" : "good",
        title: t("settings.prowlarr.imported", { count: r.imported.length }),
        body: r.error,
      });
      onImported();
    } catch (e) {
      fail(e);
    } finally {
      setBusy(false);
    }
  }

  const open = (list ?? []).filter((i) => !i.imported);
  const toggle = (id: number, on: boolean) =>
    setPicked((p) => {
      const n = new Set(p);
      if (on) n.add(id);
      else n.delete(id);
      return n;
    });

  return (
    <SettingsSection
      title={t("settings.prowlarr.title")}
      form
      footer={
        <>
          <span className="gz-grow" />
          <Button variant="secondary" size="sm" onClick={onClose}>
            {t("common.cancel")}
          </Button>
          <Button
            size="sm"
            icon="download"
            disabled={busy || viewer || picked.size === 0}
            onClick={() => void run()}
          >
            {t("settings.prowlarr.import", { count: picked.size })}
          </Button>
        </>
      }
    >
      <p className="gz-set-note">{t("settings.prowlarr.sub")}</p>
      {error && (
        <Alert tone="bad" title={t("settings.prowlarr.failed")}>
          {error}
        </Alert>
      )}
      <div className="gz-hook-grid">
        <Input
          label={t("settings.prowlarr.address")}
          mono
          autoComplete="off"
          spellCheck={false}
          placeholder="http://prowlarr:9696"
          value={url}
          error={errors.url}
          onChange={(e) => setUrl(e.target.value)}
        />
        <Input
          label={t("settings.prowlarr.apiKey")}
          type="password"
          mono
          autoComplete="off"
          spellCheck={false}
          value={key}
          error={errors.api_key}
          hint={t("settings.prowlarr.apiKey.hint")}
          onChange={(e) => setKey(e.target.value)}
        />
      </div>
      <div className="gz-hook-actions">
        <Button
          variant="secondary"
          size="sm"
          icon="list"
          disabled={busy || viewer || !url.trim() || !key.trim()}
          onClick={() => void load()}
        >
          {t("settings.prowlarr.list")}
        </Button>
      </div>
      {list && list.length === 0 && (
        <p className="hint" role="status">
          {t("settings.prowlarr.none")}
        </p>
      )}
      {list && list.length > 0 && (
        <div className="gz-set-box__scroll">
          <table
            className="az-table gz-t gz-set-table"
            style={{ width: "100%" }}
          >
            <caption className="sr-only">
              {t("settings.prowlarr.table")}
            </caption>
            <thead>
              <tr>
                <th scope="col">
                  <Checkbox
                    aria-label={t("settings.prowlarr.all")}
                    checked={
                      open.length > 0 && open.every((i) => picked.has(i.id))
                    }
                    disabled={open.length === 0}
                    onChange={(e) =>
                      setPicked(
                        e.target.checked
                          ? new Set(open.map((i) => i.id))
                          : new Set(),
                      )
                    }
                  />
                </th>
                <th scope="col">{t("settings.prowlarr.col.name")}</th>
                <th scope="col">{t("settings.prowlarr.col.type")}</th>
                <th scope="col">{t("settings.prowlarr.col.state")}</th>
              </tr>
            </thead>
            <tbody>
              {list.map((i) => (
                <tr key={i.id}>
                  <td>
                    <Checkbox
                      aria-label={t("settings.prowlarr.pick", { name: i.name })}
                      checked={picked.has(i.id)}
                      disabled={i.imported}
                      onChange={(e) => toggle(i.id, e.target.checked)}
                    />
                  </td>
                  <td>
                    <span className="az-table__primary">{i.name}</span>
                    {i.protocol === "torrent" && (
                      <Badge tone="info">Torznab</Badge>
                    )}
                  </td>
                  <td>{i.implementation}</td>
                  <td>
                    {i.imported ? (
                      <Badge tone="good">
                        {t("settings.prowlarr.already")}
                      </Badge>
                    ) : i.enabled ? (
                      <Badge>{t("common.enabled")}</Badge>
                    ) : (
                      <Badge>{t("common.off")}</Badge>
                    )}
                  </td>
                </tr>
              ))}
            </tbody>
          </table>
        </div>
      )}
    </SettingsSection>
  );
}
