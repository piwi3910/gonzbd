import { useCallback, useEffect, useState } from "react";
import { api, ApiError } from "../api/client.ts";
import type {
  DebridAccount,
  DebridRule,
  DebridRuleTest,
  RuleKind,
} from "../api/types.ts";
import {
  Badge,
  Button,
  Checkbox,
  Input,
  Select,
  SettingsRow,
  SettingsSection,
  Switch,
} from "../ds/index.ts";
import { t } from "../i18n/index.ts";
import type { Push } from "./common.tsx";
import { errorText } from "./helpers.ts";

const GIB = 1024 * 1024 * 1024;
const KINDS: RuleKind[] = ["torrent_file", "magnet", "hoster_link"];

/** The usual route lists of a rule; any other list the API holds shows as "custom". */
const ROUTES: Record<string, string[]> = {
  "": [],
  anyway: ["debrid_cached", "debrid_uncached"],
  torrent: ["debrid_cached", "torrent"],
  refuse: ["debrid_cached", "refuse"],
};

const kindLabel = (k: string) =>
  k === "torrent_file"
    ? t("settings.debridRules.kind.torrent_file")
    : k === "magnet"
      ? t("settings.debridRules.kind.magnet")
      : t("settings.debridRules.kind.hoster_link");

const routeLabel = (r: string) =>
  r === "debrid"
    ? t("settings.debridRules.route.debrid")
    : r === "torrent"
      ? t("settings.debridRules.route.torrent")
      : t("settings.debridRules.route.refuse");

const cacheLabel = (c: string | undefined) =>
  c === "cached"
    ? t("settings.debridRules.cache.cached")
    : c === "not_cached"
      ? t("settings.debridRules.cache.not_cached")
      : c === "unknown"
        ? t("settings.debridRules.cache.unknown")
        : t("settings.debridRules.cache.any");

const list = (s: string): string[] =>
  s
    .split(",")
    .map((x) => x.trim())
    .filter(Boolean);

/** A size typed in GiB, in bytes; NaN when it is not a number of at least 0. */
const toBytes = (s: string): number => {
  const v = s.trim() === "" ? 0 : Number(s.replace(",", "."));
  return Number.isFinite(v) && v >= 0 ? Math.round(v * GIB) : NaN;
};
const fromBytes = (n: number | undefined): string =>
  n ? String(Math.round((n / GIB) * 100) / 100) : "";

const toSeconds = (s: string): number => {
  const v = s.trim() === "" ? 0 : Number(s.replace(",", "."));
  return Number.isFinite(v) && v >= 0 ? Math.round(v * 60) : NaN;
};
const fromSeconds = (n: number | undefined): string =>
  n ? String(Math.round((n / 60) * 100) / 100) : "";

type Send = "follow" | "accounts" | "direct";

interface Draft {
  index: number | null;
  id: string;
  name: string;
  enabled: boolean;
  categories: string;
  minSize: string;
  maxSize: string;
  indexers: string;
  trackers: string;
  kinds: RuleKind[];
  send: Send;
  accounts: string[];
  onlyCached: boolean;
  routes: string;
  wait: string;
}

const emptyDraft: Draft = {
  index: null,
  id: "",
  name: "",
  enabled: true,
  categories: "",
  minSize: "",
  maxSize: "",
  indexers: "",
  trackers: "",
  kinds: [],
  send: "follow",
  accounts: [],
  onlyCached: false,
  routes: "",
  wait: "",
};

function presetOf(routes: string[]): string {
  const key = routes.join(",");
  for (const [k, v] of Object.entries(ROUTES))
    if (v.join(",") === key) return k;
  return "custom";
}

function draftOf(r: DebridRule, index: number): Draft {
  const m = r.match ?? {};
  return {
    index,
    id: r.id ?? "",
    name: r.name,
    enabled: r.enabled,
    categories: (m.categories ?? []).join(", "),
    minSize: fromBytes(m.min_size),
    maxSize: fromBytes(m.max_size),
    indexers: (m.indexers ?? []).join(", "),
    trackers: (m.trackers ?? []).join(", "),
    kinds: m.kinds ?? [],
    send: r.direct
      ? "direct"
      : (r.accounts ?? []).length > 0
        ? "accounts"
        : "follow",
    accounts: r.accounts ?? [],
    onlyCached: !!r.only_when_cached,
    routes: presetOf(r.routes ?? []),
    wait: fromSeconds(r.uncached_max_wait),
  };
}

/**
 * The routing rules for debrid (GONZBD-294): an ordered list; the first rule whose conditions hold sends
 * a download to its accounts, with its steps, or to none. A download no rule matches follows its
 * category. Plain fields only: add, edit, order and remove rules, and test a sample download.
 */
export function DebridRules({ push }: { push: Push }) {
  const [rules, setRules] = useState<DebridRule[] | null>(null);
  const [wait, setWait] = useState("");
  const [accounts, setAccounts] = useState<DebridAccount[]>([]);
  const [draft, setDraft] = useState<Draft | null>(null);
  const [custom, setCustom] = useState<string[]>([]);
  const [nameError, setNameError] = useState("");
  const [unavailable, setUnavailable] = useState(false);
  const [sample, setSample] = useState({
    category: "",
    size: "",
    indexer: "",
    tracker: "",
    kind: "magnet",
  });
  const [result, setResult] = useState<DebridRuleTest | null>(null);

  const load = useCallback(
    () =>
      Promise.all([
        api<{ rules: DebridRule[]; uncached_max_wait: number }>(
          "/api/v1/settings/debrid-rules",
        ),
        api<{ accounts?: DebridAccount[] }>("/api/v1/settings/debrid-accounts"),
      ]).then(
        ([r, a]) => {
          setRules(r.rules);
          setWait(fromSeconds(r.uncached_max_wait));
          setAccounts(a.accounts ?? []);
        },
        (e: unknown) => {
          if (e instanceof ApiError && (e.status === 404 || e.status === 501))
            setUnavailable(true);
          else
            push({
              tone: "bad",
              title: t("settings.downloadsPane.couldNotLoad"),
              body: errorText(e),
            });
        },
      ),
    [push],
  );
  useEffect(() => {
    void load();
  }, [load]);

  const accountName = (id: string) =>
    accounts.find((a) => a.id === id)?.name ?? id;

  async function put(
    next: DebridRule[],
    defaultWait: number,
  ): Promise<boolean> {
    try {
      const r = await api<{ rules: DebridRule[]; uncached_max_wait: number }>(
        "/api/v1/settings/debrid-rules",
        {
          method: "PUT",
          body: { rules: next, uncached_max_wait: defaultWait },
        },
      );
      setRules(r.rules);
      setWait(fromSeconds(r.uncached_max_wait));
      setResult(null);
      return true;
    } catch (e) {
      push({
        tone: "bad",
        title: t("common.couldNotSave"),
        body: errorText(e),
      });
      return false;
    }
  }

  const defaultWait = () => {
    const s = toSeconds(wait);
    return Number.isNaN(s) ? 0 : s;
  };

  function ruleOf(d: Draft): DebridRule | null {
    if (!d.name.trim()) {
      setNameError(t("settings.debridRules.nameError"));
      return null;
    }
    const min = toBytes(d.minSize);
    const max = toBytes(d.maxSize);
    const w = toSeconds(d.wait);
    if (Number.isNaN(min) || Number.isNaN(max) || Number.isNaN(w)) {
      push({ tone: "bad", title: t("settings.debridRules.numberError") });
      return null;
    }
    setNameError("");
    const direct = d.send === "direct";
    const accts = d.send === "accounts" ? d.accounts.filter(Boolean) : [];
    return {
      ...(d.id ? { id: d.id } : {}),
      name: d.name.trim(),
      enabled: d.enabled,
      match: {
        categories: list(d.categories),
        min_size: min,
        max_size: max,
        indexers: list(d.indexers),
        trackers: list(d.trackers),
        kinds: d.kinds,
      },
      direct,
      accounts: accts,
      only_when_cached: !direct && d.onlyCached,
      routes: direct
        ? []
        : d.routes === "custom"
          ? (custom as DebridRule["routes"])
          : (ROUTES[d.routes] as DebridRule["routes"]),
      uncached_max_wait: w,
    };
  }

  async function saveRule() {
    if (!draft || !rules) return;
    const r = ruleOf(draft);
    if (!r) return;
    const next =
      draft.index === null
        ? [...rules, r]
        : rules.map((x, i) => (i === draft.index ? r : x));
    if (await put(next, defaultWait())) {
      setDraft(null);
      push({ tone: "good", title: t("settings.debridRules.saved") });
    }
  }

  async function move(i: number, by: number) {
    if (!rules) return;
    const next = [...rules];
    const [r] = next.splice(i, 1);
    next.splice(i + by, 0, r!);
    await put(next, defaultWait());
  }

  async function remove(i: number) {
    if (!rules) return;
    await put(
      rules.filter((_, j) => j !== i),
      defaultWait(),
    );
  }

  function edit(r: DebridRule, i: number) {
    setNameError("");
    setCustom(r.routes ?? []);
    setDraft(draftOf(r, i));
  }

  async function test() {
    const size = toBytes(sample.size);
    try {
      setResult(
        await api<DebridRuleTest>("/api/v1/settings/debrid-rules/test", {
          method: "POST",
          body: {
            sample: {
              category: sample.category.trim(),
              size: Number.isNaN(size) ? 0 : size,
              indexer: sample.indexer.trim(),
              trackers: list(sample.tracker),
              kind: sample.kind,
            },
          },
        }),
      );
    } catch (e) {
      push({
        tone: "bad",
        title: t("settings.debridRules.testBad"),
        body: errorText(e),
      });
    }
  }

  const summary = (r: DebridRule): string => {
    const m = r.match ?? {};
    const parts: string[] = [];
    if (m.categories?.length)
      parts.push(
        `${t("settings.debridRules.categories")}: ${m.categories.join(", ")}`,
      );
    if (m.min_size)
      parts.push(
        `${t("settings.debridRules.minSize")}: ${fromBytes(m.min_size)}`,
      );
    if (m.max_size)
      parts.push(
        `${t("settings.debridRules.maxSize")}: ${fromBytes(m.max_size)}`,
      );
    if (m.indexers?.length)
      parts.push(
        `${t("settings.debridRules.indexers")}: ${m.indexers.join(", ")}`,
      );
    if (m.trackers?.length)
      parts.push(
        `${t("settings.debridRules.trackers")}: ${m.trackers.join(", ")}`,
      );
    if (m.kinds?.length)
      parts.push(m.kinds.map((k) => kindLabel(k)).join(", "));
    if (r.direct) parts.push(t("settings.debridRules.send.direct"));
    else {
      if (r.accounts?.length)
        parts.push(r.accounts.map((a) => accountName(a)).join(" > "));
      if (r.only_when_cached) parts.push(t("settings.debridRules.onlyCached"));
    }
    return parts.join(" · ") || t("settings.debridRules.matchesAll");
  };

  const set = (patch: Partial<Draft>) =>
    setDraft((d) => (d ? { ...d, ...patch } : d));

  function setAccount(pos: number, id: string) {
    if (!draft) return;
    const next = [...draft.accounts];
    next[pos] = id;
    set({ accounts: next.filter(Boolean) });
  }

  if (unavailable) return null;
  const free = (pos: number) =>
    accounts.filter(
      (a) => !draft?.accounts.some((id, j) => id === a.id && j !== pos),
    );
  const selects = draft
    ? Math.min(draft.accounts.length + 1, Math.max(accounts.length, 1))
    : 0;
  const routeOptions = [
    { value: "", label: t("settings.debridRules.routes.follow") },
    {
      value: "anyway",
      label: t("settings.categoriesCard.debridPolicy.debrid"),
    },
    {
      value: "torrent",
      label: t("settings.categoriesCard.debridPolicy.torrent"),
    },
    {
      value: "refuse",
      label: t("settings.categoriesCard.debridPolicy.refuse"),
    },
    ...(draft?.routes === "custom"
      ? [
          {
            value: "custom",
            label: t("settings.categoriesCard.debridPolicy.custom"),
          },
        ]
      : []),
  ];

  return (
    <SettingsSection
      title={t("settings.debridRules.title")}
      description={t("settings.debridRules.description")}
      footer={
        <Button
          size="sm"
          variant="secondary"
          onClick={() =>
            rules &&
            void put(rules, defaultWait()).then(
              (ok) =>
                ok &&
                push({ tone: "good", title: t("settings.debridRules.saved") }),
            )
          }
        >
          {t("settings.debridRules.saveWait")}
        </Button>
      }
    >
      {rules !== null && rules.length === 0 && (
        <p className="gz-set-note">{t("settings.debridRules.none")}</p>
      )}
      {(rules ?? []).map((r, i) => (
        <SettingsRow key={r.id ?? i} label={r.name} description={summary(r)}>
          {!r.enabled && (
            <Badge tone="neutral">{t("settings.debridRules.off")}</Badge>
          )}
          <Button
            size="sm"
            variant="secondary"
            disabled={i === 0}
            aria-label={t("settings.debridRules.upAria", { name: r.name })}
            onClick={() => void move(i, -1)}
          >
            {t("settings.debridRules.up")}
          </Button>
          <Button
            size="sm"
            variant="secondary"
            disabled={i === rules!.length - 1}
            aria-label={t("settings.debridRules.downAria", { name: r.name })}
            onClick={() => void move(i, 1)}
          >
            {t("settings.debridRules.down")}
          </Button>
          <Button
            size="sm"
            variant="secondary"
            aria-label={t("settings.debridRules.editAria", { name: r.name })}
            onClick={() => edit(r, i)}
          >
            {t("settings.debridRules.edit")}
          </Button>
          <Button
            size="sm"
            variant="secondary"
            aria-label={t("settings.debridRules.removeAria", { name: r.name })}
            onClick={() => void remove(i)}
          >
            {t("settings.debridRules.remove")}
          </Button>
        </SettingsRow>
      ))}
      {draft === null ? (
        <Button
          size="sm"
          icon="plus"
          onClick={() => {
            setNameError("");
            setCustom([]);
            setDraft(emptyDraft);
          }}
        >
          {t("settings.debridRules.add")}
        </Button>
      ) : (
        <div
          className="gz-set-grid"
          role="form"
          aria-label={t("settings.debridRules.formAria")}
        >
          <Input
            label={t("settings.debridRules.name")}
            value={draft.name}
            error={nameError}
            onChange={(e) => set({ name: e.target.value })}
          />
          <Switch
            label={t("settings.debridRules.enabled")}
            checked={draft.enabled}
            onChange={(e) => set({ enabled: e.target.checked })}
          />
          <Input
            label={t("settings.debridRules.categories")}
            hint={t("settings.debridRules.list.hint")}
            value={draft.categories}
            onChange={(e) => set({ categories: e.target.value })}
          />
          <Input
            label={t("settings.debridRules.minSize")}
            mono
            inputMode="decimal"
            hint={t("settings.debridRules.size.hint")}
            value={draft.minSize}
            onChange={(e) => set({ minSize: e.target.value })}
          />
          <Input
            label={t("settings.debridRules.maxSize")}
            mono
            inputMode="decimal"
            value={draft.maxSize}
            onChange={(e) => set({ maxSize: e.target.value })}
          />
          <Input
            label={t("settings.debridRules.indexers")}
            hint={t("settings.debridRules.list.hint")}
            value={draft.indexers}
            onChange={(e) => set({ indexers: e.target.value })}
          />
          <Input
            label={t("settings.debridRules.trackers")}
            hint={t("settings.debridRules.trackers.hint")}
            value={draft.trackers}
            onChange={(e) => set({ trackers: e.target.value })}
          />
          <fieldset>
            <legend>{t("settings.debridRules.kinds")}</legend>
            {KINDS.map((k) => (
              <Checkbox
                key={k}
                label={kindLabel(k)}
                checked={draft.kinds.includes(k)}
                onChange={(e) =>
                  set({
                    kinds: e.target.checked
                      ? [...draft.kinds, k]
                      : draft.kinds.filter((x) => x !== k),
                  })
                }
              />
            ))}
          </fieldset>
          <Select
            label={t("settings.debridRules.send")}
            options={[
              {
                value: "follow",
                label: t("settings.debridRules.send.follow"),
              },
              {
                value: "accounts",
                label: t("settings.debridRules.send.accounts"),
              },
              {
                value: "direct",
                label: t("settings.debridRules.send.direct"),
              },
            ]}
            value={draft.send}
            onChange={(e) => set({ send: e.target.value as Send })}
          />
          {draft.send === "accounts" &&
            Array.from({ length: selects }, (_, pos) => (
              <Select
                key={pos}
                label={t("settings.debridRules.account", { n: pos + 1 })}
                options={[
                  { value: "", label: t("settings.debridRules.noAccount") },
                  ...free(pos).map((a) => ({ value: a.id, label: a.name })),
                ]}
                value={draft.accounts[pos] ?? ""}
                onChange={(e) => setAccount(pos, e.target.value)}
              />
            ))}
          {draft.send !== "direct" && (
            <>
              <Checkbox
                label={t("settings.debridRules.onlyCached")}
                hint={t("settings.debridRules.onlyCached.hint")}
                checked={draft.onlyCached}
                onChange={(e) => set({ onlyCached: e.target.checked })}
              />
              <Select
                label={t("settings.debridRules.routes")}
                options={routeOptions}
                value={draft.routes}
                onChange={(e) => set({ routes: e.target.value })}
              />
              <Input
                label={t("settings.debridRules.wait")}
                mono
                inputMode="decimal"
                hint={t("settings.debridRules.wait.hint")}
                value={draft.wait}
                onChange={(e) => set({ wait: e.target.value })}
              />
            </>
          )}
          <div>
            <Button size="sm" icon="check" onClick={() => void saveRule()}>
              {t("settings.debridRules.saveRule")}
            </Button>{" "}
            <Button
              size="sm"
              variant="secondary"
              onClick={() => setDraft(null)}
            >
              {t("settings.debridRules.cancel")}
            </Button>
          </div>
        </div>
      )}
      <Input
        label={t("settings.debridRules.defaultWait")}
        mono
        inputMode="decimal"
        hint={t("settings.debridRules.defaultWait.hint")}
        value={wait}
        onChange={(e) => setWait(e.target.value)}
      />
      <div
        className="gz-set-grid"
        role="form"
        aria-label={t("settings.debridRules.testTitle")}
      >
        <Input
          label={t("settings.debridRules.sample.category")}
          value={sample.category}
          onChange={(e) => setSample({ ...sample, category: e.target.value })}
        />
        <Input
          label={t("settings.debridRules.sample.size")}
          mono
          inputMode="decimal"
          value={sample.size}
          onChange={(e) => setSample({ ...sample, size: e.target.value })}
        />
        <Input
          label={t("settings.debridRules.sample.indexer")}
          value={sample.indexer}
          onChange={(e) => setSample({ ...sample, indexer: e.target.value })}
        />
        <Input
          label={t("settings.debridRules.sample.tracker")}
          value={sample.tracker}
          onChange={(e) => setSample({ ...sample, tracker: e.target.value })}
        />
        <Select
          label={t("settings.debridRules.kinds")}
          options={KINDS.map((k) => ({ value: k, label: kindLabel(k) }))}
          value={sample.kind}
          onChange={(e) => setSample({ ...sample, kind: e.target.value })}
        />
        <div>
          <Button size="sm" variant="secondary" onClick={() => void test()}>
            {t("settings.debridRules.test")}
          </Button>
        </div>
      </div>
      {result && (
        <div className="gz-set-note" data-testid="debrid-rule-result">
          <div>
            {result.rule
              ? t("settings.debridRules.result.rule", {
                  position: result.position + 1,
                  name: result.rule.name,
                })
              : result.source === "category"
                ? t("settings.debridRules.result.category")
                : t("settings.debridRules.result.none")}
          </div>
          {result.accounts.length > 0 && (
            <div>
              {t("settings.debridRules.result.accounts", {
                list: result.accounts.map((a) => accountName(a)).join(" > "),
              })}
            </div>
          )}
          {result.outcomes.map((o) => (
            <div key={o.cache ?? "any"}>
              {cacheLabel(o.cache)}: {routeLabel(o.route)}
              {o.wait
                ? ` (${t("settings.debridRules.result.wait", { minutes: Math.round(o.wait / 60) })})`
                : ""}
            </div>
          ))}
        </div>
      )}
    </SettingsSection>
  );
}
