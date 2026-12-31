import { useEffect, useState } from "react";
import { api, ApiError } from "../api/client.ts";
import { Alert, Button, Input, Switch } from "../ds/index.ts";
import { t } from "../i18n/index.ts";
import { navigate } from "../router.ts";
import { ServerDetail } from "../servers/ServerDetail.tsx";
import type { Push } from "../settings/common.tsx";
import { DebridRules } from "../settings/DebridRules.tsx";
import { DebridSection } from "../settings/DebridSection.tsx";
import { RemoteSourcesSection } from "../settings/RemoteSourcesSection.tsx";
import { SeedingSection } from "../settings/SeedingSection.tsx";
import { TorrentNetworkSection } from "../settings/TorrentNetworkSection.tsx";
import { SitesSection } from "../settings/WebFilesSection.tsx";
import { ProtocolChip, StatePill, type ProtocolKind } from "../v2/index.ts";
import {
  canRename,
  errorLine,
  hasSwitch,
  reasonText,
  sourceName,
  splitId,
  type SourceItem,
} from "./sourceModel.ts";

const ADD_TITLE = {
  nzb: "sources.add.nzb",
  debrid: "sources.add.debrid",
  remote: "sources.add.remote",
  http: "sources.add.http",
} as const;

/** The name of a source and the box that renames it (PATCH /api/v1/sources/{id}). */
function Rename({
  source,
  onDone,
}: {
  source: SourceItem;
  onDone: () => void;
}) {
  const [editing, setEditing] = useState(false);
  const [name, setName] = useState(source.name);
  const [error, setError] = useState("");
  useEffect(() => setName(source.name), [source.name]);

  async function save() {
    try {
      await api(`/api/v1/sources/${encodeURIComponent(source.id)}`, {
        method: "PATCH",
        body: { name: name.trim() },
      });
      setEditing(false);
      setError("");
      onDone();
    } catch (e) {
      const code = e instanceof ApiError ? e.reason || e.code : "";
      setError(
        code === "source_name_invalid"
          ? t("sources.rename.invalid")
          : t("common.couldNotSave"),
      );
    }
  }

  if (!editing)
    return (
      <>
        <h2 className="gz2-src-title">{sourceName(source)}</h2>
        {canRename(source) && (
          <Button
            variant="ghost"
            size="sm"
            icon="pencil"
            onClick={() => setEditing(true)}
          >
            {t("sources.rename")}
          </Button>
        )}
      </>
    );
  return (
    <form
      className="gz2-src-rename"
      onSubmit={(e) => {
        e.preventDefault();
        void save();
      }}
    >
      <Input
        label={t("sources.rename.label")}
        value={name}
        error={error || undefined}
        maxLength={100}
        autoFocus
        onChange={(e) => setName(e.target.value)}
      />
      <Button size="sm" icon="check" type="submit" disabled={!name.trim()}>
        {t("common.save")}
      </Button>
      <Button
        size="sm"
        variant="secondary"
        onClick={() => {
          setEditing(false);
          setError("");
          setName(source.name);
        }}
      >
        {t("common.cancel")}
      </Button>
    </form>
  );
}

/**
 * The selected source (G2Sources "Selected source"): who it is, its state and last error, and the
 * editor of its kind. A Usenet server keeps its card, editor, adaptive tuning with undo, hours of the
 * day and endpoint tuning; a debrid account its token, slots, health and routing order; the torrent
 * network its route, VPN or proxy, kill switch and port; a remote source and a site their editors.
 * `adding` shows the form of a new source of that kind instead.
 */
export function SourceDetail({
  source,
  adding,
  push,
  onChanged,
  onClose,
  onOpen,
}: {
  source?: SourceItem;
  adding?: ProtocolKind;
  push: Push;
  onChanged: () => void;
  onClose: () => void;
  onOpen?: (id: string) => void;
}) {
  const [toggleError, setToggleError] = useState(false);
  if (adding) {
    const key = ADD_TITLE[adding as keyof typeof ADD_TITLE];
    return (
      <div className="gz2-src-detail">
        <div className="gz2-src-head">
          <ProtocolChip kind={adding} />
          <h2 className="gz2-src-title">{t(key)}</h2>
        </div>
        {adding === "nzb" && (
          <ServerDetail
            id={null}
            onChanged={onChanged}
            onGone={onClose}
            onOpen={() => undefined}
          />
        )}
        {adding === "debrid" && (
          <DebridSection
            push={push}
            adding
            onChanged={() => {
              onChanged();
              onClose();
            }}
          />
        )}
        {adding === "remote" && (
          <RemoteSourcesSection
            push={push}
            adding
            onChanged={() => {
              onChanged();
              onClose();
            }}
            onClose={onClose}
          />
        )}
        {adding === "http" && (
          <SitesSection
            push={push}
            adding
            onChanged={() => {
              onChanged();
              onClose();
            }}
          />
        )}
      </div>
    );
  }
  if (!source) return null;
  const { key } = splitId(source.id);
  const reason = reasonText(source.state_reason);
  const err = errorLine(source.last_error);

  async function toggle(enabled: boolean) {
    try {
      await api(`/api/v1/sources/${encodeURIComponent(source!.id)}`, {
        method: "PATCH",
        body: { enabled },
      });
      setToggleError(false);
    } catch {
      setToggleError(true);
    }
    onChanged();
  }

  return (
    <div className="gz2-src-detail" data-source={source.id}>
      <div className="gz2-src-head">
        <ProtocolChip kind={source.kind} />
        <Rename source={source} onDone={onChanged} />
        <StatePill state={source.state} />
        {hasSwitch(source) && source.kind !== "nzb" && (
          <Switch
            checked={source.enabled}
            label={t("common.enabled")}
            onChange={(e) => void toggle(e.target.checked)}
          />
        )}
      </div>
      {toggleError && (
        <Alert tone="bad" title={t("common.couldNotSave")}>
          {sourceName(source)}
        </Alert>
      )}
      {(reason || err) && (
        <p className="gz2-src-why">
          {reason}
          {reason && err ? " · " : ""}
          {err && `${t("sources.col.error")}: ${err}`}
        </p>
      )}
      {source.kind === "nzb" && (
        <ServerDetail
          id={key}
          onChanged={onChanged}
          onGone={onClose}
          onOpen={(id) => onOpen?.(id)}
        />
      )}
      {source.kind === "torrent" && (
        <div className="gz2-src-stack">
          <div>
            <Button
              variant="secondary"
              size="sm"
              icon="plug"
              onClick={() => navigate("settings", "integrations")}
            >
              {t("protocols.bittorrent.qbit")}
            </Button>
          </div>
          <TorrentNetworkSection push={push} />
          <SeedingSection push={push} />
        </div>
      )}
      {source.kind === "debrid" && (
        <div className="gz2-src-stack">
          <DebridSection
            push={push}
            focus={key}
            onChanged={() => {
              onChanged();
            }}
          />
          <DebridRules push={push} />
        </div>
      )}
      {source.kind === "remote" && (
        <RemoteSourcesSection
          push={push}
          focus={key}
          onChanged={onChanged}
          onClose={onClose}
        />
      )}
      {source.kind === "http" && (
        <SitesSection push={push} focus={key} onChanged={onChanged} />
      )}
    </div>
  );
}
