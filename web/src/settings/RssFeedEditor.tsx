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
        title: isNew ? "Feed added" : "Feed saved",
        body: isNew
          ? "It is read in a moment. What it lists now is marked as seen, so nothing is added until you add rules and a new item appears."
          : undefined,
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
      push({ tone: "good", title: `${feed.name} deleted` });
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
        title: "Could not show the address",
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
      setChecked(`The feed answers with ${r.total} items.`);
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
      title={isNew ? "Add feed" : `Edit feed · ${feed.name}`}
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
                Delete the feed and its rules
              </Button>
            ) : (
              <Button
                variant="ghost"
                size="sm"
                icon="trash-2"
                disabled={viewer}
                onClick={() => setConfirm(true)}
              >
                Delete
              </Button>
            ))}
          <span className="gz-grow" />
          <Button variant="secondary" size="sm" onClick={onClose}>
            Cancel
          </Button>
          <Button
            size="sm"
            icon="check"
            disabled={busy || viewer}
            onClick={() => void save()}
          >
            Save
          </Button>
        </>
      }
    >
      {error && (
        <Alert tone="bad" title="Could not save the feed">
          {error}
        </Alert>
      )}
      <div className="gz-hook-grid">
        <Input
          label="Name"
          value={name}
          error={err("name")}
          placeholder="Indexer, TV"
          onChange={(e) => setName(e.target.value)}
        />
        <Input
          label="Address"
          mono
          autoComplete="off"
          spellCheck={false}
          placeholder="https://indexer.example/rss?t=5040&apikey=…"
          value={url}
          error={err("url")}
          hint={
            isNew
              ? "The key in it is stored as a secret and shown redacted"
              : revealed
                ? "Shown with its key. Saving keeps it as it is"
                : "Shown without its key. Leave it to keep the stored address, or paste a new one"
          }
          trailing={
            !isNew && !viewer ? (
              <IconButton
                icon="eye"
                label="Show the key"
                onClick={() => void reveal()}
              />
            ) : undefined
          }
          onChange={(e) => setUrl(e.target.value)}
        />
        <Select
          label="Check every"
          value={String(interval)}
          options={intervals.map((m) => ({
            value: String(m),
            label: intervalText(m),
          }))}
          error={err("interval_minutes")}
          onChange={(e) => setIntervalMin(Number(e.target.value))}
        />
        <Select
          label="Category"
          value={category}
          options={[
            { value: "", label: "None, let the category matching decide" },
            ...[
              ...new Set([...categories, ...(category ? [category] : [])]),
            ].map((c) => ({ value: c, label: c })),
          ]}
          hint="A rule can set another one"
          error={err("category")}
          onChange={(e) => setCategory(e.target.value)}
        />
        <Select
          label="Priority"
          value={priority}
          options={PRIORITIES}
          error={err("priority")}
          onChange={(e) => setPriority(e.target.value)}
        />
      </div>
      <div className="gz-set-switches">
        <Switch
          label="Enabled"
          checked={enabled}
          onChange={(e) => setEnabled(e.target.checked)}
        />
        <Switch
          label="Take the backlog on the first fetch"
          checked={backlog}
          onChange={(e) => setBacklog(e.target.checked)}
        />
        <p className="gz-set-note">
          Off, the first fetch only marks what the feed lists as seen. On, the
          items it lists are checked against the rules as if they were new, up
          to 100 per fetch.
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
          Check the feed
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
