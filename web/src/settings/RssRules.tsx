import { useEffect, useState } from "react";
import { api, ApiError } from "../api/client.ts";
import {
  Alert,
  Badge,
  Button,
  Icon,
  IconButton,
  Input,
  Select,
  SettingsSection,
  Switch,
} from "../ds/index.ts";
import { t } from "../i18n/index.ts";
import { Box, LoadState, type Push } from "./common.tsx";
import { errorText } from "./helpers.ts";
import { useLoad } from "./hooks.ts";
import {
  ACTIONS,
  actionTone,
  blankRule,
  parseSize,
  PRIORITIES,
  ruleSets,
  ruleTests,
  sizeText,
  type RssFeed,
  type RssRule,
  type RuleAction,
} from "./rss.ts";

const syntax = () => t("settings.rssRules.syntax");

/** The editor of one rule. */
function RuleEditor({
  rule,
  feed,
  push,
  onClose,
  onSaved,
}: {
  rule: RssRule;
  feed: RssFeed;
  push: Push;
  onClose: () => void;
  onSaved: () => void;
}) {
  const isNew = !rule.id;
  const [action, setAction] = useState<RuleAction>(rule.action);
  const [name, setName] = useState(rule.name ?? "");
  const [title, setTitle] = useState(rule.title ?? "");
  const [category, setCategory] = useState(rule.category ?? "");
  const [min, setMin] = useState(sizeText(rule.size_min));
  const [max, setMax] = useState(sizeText(rule.size_max));
  const [age, setAge] = useState(
    rule.max_age_hours ? String(rule.max_age_hours) : "",
  );
  const [setCat, setSetCat] = useState(rule.set_category ?? "");
  const [setPrio, setSetPrio] = useState(
    rule.set_priority === null || rule.set_priority === undefined
      ? ""
      : String(rule.set_priority),
  );
  const [pause, setPause] = useState(rule.pause ?? false);
  const [errors, setErrors] = useState<Record<string, string>>({});
  const [error, setError] = useState("");
  const [busy, setBusy] = useState(false);
  const [categories, setCategories] = useState<string[]>([]);

  useEffect(() => {
    api<{ categories: { name: string }[] }>("/api/v1/categories").then(
      (r) =>
        setCategories(r.categories.map((c) => c.name).filter((n) => n !== "*")),
      () => undefined,
    );
  }, []);

  async function save() {
    const errs: Record<string, string> = {};
    const lo = min.trim() ? parseSize(min) : 0;
    const hi = max.trim() ? parseSize(max) : 0;
    if (lo === null) errs.size_min = t("settings.rssRules.sizeError");
    if (hi === null) errs.size_max = t("settings.rssRules.sizeError");
    const hours = age.trim() ? Number(age) : 0;
    if (!Number.isInteger(hours) || hours < 0)
      errs.max_age_hours = t("settings.rssRules.hoursError");
    if (Object.keys(errs).length > 0) {
      setErrors(errs);
      return;
    }
    setErrors({});
    setError("");
    setBusy(true);
    const accept = action === "accept";
    try {
      await api(
        isNew
          ? `/api/v1/rss/feeds/${feed.id}/rules`
          : `/api/v1/rss/feeds/${feed.id}/rules/${rule.id}`,
        {
          method: isNew ? "POST" : "PUT",
          body: {
            action,
            name,
            title: title.trim(),
            category: category.trim(),
            size_min: lo ?? 0,
            size_max: hi ?? 0,
            max_age_hours: hours,
            set_category: accept ? setCat : "",
            set_priority: accept && setPrio !== "" ? Number(setPrio) : null,
            pause: accept && pause,
          },
        },
      );
      push({
        tone: "good",
        title: isNew
          ? t("settings.rssRules.added")
          : t("settings.rssRules.saved"),
      });
      onSaved();
    } catch (e) {
      if (e instanceof ApiError && e.field)
        setErrors({ [e.field]: e.detail || e.message });
      else setError(errorText(e));
    } finally {
      setBusy(false);
    }
  }

  const err = (k: string) => errors[k];
  return (
    <SettingsSection
      title={
        isNew
          ? t("settings.rssRules.addTitle", { name: feed.name })
          : t("settings.rssRules.editTitle")
      }
      form
      footer={
        <>
          <span className="gz-grow" />
          <Button variant="secondary" size="sm" onClick={onClose}>
            {t("common.cancel")}
          </Button>
          <Button
            size="sm"
            icon="check"
            disabled={busy}
            onClick={() => void save()}
          >
            {t("settings.rssRules.saveRule")}
          </Button>
        </>
      }
    >
      {error && (
        <Alert tone="bad" title={t("settings.rssRules.saveFailed")}>
          {error}
        </Alert>
      )}
      <div className="gz-hook-grid">
        <Select
          label={t("settings.rssRules.action")}
          value={action}
          options={ACTIONS.map((a) => ({ value: a.value, label: a.label }))}
          hint={ACTIONS.find((a) => a.value === action)?.hint}
          error={err("action")}
          onChange={(e) => setAction(e.target.value as RuleAction)}
        />
        <Input
          label={t("settings.rssRules.name")}
          value={name}
          error={err("name")}
          placeholder={t("settings.rssRules.name.placeholder")}
          onChange={(e) => setName(e.target.value)}
        />
        <Input
          label={t("settings.rssRules.titleMatches")}
          mono
          value={title}
          error={err("title")}
          hint={syntax()}
          placeholder="*1080p*"
          onChange={(e) => setTitle(e.target.value)}
        />
        <Input
          label={t("settings.rssRules.categoryMatches")}
          mono
          value={category}
          error={err("category")}
          hint={t("settings.rssRules.categoryMatches.hint")}
          onChange={(e) => setCategory(e.target.value)}
        />
        <Input
          label={t("settings.rssRules.smallest")}
          mono
          value={min}
          error={err("size_min")}
          placeholder="500 MB"
          hint={t("settings.rssRules.smallest.hint")}
          onChange={(e) => setMin(e.target.value)}
        />
        <Input
          label={t("settings.rssRules.largest")}
          mono
          value={max}
          error={err("size_max")}
          placeholder="8 GB"
          onChange={(e) => setMax(e.target.value)}
        />
        <Input
          label={t("settings.rssRules.oldest")}
          mono
          inputMode="numeric"
          value={age}
          error={err("max_age_hours")}
          placeholder="48"
          hint={t("settings.rssRules.oldest.hint")}
          onChange={(e) => setAge(e.target.value)}
        />
      </div>
      {action === "accept" && (
        <>
          <p className="gz-set-note">{t("settings.rssRules.accepted")}</p>
          <div className="gz-hook-grid">
            <Select
              label={t("settings.rssRules.category")}
              value={setCat}
              options={[
                { value: "", label: t("settings.rssRules.category.feed") },
                ...[
                  ...new Set([...categories, ...(setCat ? [setCat] : [])]),
                ].map((c) => ({ value: c, label: c })),
              ]}
              error={err("set_category")}
              onChange={(e) => setSetCat(e.target.value)}
            />
            <Select
              label={t("settings.rssRules.priority")}
              value={setPrio}
              options={[
                { value: "", label: t("settings.rssRules.priority.feed") },
                ...PRIORITIES.filter((p) => p.value !== ""),
              ]}
              error={err("set_priority")}
              onChange={(e) => setSetPrio(e.target.value)}
            />
          </div>
          <Switch
            label={t("settings.rssRules.addPaused")}
            checked={pause}
            onChange={(e) => setPause(e.target.checked)}
          />
        </>
      )}
    </SettingsSection>
  );
}

/** The rules of a feed, in the order they run, with drag to reorder. */
export function RssRules({
  feed,
  push,
  viewer,
  onChanged,
}: {
  feed: RssFeed;
  push: Push;
  viewer: boolean;
  onChanged: () => void;
}) {
  const rules = useLoad<{ rules: RssRule[] }>(
    `/api/v1/rss/feeds/${feed.id}/rules`,
  );
  const [order, setOrder] = useState<RssRule[] | null>(null);
  const [editing, setEditing] = useState<RssRule | null>(null);
  const [dragging, setDragging] = useState<number | null>(null);
  const [over, setOver] = useState<number | null>(null);

  const fetched = rules.data;
  // The order shown while a reorder is saved; the server's list otherwise.
  const list = order ?? fetched?.rules ?? [];
  useEffect(() => setOrder(null), [fetched]);

  if (!fetched)
    return (
      <LoadState
        loading={rules.loading}
        error={rules.error}
        onRetry={rules.reload}
        what={t("settings.rssRules.what")}
      />
    );

  const changed = () => {
    rules.reload();
    onChanged();
  };

  async function move(from: number, to: number) {
    if (from === to) return;
    const next = [...list];
    const [item] = next.splice(from, 1);
    next.splice(to, 0, item!);
    setOrder(next);
    try {
      await api(`/api/v1/rss/feeds/${feed.id}/rules/order`, {
        method: "PUT",
        body: { ids: next.map((r) => r.id) },
      });
      onChanged();
    } catch (e) {
      push({
        tone: "bad",
        title: t("settings.rssRules.reorderFailed"),
        body: errorText(e),
      });
      rules.reload();
    }
  }

  async function remove(r: RssRule, i: number) {
    try {
      await api(`/api/v1/rss/feeds/${feed.id}/rules/${r.id}`, {
        method: "DELETE",
      });
      push({
        tone: "good",
        title: t("settings.rssRules.deleted", { n: i + 1 }),
      });
      changed();
    } catch (e) {
      push({
        tone: "bad",
        title: t("settings.rssRules.deleteFailed"),
        body: errorText(e),
      });
    }
  }

  return (
    <>
      <Box
        title={t("settings.rssRules.title", { name: feed.name })}
        sub={t("settings.rssRules.sub")}
        actions={
          <Button
            size="sm"
            icon="plus"
            disabled={viewer}
            onClick={() => setEditing(blankRule(feed.id))}
          >
            {t("settings.rssRules.addRule")}
          </Button>
        }
      >
        <div className="gz-set-box__scroll">
          <table
            className="az-table gz-t gz-set-table gz-set-fixed"
            style={{ width: "100%" }}
          >
            <caption className="sr-only">
              {t("settings.rssRules.caption", { name: feed.name })}
            </caption>
            <thead>
              <tr>
                <th scope="col" style={{ width: "4%" }}>
                  <span className="sr-only">
                    {t("settings.rssRules.col.drag")}
                  </span>
                </th>
                <th scope="col" style={{ width: "5%" }}>
                  #
                </th>
                <th scope="col" style={{ width: "12%" }}>
                  {t("settings.rssRules.col.action")}
                </th>
                <th scope="col" style={{ width: "45%" }}>
                  {t("settings.rssRules.col.matches")}
                </th>
                <th scope="col" style={{ width: "20%" }}>
                  {t("settings.rssRules.col.gets")}
                </th>
                <th scope="col" className="gz-right" style={{ width: "14%" }}>
                  <span className="sr-only">
                    {t("settings.rssRules.col.actions")}
                  </span>
                </th>
              </tr>
            </thead>
            <tbody>
              {list.map((r, i) => (
                <tr
                  key={r.id}
                  className="az-table__row--click"
                  draggable={!viewer}
                  data-dragging={dragging === i}
                  data-dragover={over === i && dragging !== i}
                  onClick={() => !viewer && setEditing(r)}
                  onDragStart={() => setDragging(i)}
                  onDragOver={(e) => {
                    if (dragging === null) return;
                    e.preventDefault();
                    setOver(i);
                  }}
                  onDrop={(e) => {
                    e.preventDefault();
                    if (dragging !== null) void move(dragging, i);
                    setDragging(null);
                    setOver(null);
                  }}
                  onDragEnd={() => {
                    setDragging(null);
                    setOver(null);
                  }}
                >
                  <td>
                    <span className="gz-set-draghandle" aria-hidden="true">
                      <Icon name="grip-vertical" size={14} />
                    </span>
                  </td>
                  <td className="gz-mono">{i + 1}</td>
                  <td>
                    <Badge tone={actionTone(r.action)}>
                      {ACTIONS.find((a) => a.value === r.action)?.label}
                    </Badge>
                  </td>
                  <td>
                    {r.name && (
                      <span className="az-table__primary">{r.name}</span>
                    )}
                    <small className="gz-mono">{ruleTests(r)}</small>
                  </td>
                  <td>
                    <span className="gz-rss-sets">{ruleSets(r) || "—"}</span>
                  </td>
                  <td className="gz-right" onClick={(e) => e.stopPropagation()}>
                    <span style={{ display: "inline-flex" }}>
                      <IconButton
                        icon="chevron-up"
                        label={t("settings.rssRules.moveUp", { n: i + 1 })}
                        disabled={viewer || i === 0}
                        onClick={() => void move(i, i - 1)}
                      />
                      <IconButton
                        icon="chevron-down"
                        label={t("settings.rssRules.moveDown", { n: i + 1 })}
                        disabled={viewer || i === list.length - 1}
                        onClick={() => void move(i, i + 1)}
                      />
                      <IconButton
                        icon="trash-2"
                        label={t("settings.rssRules.delete", { n: i + 1 })}
                        disabled={viewer}
                        onClick={() => void remove(r, i)}
                      />
                    </span>
                  </td>
                </tr>
              ))}
              <tr className="gz-rss-default">
                <td />
                <td className="gz-mono">·</td>
                <td>
                  <Badge>{t("settings.rssRules.ignore")}</Badge>
                </td>
                <td colSpan={3}>
                  <small>
                    {list.length === 0
                      ? t("settings.rssRules.defaultNoRules")
                      : t("settings.rssRules.default")}
                  </small>
                </td>
              </tr>
            </tbody>
          </table>
        </div>
      </Box>
      {editing && (
        <RuleEditor
          key={editing.id || "new"}
          rule={editing}
          feed={feed}
          push={push}
          onClose={() => setEditing(null)}
          onSaved={() => {
            setEditing(null);
            changed();
          }}
        />
      )}
    </>
  );
}
