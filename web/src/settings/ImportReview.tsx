import { useEffect, useMemo, useState } from "react";
import { api } from "../api/client.ts";
import {
  Alert,
  Badge,
  Button,
  Checkbox,
  Select,
  StatCard,
} from "../ds/index.ts";
import { formatSpeed, useSpeedMode } from "../format.ts";
import { t } from "../i18n/index.ts";
import { Box } from "./common.tsx";
import { errorText } from "./helpers.ts";
import {
  categoryStatus,
  cleanResult,
  keyStatus,
  serverStatus,
  unsupportedRows,
  unsupportedSummary,
  type Action,
  type CategoryPlan,
  type FeedPlan,
  type SorterPlan,
  type KeyPlan,
  type PathSuggestion,
  type Preview,
  type Result,
  type ServerPlan,
} from "./import.ts";
import { checkBadge, checkPath, type StorageCheck } from "./StorageSection.tsx";
import { formatBytes } from "../format.ts";
import { PathInput } from "../ui/PathInput.tsx";

const dupOptions = () => [
  { value: "skip", label: t("settings.importReview.dup.skip") },
  { value: "replace", label: t("settings.importReview.dup.replace") },
  { value: "add_second", label: t("settings.importReview.dup.addSecond") },
];

const keyScope = (scope: string): string =>
  scope === "main"
    ? t("settings.importReview.scope.main")
    : scope === "nzb"
      ? t("settings.importReview.scope.nzb")
      : scope;

type CountKey =
  | "settings.importReview.count.server"
  | "settings.importReview.count.key"
  | "settings.importReview.count.category"
  | "settings.importReview.count.feed"
  | "settings.importReview.count.sorter"
  | "settings.importReview.count.path"
  | "settings.importReview.count.duplicateServer"
  | "settings.importReview.count.pathToMap";

/** "3 servers": the amount in the plural form of the language. */
const counted = (key: CountKey, count: number): string => t(key, { count });

function serverNote(s: ServerPlan): string {
  const bits = [
    s.tls
      ? t("settings.importReview.note.tls")
      : t("settings.importReview.note.noTls"),
  ];
  if (s.username)
    bits.push(t("settings.importReview.note.user", { name: s.username }));
  if (s.role && s.role !== "primary")
    bits.push(t("settings.importReview.note.role", { role: s.role }));
  if (s.priority !== undefined)
    bits.push(t("settings.importReview.note.priority", { n: s.priority }));
  return bits.join(" · ");
}

function pathLabel(p: PathSuggestion): string {
  return p.role === "category" && p.name ? `${p.from} (${p.name})` : p.from;
}

/** The map-and-check row of one SABnzbd path. */
function PathRow({
  p,
  value,
  onChange,
}: {
  p: PathSuggestion;
  value: string;
  onChange: (v: string) => void;
}) {
  const [check, setCheck] = useState<StorageCheck | "pending" | null>(null);
  useEffect(() => {
    if (!value.trim()) {
      setCheck(null);
      return;
    }
    let off = false;
    setCheck("pending");
    const timer = setTimeout(() => {
      checkPath(value.trim()).then(
        (c) => !off && setCheck(c),
        (e: unknown) =>
          !off &&
          setCheck({
            path: value,
            exists: false,
            is_dir: false,
            writable: false,
            same_filesystem_as_incomplete: null,
            same_filesystem_as_complete: null,
            error: errorText(e),
          }),
      );
    }, 300);
    return () => {
      off = true;
      clearTimeout(timer);
    };
  }, [value]);
  const b = check ? checkBadge(check) : null;
  return (
    <tr className="az-table__row--click">
      <td>
        <span className="gz-mono" style={{ fontSize: 12 }}>
          {pathLabel(p)}
        </span>
        {p.reason && <small>{p.reason}</small>}
      </td>
      <td>
        <div style={{ width: 280, maxWidth: "100%" }}>
          <PathInput
            size="sm"
            mono
            value={value}
            placeholder={t("settings.importReview.path.placeholder")}
            aria-label={t("settings.importReview.path.mapsTo.aria", {
              path: p.from,
            })}
            onChange={(e) => onChange(e.target.value)}
          />
        </div>
      </td>
      <td>
        {!b ? (
          <Badge tone="warn" icon="triangle-alert">
            {t("settings.importReview.path.notMapped")}
          </Badge>
        ) : (
          <Badge tone={b.tone} icon={b.icon}>
            {b.label}
            {check && check !== "pending" && check.free_bytes !== undefined
              ? t("settings.importReview.path.free", {
                  size: formatBytes(check.free_bytes),
                })
              : ""}
          </Badge>
        )}
      </td>
    </tr>
  );
}

export function ImportReview({
  preview,
  onBack,
  onApplied,
}: {
  preview: Preview;
  onBack: () => void;
  onApplied: (r: Result) => void;
}) {
  useSpeedMode();
  const [servers, setServers] = useState(
    () =>
      new Set(preview.servers.filter((s) => s.importable).map((s) => s.key)),
  );
  const [serverAction, setServerAction] = useState<Record<string, Action>>({});
  const [cats, setCats] = useState(
    () =>
      new Set(preview.categories.filter((c) => c.selected).map((c) => c.name)),
  );
  const [feeds, setFeeds] = useState(
    () => new Set(preview.feeds.filter((f) => f.selected).map((f) => f.key)),
  );
  const sorterPlans = preview.sorters ?? [];
  const [sorters, setSorters] = useState(
    () => new Set(sorterPlans.filter((o) => o.selected).map((o) => o.key)),
  );
  const [keys, setKeys] = useState(
    () =>
      new Set(
        preview.api_keys
          .filter(
            (k) => k.present && (k.selected || keyStatus(k) === "changes"),
          )
          .map((k) => k.scope),
      ),
  );
  const [bandwidth, setBandwidth] = useState(
    () => preview.bandwidth?.selected ?? false,
  );
  const [map, setMap] = useState<Record<string, string>>(() =>
    Object.fromEntries(
      preview.path_suggestions.map((p) => [p.from, p.suggested]),
    ),
  );
  const [error, setError] = useState("");
  const [busy, setBusy] = useState(false);

  const suggestions = useMemo<PathSuggestion[]>(
    () =>
      preview.path_suggestions.length > 0
        ? preview.path_suggestions
        : preview.paths.map((p) => ({
            from: p.value,
            role: p.setting === "download_dir" ? "incomplete" : "complete",
            suggested: p.current ?? "",
            reason: p.target,
          })),
    [preview],
  );
  useEffect(() => {
    setMap((m) => {
      const next = { ...m };
      for (const p of suggestions) next[p.from] ??= p.suggested;
      return next;
    });
  }, [suggestions]);

  const toggle = (
    set: Set<string>,
    setter: (s: Set<string>) => void,
    k: string,
  ) => {
    const next = new Set(set);
    if (next.has(k)) next.delete(k);
    else next.add(k);
    setter(next);
  };

  const actionOf = (s: ServerPlan): Action => serverAction[s.key] ?? "skip";
  const dupServers = preview.servers.filter((s) => serverStatus(s) !== "new");
  const importedServers = preview.servers.filter(
    (s) =>
      servers.has(s.key) &&
      (serverStatus(s) === "new" || actionOf(s) !== "skip"),
  );
  const importedCats = preview.categories.filter((c) => cats.has(c.name));
  const importedFeeds = preview.feeds.filter((f) => feeds.has(f.key));
  const importedSorters = sorterPlans.filter((o) => sorters.has(o.key));
  const keyCount = preview.api_keys.filter((k) => keys.has(k.scope)).length;
  const mapped = suggestions.filter((p) => (map[p.from] ?? "").trim() !== "");
  const unmapped = suggestions.length - mapped.length;
  const total =
    importedServers.length +
    importedCats.length +
    importedFeeds.length +
    importedSorters.length +
    keyCount +
    mapped.length +
    (bandwidth ? 1 : 0);
  const rows = unsupportedRows(preview);
  const unsupportedTotal = rows.reduce((n, r) => n + r.count, 0);
  const decisions =
    dupServers.filter((s) => servers.has(s.key) && actionOf(s) === "skip")
      .length + unmapped;

  async function apply() {
    setBusy(true);
    setError("");
    const actions: Record<string, Action> = {};
    for (const s of dupServers)
      actions[`server:${s.key}`] = servers.has(s.key) ? actionOf(s) : "skip";
    for (const c of preview.categories)
      if (categoryStatus(c) !== "new")
        actions[`category:${c.name}`] = cats.has(c.name) ? "replace" : "skip";
    try {
      const result = await api<Result>("/api/v1/import/sabnzbd/apply", {
        method: "POST",
        body: {
          token: preview.token,
          servers: importedServers.map((s) => s.key),
          categories: importedCats.map((c) => c.name),
          feeds: importedFeeds.map((f) => f.key),
          sorters: importedSorters.map((o) => o.key),
          replace_api_keys: preview.api_keys.some(
            (k) => keys.has(k.scope) && keyStatus(k) === "changes",
          ),
          bandwidth: preview.bandwidth ? bandwidth : undefined,
          actions,
          path_map: mapped.map((p) => ({
            from: p.from,
            to: map[p.from]!.trim(),
          })),
        },
      });
      onApplied(cleanResult(result));
    } catch (e) {
      setError(errorText(e));
    } finally {
      setBusy(false);
    }
  }

  const sub = (parts: [number, CountKey][]) =>
    parts
      .filter(([n]) => n > 0)
      .map(([n, k]) => counted(k, n))
      .join(" · ") || t("settings.importReview.nothingSelected");

  return (
    <>
      <div className="gz-set-stats">
        <StatCard
          label={t("settings.importReview.stat.willImport")}
          value={total}
          unit={t("settings.importReview.stat.settings")}
          icon="circle-check"
          sub={sub([
            [importedServers.length, "settings.importReview.count.server"],
            [keyCount, "settings.importReview.count.key"],
            [importedCats.length, "settings.importReview.count.category"],
            [importedFeeds.length, "settings.importReview.count.feed"],
            [importedSorters.length, "settings.importReview.count.sorter"],
            [mapped.length, "settings.importReview.count.path"],
          ])}
        />
        <StatCard
          label={t("settings.importReview.stat.needsDecision")}
          value={decisions}
          icon="triangle-alert"
          sub={
            decisions === 0
              ? t("settings.importReview.stat.nothingWaits")
              : sub([
                  [
                    dupServers.filter(
                      (s) => servers.has(s.key) && actionOf(s) === "skip",
                    ).length,
                    "settings.importReview.count.duplicateServer",
                  ],
                  [unmapped, "settings.importReview.count.pathToMap"],
                ])
          }
        />
        <StatCard
          label={t("settings.importReview.stat.notSupported")}
          value={unsupportedTotal}
          icon="circle-x"
          sub={
            unsupportedSummary(rows) ||
            t("settings.importReview.stat.allSupported")
          }
        />
      </div>

      <Alert tone="warn" title={t("settings.importReview.stillSab.title")}>
        {t("settings.importReview.stillSab.body")}
      </Alert>
      {preview.warnings.map((w) => (
        <Alert key={w} tone="info">
          {w}
        </Alert>
      ))}
      {preview.conflicts.length > 0 && (
        <Alert tone="warn" title={t("settings.importReview.conflicts.title")}>
          {preview.conflicts.map((c) => `${c.subject}: ${c.detail}`).join(" ")}
        </Alert>
      )}

      {preview.servers.length > 0 && (
        <Box
          plain
          title={t("settings.importReview.servers.title")}
          sub={t("settings.importReview.servers.sub")}
        >
          <div
            className="gz-set-box__scroll"
            tabIndex={0}
            role="region"
            aria-label={t("settings.importReview.servers.aria")}
          >
            <table
              className="az-table gz-t gz-set-table"
              style={{ width: "100%" }}
            >
              <caption className="sr-only">
                {t("settings.importReview.servers.aria")}
              </caption>
              <thead>
                <tr>
                  <th scope="col" style={{ width: "5%" }}>
                    <span className="sr-only">
                      {t("settings.importReview.col.import")}
                    </span>
                  </th>
                  <th scope="col" style={{ width: "30%" }}>
                    {t("settings.importReview.col.server")}
                  </th>
                  <th scope="col" className="gz-right" style={{ width: "14%" }}>
                    {t("settings.importReview.col.connections")}
                  </th>
                  <th scope="col" style={{ width: "22%" }}>
                    {t("settings.importReview.col.status")}
                  </th>
                  <th scope="col" style={{ width: "29%" }}>
                    {t("settings.importReview.col.action")}
                  </th>
                </tr>
              </thead>
              <tbody>
                {preview.servers.map((s) => {
                  const st = serverStatus(s);
                  const label = s.name || s.host;
                  return (
                    <tr key={s.key} className="az-table__row--click">
                      <td>
                        <Checkbox
                          aria-label={t(
                            "settings.importReview.server.import.aria",
                            {
                              name: label,
                            },
                          )}
                          checked={servers.has(s.key)}
                          disabled={!s.importable}
                          onChange={() => toggle(servers, setServers, s.key)}
                        />
                      </td>
                      <td>
                        <span className="az-table__primary">
                          {s.host}:{s.port}
                        </span>
                        <small>{serverNote(s)}</small>
                      </td>
                      <td className="gz-right">
                        <span className="gz-mono" style={{ fontSize: 12 }}>
                          {s.max_conns ?? "—"}
                        </span>
                      </td>
                      <td>
                        {!s.importable ? (
                          <Badge tone="bad" icon="circle-x">
                            {t("settings.importReview.server.cannotImport")}
                          </Badge>
                        ) : st === "new" ? (
                          <Badge tone="good" icon="plus">
                            {t("settings.importReview.server.new")}
                          </Badge>
                        ) : st === "duplicate" ? (
                          <Badge tone="warn" icon="copy">
                            {t("settings.importReview.server.matches", {
                              name:
                                s.existing_name ??
                                s.duplicate_of ??
                                t(
                                  "settings.importReview.server.matches.fallback",
                                ),
                            })}
                          </Badge>
                        ) : (
                          <Badge tone="warn">
                            {t("settings.importReview.server.changes", {
                              list: (s.changes ?? []).join(", "),
                            })}
                          </Badge>
                        )}
                      </td>
                      <td>
                        {!s.importable ? (
                          <span className="gz-set-err">
                            {s.problem ??
                              t(
                                "settings.importReview.server.cannotBeImported",
                              )}
                          </span>
                        ) : st === "new" ? (
                          <span
                            style={{ fontSize: 12, color: "var(--az-muted)" }}
                          >
                            {s.role === "fallback"
                              ? t("settings.importReview.server.addFallback", {
                                  n: s.priority ?? 1,
                                })
                              : t("settings.importReview.server.addAs", {
                                  name: label,
                                })}
                          </span>
                        ) : (
                          <div style={{ width: 220, maxWidth: "100%" }}>
                            <Select
                              size="sm"
                              aria-label={t(
                                "settings.importReview.server.duplicate.aria",
                                { name: label },
                              )}
                              options={dupOptions()}
                              value={actionOf(s)}
                              onChange={(e) =>
                                setServerAction({
                                  ...serverAction,
                                  [s.key]: e.target.value as Action,
                                })
                              }
                            />
                          </div>
                        )}
                      </td>
                    </tr>
                  );
                })}
              </tbody>
            </table>
          </div>
        </Box>
      )}

      {suggestions.length > 0 && (
        <Box
          plain
          title={t("settings.importReview.paths.title")}
          sub={t("settings.importReview.paths.sub")}
        >
          <div
            className="gz-set-box__scroll"
            tabIndex={0}
            role="region"
            aria-label={t("settings.importReview.paths.aria")}
          >
            <table
              className="az-table gz-t gz-set-table"
              style={{ width: "100%" }}
            >
              <caption className="sr-only">
                {t("settings.importReview.paths.aria")}
              </caption>
              <thead>
                <tr>
                  <th scope="col" style={{ width: "34%" }}>
                    {t("settings.importReview.col.sabPath")}
                  </th>
                  <th scope="col" style={{ width: "40%" }}>
                    {t("settings.importReview.col.mapsTo")}
                  </th>
                  <th scope="col" style={{ width: "26%" }}>
                    {t("settings.importReview.col.check")}
                  </th>
                </tr>
              </thead>
              <tbody>
                {suggestions.map((p) => (
                  <PathRow
                    key={p.from}
                    p={p}
                    value={map[p.from] ?? ""}
                    onChange={(v) => setMap({ ...map, [p.from]: v })}
                  />
                ))}
              </tbody>
            </table>
          </div>
        </Box>
      )}

      <div className="gz-set-two">
        {preview.api_keys.some((k) => k.present) && (
          <Box
            plain
            title={t("settings.importReview.keys.title")}
            sub={t("settings.importReview.keys.sub")}
          >
            <div
              className="gz-set-box__scroll"
              tabIndex={0}
              role="region"
              aria-label={t("settings.importReview.keys.aria")}
            >
              <table
                className="az-table gz-t gz-set-table"
                style={{ width: "100%" }}
              >
                <caption className="sr-only">
                  {t("settings.importReview.keys.aria")}
                </caption>
                <thead>
                  <tr>
                    <th scope="col" style={{ width: "5%" }}>
                      <span className="sr-only">
                        {t("settings.importReview.col.import")}
                      </span>
                    </th>
                    <th scope="col" style={{ width: "30%" }}>
                      {t("settings.importReview.col.key")}
                    </th>
                    <th scope="col" style={{ width: "30%" }}>
                      {t("settings.importReview.col.scope")}
                    </th>
                    <th scope="col" style={{ width: "35%" }}>
                      {t("settings.importReview.col.status")}
                    </th>
                  </tr>
                </thead>
                <tbody>
                  {preview.api_keys
                    .filter((k) => k.present)
                    .map((k: KeyPlan) => {
                      const st = keyStatus(k);
                      return (
                        <tr key={k.scope} className="az-table__row--click">
                          <td>
                            <Checkbox
                              aria-label={t(
                                "settings.importReview.key.import.aria",
                                {
                                  scope: keyScope(k.scope),
                                },
                              )}
                              checked={keys.has(k.scope)}
                              onChange={() => toggle(keys, setKeys, k.scope)}
                            />
                          </td>
                          <td>
                            <span
                              className="gz-mono"
                              style={{ fontSize: 12, color: "var(--az-text)" }}
                            >
                              {k.scope === "nzb" ? "nzb_key" : "api_key"}{" "}
                              {k.value}
                            </span>
                          </td>
                          <td>{keyScope(k.scope)}</td>
                          <td>
                            {st === "new" ? (
                              <Badge tone="good" icon="plus">
                                {t("settings.importReview.server.new")}
                              </Badge>
                            ) : st === "same" ? (
                              <Badge tone="outline">
                                {t("settings.importReview.key.same")}
                              </Badge>
                            ) : (
                              <Badge tone="warn">
                                {t("settings.importReview.key.replaces")}
                              </Badge>
                            )}
                          </td>
                        </tr>
                      );
                    })}
                </tbody>
              </table>
            </div>
          </Box>
        )}
        {preview.categories.length > 0 && (
          <Box plain title={t("settings.importReview.categories.title")}>
            <div
              className="gz-set-box__scroll"
              tabIndex={0}
              role="region"
              aria-label={t("settings.importReview.categories.aria")}
            >
              <table
                className="az-table gz-t gz-set-table"
                style={{ width: "100%" }}
              >
                <caption className="sr-only">
                  {t("settings.importReview.categories.aria")}
                </caption>
                <thead>
                  <tr>
                    <th scope="col" style={{ width: "5%" }}>
                      <span className="sr-only">
                        {t("settings.importReview.col.import")}
                      </span>
                    </th>
                    <th scope="col" style={{ width: "25%" }}>
                      {t("settings.importReview.col.category")}
                    </th>
                    <th scope="col" style={{ width: "40%" }}>
                      {t("settings.importReview.col.folder")}
                    </th>
                    <th scope="col" style={{ width: "30%" }}>
                      {t("settings.importReview.col.status")}
                    </th>
                  </tr>
                </thead>
                <tbody>
                  {preview.categories.map((c: CategoryPlan) => {
                    const st = categoryStatus(c);
                    return (
                      <tr key={c.name} className="az-table__row--click">
                        <td>
                          <Checkbox
                            aria-label={t(
                              "settings.importReview.category.import.aria",
                              {
                                name: c.name,
                              },
                            )}
                            checked={cats.has(c.name)}
                            onChange={() => toggle(cats, setCats, c.name)}
                          />
                        </td>
                        <td>
                          <span className="gz-chip">{c.name}</span>
                        </td>
                        <td>
                          <span className="gz-mono" style={{ fontSize: 12 }}>
                            {c.dir ||
                              t(
                                "settings.importReview.category.completeFolder",
                              )}
                          </span>
                        </td>
                        <td>
                          {st === "new" ? (
                            <Badge tone="good" icon="plus">
                              {t("settings.importReview.server.new")}
                            </Badge>
                          ) : st === "same" ? (
                            <Badge tone="outline">
                              {t("settings.importReview.key.same")}
                            </Badge>
                          ) : (
                            <Badge tone="warn">
                              {t("settings.importReview.category.changes", {
                                list:
                                  (c.changes ?? []).join(", ") ||
                                  t(
                                    "settings.importReview.category.changes.fallback",
                                  ),
                              })}
                            </Badge>
                          )}
                        </td>
                      </tr>
                    );
                  })}
                </tbody>
              </table>
            </div>
          </Box>
        )}
        {preview.feeds.length > 0 && (
          <Box
            plain
            title={t("settings.importReview.feeds.title")}
            sub={t("settings.importReview.feeds.sub")}
          >
            <div
              className="gz-set-box__scroll"
              tabIndex={0}
              role="region"
              aria-label={t("settings.importReview.feeds.aria")}
            >
              <table
                className="az-table gz-t gz-set-table"
                style={{ width: "100%" }}
              >
                <caption className="sr-only">
                  {t("settings.importReview.feeds.aria")}
                </caption>
                <thead>
                  <tr>
                    <th scope="col" style={{ width: "5%" }}>
                      <span className="sr-only">
                        {t("settings.importReview.col.import")}
                      </span>
                    </th>
                    <th scope="col" style={{ width: "40%" }}>
                      {t("settings.importReview.col.feed")}
                    </th>
                    <th scope="col" style={{ width: "15%" }}>
                      {t("settings.importReview.col.rules")}
                    </th>
                    <th scope="col" style={{ width: "40%" }}>
                      {t("settings.importReview.col.status")}
                    </th>
                  </tr>
                </thead>
                <tbody>
                  {preview.feeds.map((f: FeedPlan) => (
                    <tr key={f.key} className="az-table__row--click">
                      <td>
                        <Checkbox
                          aria-label={t(
                            "settings.importReview.feed.import.aria",
                            {
                              name: f.name,
                            },
                          )}
                          checked={feeds.has(f.key)}
                          onChange={() => toggle(feeds, setFeeds, f.key)}
                        />
                      </td>
                      <td>
                        <span className="az-table__primary">{f.name}</span>
                        <small>
                          <span className="gz-mono gz-set-url" title={f.url}>
                            {f.url}
                          </span>
                        </small>
                      </td>
                      <td>{(f.rules ?? []).length}</td>
                      <td>
                        {f.status === "duplicate" ? (
                          <Badge tone="outline">
                            {t("settings.importReview.feed.alreadyHere", {
                              name:
                                f.existing_name ??
                                t(
                                  "settings.importReview.feed.alreadyHere.fallback",
                                ),
                            })}
                          </Badge>
                        ) : (
                          <Badge tone="good" icon="plus">
                            {f.enabled
                              ? t("settings.importReview.feed.new")
                              : t("settings.importReview.feed.newOff")}
                          </Badge>
                        )}
                        {(f.not_imported ?? []).map((n) => (
                          <small key={n} className="gz-set-err">
                            {t("settings.importReview.feed.notImported", {
                              reason: n,
                            })}
                          </small>
                        ))}
                      </td>
                    </tr>
                  ))}
                </tbody>
              </table>
            </div>
          </Box>
        )}
        {sorterPlans.length > 0 && (
          <Box
            plain
            title={t("settings.importReview.sort.title")}
            sub={t("settings.importReview.sort.sub")}
          >
            <div
              className="gz-set-box__scroll"
              tabIndex={0}
              role="region"
              aria-label={t("settings.importReview.sort.aria")}
            >
              <table
                className="az-table gz-t gz-set-table"
                style={{ width: "100%" }}
              >
                <caption className="sr-only">
                  {t("settings.importReview.sort.aria")}
                </caption>
                <thead>
                  <tr>
                    <th scope="col" style={{ width: "5%" }}>
                      <span className="sr-only">
                        {t("settings.importReview.col.import")}
                      </span>
                    </th>
                    <th scope="col" style={{ width: "40%" }}>
                      {t("settings.sorting.col.sorter")}
                    </th>
                    <th scope="col" style={{ width: "15%" }}>
                      {t("settings.sorting.col.categories")}
                    </th>
                    <th scope="col" style={{ width: "40%" }}>
                      {t("settings.importReview.col.status")}
                    </th>
                  </tr>
                </thead>
                <tbody>
                  {sorterPlans.map((o: SorterPlan) => (
                    <tr key={o.key} className="az-table__row--click">
                      <td>
                        <Checkbox
                          aria-label={t(
                            "settings.importReview.sort.import.aria",
                            {
                              name: o.name,
                            },
                          )}
                          checked={sorters.has(o.key)}
                          disabled={!o.importable}
                          onChange={() => toggle(sorters, setSorters, o.key)}
                        />
                      </td>
                      <td>
                        <span className="az-table__primary">{o.name}</span>
                        <small>
                          <span className="gz-mono gz-set-url" title={o.format}>
                            {o.format}
                          </span>
                        </small>
                      </td>
                      <td>
                        {(o.categories ?? []).join(", ") || t("common.none")}
                      </td>
                      <td>
                        {!o.importable ? (
                          <Badge tone="bad" icon="circle-x">
                            {t("settings.importReview.notImported.title")}
                          </Badge>
                        ) : o.status === "duplicate" ? (
                          <Badge tone="outline">
                            {t("settings.importReview.feed.alreadyHere", {
                              name:
                                o.existing_name ??
                                t(
                                  "settings.importReview.sort.alreadyHere.fallback",
                                ),
                            })}
                          </Badge>
                        ) : (
                          <Badge tone="good" icon="plus">
                            {o.enabled
                              ? t("settings.importReview.feed.new")
                              : t("settings.importReview.feed.newOff")}
                          </Badge>
                        )}
                        {o.problem && (
                          <small className="gz-set-err">{o.problem}</small>
                        )}
                      </td>
                    </tr>
                  ))}
                </tbody>
              </table>
            </div>
          </Box>
        )}
      </div>

      {preview.bandwidth && (
        <Box
          pad
          title={t("settings.importReview.speed.title")}
          sub={t(
            preview.bandwidth.conflict
              ? "settings.importReview.speed.subCurrent"
              : "settings.importReview.speed.sub",
            {
              raw:
                preview.bandwidth.raw || t("settings.importReview.speed.none"),
              limit:
                preview.bandwidth.bytes_per_second > 0
                  ? formatSpeed(preview.bandwidth.bytes_per_second)
                  : t("settings.importReview.speed.noLimit"),
              current:
                preview.bandwidth.current > 0
                  ? formatSpeed(preview.bandwidth.current)
                  : t("settings.importReview.speed.noLimit"),
            },
          )}
        >
          <Checkbox
            label={t("settings.importReview.speed.apply")}
            checked={bandwidth}
            onChange={(e) => setBandwidth(e.target.checked)}
          />
        </Box>
      )}

      <Box
        pad
        title={t("settings.importReview.notImported.title")}
        sub={t("settings.importReview.notImported.sub")}
      >
        <div style={{ display: "flex", flexDirection: "column" }}>
          {rows.map((r) => (
            <div className="gz-set-kv" key={r.label}>
              <span>
                {r.count > 0
                  ? t("settings.importReview.notImported.row", {
                      label: r.label,
                      count: r.count,
                    })
                  : r.label}
              </span>
              <span>{r.reason}</span>
            </div>
          ))}
        </div>
        <details>
          <summary>
            {t("settings.importReview.all.summary", {
              count: preview.items.length,
            })}
          </summary>
          <table
            className="az-table gz-t gz-set-table"
            style={{ width: "100%" }}
          >
            <caption className="sr-only">
              {t("settings.importReview.all.caption")}
            </caption>
            <thead>
              <tr>
                <th scope="col">{t("settings.importReview.col.setting")}</th>
                <th scope="col">{t("settings.importReview.col.result")}</th>
                <th scope="col">{t("settings.importReview.col.detail")}</th>
              </tr>
            </thead>
            <tbody>
              {preview.items.map((it, i) => (
                <tr key={`${it.area}-${it.name}-${it.setting}-${i}`}>
                  <td>
                    {it.name ? `${it.name}: ` : ""}
                    {it.setting}
                  </td>
                  <td>
                    <Badge
                      tone={
                        it.status === "supported"
                          ? "good"
                          : it.status === "changed"
                            ? "warn"
                            : "outline"
                      }
                    >
                      {it.status === "unsupported"
                        ? t("settings.importReview.notImported.title")
                        : it.status === "supported"
                          ? t("settings.importReview.item.supported")
                          : t("settings.importReview.item.changed")}
                    </Badge>
                  </td>
                  <td>
                    {[it.value, it.target, it.reason]
                      .filter(Boolean)
                      .join(" · ")}
                  </td>
                </tr>
              ))}
            </tbody>
          </table>
        </details>
      </Box>

      {error && (
        <Alert tone="bad" title={t("settings.importReview.failed")}>
          {error}
        </Alert>
      )}
      <div className="az-card gz-set-endbar">
        <span className="gz-set-note">
          {t("settings.importReview.endNote")}
        </span>
        <span style={{ display: "flex", gap: 8 }}>
          <Button variant="ghost" size="sm" icon="arrow-left" onClick={onBack}>
            {t("common.back")}
          </Button>
          <Button
            size="sm"
            icon="check"
            disabled={busy || total === 0}
            onClick={() => void apply()}
          >
            {busy
              ? t("settings.importReview.importing")
              : t("settings.importReview.apply", { count: total })}
          </Button>
        </span>
      </div>
    </>
  );
}
