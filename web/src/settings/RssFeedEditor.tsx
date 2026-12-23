import { useEffect, useState } from "react";
import { api, ApiError } from "../api/client.ts";
import {
  Alert,
  Button,
  IconButton,
  Input,
  Select,
  SettingsSection,
  Switch,
} from "../ds/index.ts";
import { t } from "../i18n/index.ts";
import type { Push } from "./common.tsx";
import { errorText } from "./helpers.ts";
import {
  intervalText,
  PRIORITIES,
  type RssFeed,
  type RssPreview,
} from "./rss.ts";

const INTERVALS = [5, 15, 30, 60, 120, 360, 720, 1440];

/** The editor of one feed: the add form and the edit form. */
export function RssFeedEditor({
  feed,
  push,
  viewer,
  onClose,
  onSaved,
  onDeleted,
}: {
  feed: RssFeed | null;
  push: Push;
  viewer: boolean;
  onClose: () => void;
  onSaved: (f: RssFeed) => void;
  onDeleted: () => void;
}) {
  const isNew = feed === null;
  const [name, setName] = useState(feed?.name ?? "");
  const [url, setUrl] = useState(feed?.url ?? "");
  const [interval, setIntervalMin] = useState(feed?.interval_minutes ?? 15);
  const [category, setCategory] = useState(feed?.category ?? "");
  const [priority, setPriority] = useState(
    feed?.priority === null || feed?.priority === undefined
      ? ""
      : String(feed.priority),
  );
  const [enabled, setEnabled] = useState(feed?.enabled ?? true);
  const [backlog, setBacklog] = useState(feed?.take_backlog ?? false);
  const [torrent, setTorrent] = useState(feed?.torrent ?? false);
  const [errors, setErrors] = useState<Record<string, string>>({});
  const [error, setError] = useState("");
  const [busy, setBusy] = useState(false);
  const [confirm, setConfirm] = useState(false);
  const [checked, setChecked] = useState("");
  const [categories, setCategories] = useState<string[]>([]);

  useEffect(() => {
    api<{ categories: { name: string }[] }>("/api/v1/categories").then(
      (r) =>
        setCategories(r.categories.map((c) => c.name).filter((n) => n !== "*")),
      () => undefined,
    );
  }, []);

  const body = () => ({
    name,
    url: url.trim(),
    interval_minutes: interval,
    category,
    priority: priority === "" ? null : Number(priority),
    enabled,
    take_backlog: backlog,
    torrent,
  });

  async function save() {
    setErrors({});
    setError("");
    setBusy(true);
    try {
      const saved = await api<RssFeed>(
        isNew ? "/api/v1/rss/feeds" : `/api/v1/rss/feeds/${feed.id}`,
        { method: isNew ? "POST" : "PUT", body: body() },
      );
      push({
        tone: "good",
        title: isNew
          ? t("settings.rssFeedEditor.added")
          : t("settings.rssFeedEditor.saved"),
        body: isNew ? t("settings.rssFeedEditor.added.body") : undefined,
      });
      onSaved(saved);
    } catch (e) {
      if (e instanceof ApiError && e.field)
        setErrors({ [e.field]: e.detail || e.message });
      else setError(errorText(e));
    } finally {
      setBusy(false);
    }
  }

  async function remove() {
    if (!feed) return;
    try {
      await api(`/api/v1/rss/feeds/${feed.id}`, { method: "DELETE" });
      push({
        tone: "good",
        title: t("settings.rssFeedEditor.deleted", { name: feed.name }),
      });
      onDeleted();
    } catch (e) {
      setError(errorText(e));
    }
  }

  async function reveal() {
    if (!feed) return;
    try {
      const r = await api<{ url: string }>(
        `/api/v1/rss/feeds/${feed.id}/url/reveal`,
      );
      setUrl(r.url);
    } catch (e) {
      push({
        tone: "bad",
        title: t("settings.rssFeedEditor.revealFailed"),
        body: errorText(e),
      });
    }
  }

  async function check() {
    setChecked("");
    setErrors({});
    try {
      const r = await api<RssPreview>("/api/v1/rss/preview", {
        method: "POST",
        body: { feed_id: feed?.id ?? "", url: url.trim(), rules: [] },
      });
      setChecked(t("settings.rssFeedEditor.answers", { count: r.total }));
    } catch (e) {
      if (e instanceof ApiError && e.field)
        setErrors({ [e.field]: e.detail || e.message });
      else setError(errorText(e));
    }
  }

  const intervals = INTERVALS.includes(interval)
    ? INTERVALS
    : [...INTERVALS, interval].sort((a, b) => a - b);
  const err = (k: string) => errors[k];
  const revealed = !isNew && !url.includes("REDACTED") && url !== feed?.url;

  return (
    <SettingsSection
      title={
        isNew
          ? t("settings.rssFeedEditor.addTitle")
          : t("settings.rssFeedEditor.editTitle", { name: feed.name })
      }
      form
      footer={
        <>
          {!isNew &&
            (confirm ? (
              <Button
                variant="danger"
                size="sm"
                icon="trash-2"
                onClick={() => void remove()}
              >
                {t("settings.rssFeedEditor.deleteConfirm")}
              </Button>
            ) : (
              <Button
                variant="ghost"
                size="sm"
                icon="trash-2"
                disabled={viewer}
                onClick={() => setConfirm(true)}
              >
                {t("common.delete")}
              </Button>
            ))}
          <span className="gz-grow" />
          <Button variant="secondary" size="sm" onClick={onClose}>
            {t("common.cancel")}
          </Button>
          <Button
            size="sm"
            icon="check"
            disabled={busy || viewer}
            onClick={() => void save()}
          >
            {t("common.save")}
          </Button>
        </>
      }
    >
      {error && (
        <Alert tone="bad" title={t("settings.rssFeedEditor.saveFailed")}>
          {error}
        </Alert>
      )}
      <div className="gz-hook-grid">
        <Input
          label={t("common.name")}
          value={name}
          error={err("name")}
          placeholder={t("settings.rssFeedEditor.name.placeholder")}
          onChange={(e) => setName(e.target.value)}
        />
        <Input
          label={t("settings.rssFeedEditor.address")}
          mono
          autoComplete="off"
          spellCheck={false}
          placeholder="https://indexer.example/rss?t=5040&apikey=…"
          value={url}
          error={err("url")}
          hint={
            isNew
              ? t("settings.rssFeedEditor.address.hintNew")
              : revealed
                ? t("settings.rssFeedEditor.address.hintRevealed")
                : t("settings.rssFeedEditor.address.hint")
          }
          trailing={
            !isNew && !viewer ? (
              <IconButton
                icon="eye"
                label={t("settings.rssFeedEditor.showKey")}
                onClick={() => void reveal()}
              />
            ) : undefined
          }
          onChange={(e) => setUrl(e.target.value)}
        />
        <Select
          label={t("settings.rssFeedEditor.checkEvery")}
          value={String(interval)}
          options={intervals.map((m) => ({
            value: String(m),
            label: intervalText(m),
          }))}
          error={err("interval_minutes")}
          onChange={(e) => setIntervalMin(Number(e.target.value))}
        />
        <Select
          label={t("settings.rssFeedEditor.category")}
          value={category}
          options={[
            {
              value: "",
              label: t("settings.rssFeedEditor.category.none"),
            },
            ...[
              ...new Set([...categories, ...(category ? [category] : [])]),
            ].map((c) => ({ value: c, label: c })),
          ]}
          hint={t("settings.rssFeedEditor.category.hint")}
          error={err("category")}
          onChange={(e) => setCategory(e.target.value)}
        />
        <Select
          label={t("settings.rssFeedEditor.priority")}
          value={priority}
          options={PRIORITIES}
          error={err("priority")}
          onChange={(e) => setPriority(e.target.value)}
        />
      </div>
      <div className="gz-set-switches">
        <Switch
          label={t("common.enabled")}
          checked={enabled}
          onChange={(e) => setEnabled(e.target.checked)}
        />
        <Switch
          label={t("settings.rssFeedEditor.backlog")}
          checked={backlog}
          onChange={(e) => setBacklog(e.target.checked)}
        />
        <p className="gz-set-note">
          {t("settings.rssFeedEditor.backlog.hint")}
        </p>
        <Switch
          label={t("settings.rssFeedEditor.torrent")}
          checked={torrent}
          onChange={(e) => setTorrent(e.target.checked)}
        />
        <p className="gz-set-note">
          {t("settings.rssFeedEditor.torrent.hint")}
        </p>
      </div>
      <div className="gz-hook-actions">
        <Button
          variant="secondary"
          size="sm"
          icon="rss"
          disabled={!url.trim() || viewer}
          onClick={() => void check()}
        >
          {t("settings.rssFeedEditor.check")}
        </Button>
        {checked && (
          <span className="hint" role="status">
            {checked}
          </span>
        )}
      </div>
    </SettingsSection>
  );
}
