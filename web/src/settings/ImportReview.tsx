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

const DUP_OPTIONS = [
  { value: "skip", label: "Skip, keep current" },
  { value: "replace", label: "Replace current" },
  { value: "add_second", label: "Add as a second entry" },
];

const KEY_SCOPE: Record<string, string> = {
  main: "Full access",
  nzb: "Add only",
};

const plural = (n: number, one: string, many = one + "s") =>
  `${n} ${n === 1 ? one : many}`;

function serverNote(s: ServerPlan): string {
  const bits = [s.tls ? "TLS" : "no TLS"];
  if (s.username) bits.push(`user ${s.username}`);
  if (s.role && s.role !== "primary") bits.push(`${s.role} role`);
  if (s.priority !== undefined) bits.push(`priority ${s.priority}`);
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
    const t = setTimeout(() => {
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
      clearTimeout(t);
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
            placeholder="Choose a folder"
            aria-label={`Maps to for ${p.from}`}
            onChange={(e) => onChange(e.target.value)}
          />
        </div>
      </td>
      <td>
        {!b ? (
          <Badge tone="warn" icon="triangle-alert">
            Not mapped
          </Badge>
        ) : (
          <Badge tone={b.tone} icon={b.icon}>
            {b.label}
            {check && check !== "pending" && check.free_bytes !== undefined
              ? ` · ${formatBytes(check.free_bytes)} free`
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

  const sub = (parts: ([number, string] | [number, string, string])[]) =>
    parts
      .filter(([n]) => n > 0)
      .map(([n, w, m]) => plural(n, w, m))
      .join(" · ") || "Nothing selected";

  return (
    <>
      <div className="gz-set-stats">
        <StatCard
          label="Will import"
          value={total}
          unit="settings"
          icon="circle-check"
          sub={sub([
            [importedServers.length, "server"],
            [keyCount, "key"],
            [importedCats.length, "category", "categories"],
            [importedFeeds.length, "RSS feed"],
            [importedSorters.length, "sorter"],
            [mapped.length, "path"],
          ])}
        />
        <StatCard
          label="Needs a decision"
          value={decisions}
          icon="triangle-alert"
          sub={
            decisions === 0
              ? "Nothing waits for you"
              : sub([
                  [
                    dupServers.filter(
                      (s) => servers.has(s.key) && actionOf(s) === "skip",
                    ).length,
                    "duplicate server",
                  ],
                  [unmapped, "path to map", "paths to map"],
                ])
          }
        />
        <StatCard
          label="Not supported"
          value={unsupportedTotal}
          icon="circle-x"
          sub={unsupportedSummary(rows) || "Everything is supported"}
        />
      </div>

      <Alert tone="warn" title="Apps using the API still point at SABnzbd">
        Importing the API key does not move them. After applying, change the
        host in each app to this one, or stop SABnzbd and give gonzbd its port.
      </Alert>
      {preview.warnings.map((w) => (
        <Alert key={w} tone="info">
          {w}
        </Alert>
      ))}
      {preview.conflicts.length > 0 && (
        <Alert tone="warn" title="Look at these before applying">
          {preview.conflicts.map((c) => `${c.subject}: ${c.detail}`).join(" ")}
        </Alert>
      )}

      {preview.servers.length > 0 && (
        <Box
          plain
          title="Servers"
          sub="Passwords stay masked; they are imported as they are"
        >
          <div
            className="gz-set-box__scroll"
            tabIndex={0}
            role="region"
            aria-label="Servers in the file"
          >
            <table
              className="az-table gz-t gz-set-table"
              style={{ width: "100%" }}
            >
              <caption className="sr-only">Servers in the file</caption>
              <thead>
                <tr>
                  <th scope="col" style={{ width: "5%" }}>
                    <span className="sr-only">Import</span>
                  </th>
                  <th scope="col" style={{ width: "30%" }}>
                    Server
                  </th>
                  <th scope="col" className="gz-right" style={{ width: "14%" }}>
                    Connections
                  </th>
                  <th scope="col" style={{ width: "22%" }}>
                    Status
                  </th>
                  <th scope="col" style={{ width: "29%" }}>
                    Action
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
                          aria-label={`Import server ${label}`}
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
                            Cannot import
                          </Badge>
                        ) : st === "new" ? (
                          <Badge tone="good" icon="plus">
                            New
                          </Badge>
                        ) : st === "duplicate" ? (
                          <Badge tone="warn" icon="copy">
                            Matches{" "}
                            {s.existing_name ?? s.duplicate_of ?? "a server"}
                          </Badge>
                        ) : (
                          <Badge tone="warn">
                            Changes {(s.changes ?? []).join(", ")}
                          </Badge>
                        )}
                      </td>
                      <td>
                        {!s.importable ? (
                          <span className="gz-set-err">
                            {s.problem ?? "cannot be imported"}
                          </span>
                        ) : st === "new" ? (
                          <span
                            style={{ fontSize: 12, color: "var(--az-muted)" }}
                          >
                            {s.role === "fallback"
                              ? `Add as fallback, priority ${s.priority ?? 1}`
                              : `Add as ${label}`}
                          </span>
                        ) : (
                          <div style={{ width: 220, maxWidth: "100%" }}>
                            <Select
                              size="sm"
                              aria-label={`Duplicate action for ${label}`}
                              options={DUP_OPTIONS}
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
          title="Paths"
          sub="SABnzbd's folders are from another machine or container. Map each to a folder gonzbd can write."
        >
          <div
            className="gz-set-box__scroll"
            tabIndex={0}
            role="region"
            aria-label="Folders to map"
          >
            <table
              className="az-table gz-t gz-set-table"
              style={{ width: "100%" }}
            >
              <caption className="sr-only">Folders to map</caption>
              <thead>
                <tr>
                  <th scope="col" style={{ width: "34%" }}>
                    SABnzbd path
                  </th>
                  <th scope="col" style={{ width: "40%" }}>
                    Maps to
                  </th>
                  <th scope="col" style={{ width: "26%" }}>
                    Check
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
            title="API keys"
            sub="Kept so apps using the API keep working once you change their host"
          >
            <div
              className="gz-set-box__scroll"
              tabIndex={0}
              role="region"
              aria-label="API keys in the file"
            >
              <table
                className="az-table gz-t gz-set-table"
                style={{ width: "100%" }}
              >
                <caption className="sr-only">API keys in the file</caption>
                <thead>
                  <tr>
                    <th scope="col" style={{ width: "5%" }}>
                      <span className="sr-only">Import</span>
                    </th>
                    <th scope="col" style={{ width: "30%" }}>
                      Key
                    </th>
                    <th scope="col" style={{ width: "30%" }}>
                      Scope
                    </th>
                    <th scope="col" style={{ width: "35%" }}>
                      Status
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
                              aria-label={`Import ${KEY_SCOPE[k.scope] ?? k.scope} key`}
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
                          <td>{KEY_SCOPE[k.scope] ?? k.scope}</td>
                          <td>
                            {st === "new" ? (
                              <Badge tone="good" icon="plus">
                                New
                              </Badge>
                            ) : st === "same" ? (
                              <Badge tone="outline">Same as current</Badge>
                            ) : (
                              <Badge tone="warn">Replaces current key</Badge>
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
          <Box plain title="Categories">
            <div
              className="gz-set-box__scroll"
              tabIndex={0}
              role="region"
              aria-label="Categories in the file"
            >
              <table
                className="az-table gz-t gz-set-table"
                style={{ width: "100%" }}
              >
                <caption className="sr-only">Categories in the file</caption>
                <thead>
                  <tr>
                    <th scope="col" style={{ width: "5%" }}>
                      <span className="sr-only">Import</span>
                    </th>
                    <th scope="col" style={{ width: "25%" }}>
                      Category
                    </th>
                    <th scope="col" style={{ width: "40%" }}>
                      Folder
                    </th>
                    <th scope="col" style={{ width: "30%" }}>
                      Status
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
                            aria-label={`Import category ${c.name}`}
                            checked={cats.has(c.name)}
                            onChange={() => toggle(cats, setCats, c.name)}
                          />
                        </td>
                        <td>
                          <span className="gz-chip">{c.name}</span>
                        </td>
                        <td>
                          <span className="gz-mono" style={{ fontSize: 12 }}>
                            {c.dir || "(complete folder)"}
                          </span>
                        </td>
                        <td>
                          {st === "new" ? (
                            <Badge tone="good" icon="plus">
                              New
                            </Badge>
                          ) : st === "same" ? (
                            <Badge tone="outline">Same as current</Badge>
                          ) : (
                            <Badge tone="warn">
                              Changes{" "}
                              {(c.changes ?? []).join(", ") || "the category"}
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
            title="RSS feeds"
            sub="Addresses are hidden here because they carry your indexer key. Feeds keep their on or off state, and what they list now is marked as seen, so nothing is downloaded when they first run."
          >
            <div
              className="gz-set-box__scroll"
              tabIndex={0}
              role="region"
              aria-label="RSS feeds in the file"
            >
              <table
                className="az-table gz-t gz-set-table"
                style={{ width: "100%" }}
              >
                <caption className="sr-only">RSS feeds in the file</caption>
                <thead>
                  <tr>
                    <th scope="col" style={{ width: "5%" }}>
                      <span className="sr-only">Import</span>
                    </th>
                    <th scope="col" style={{ width: "40%" }}>
                      Feed
                    </th>
                    <th scope="col" style={{ width: "15%" }}>
                      Rules
                    </th>
                    <th scope="col" style={{ width: "40%" }}>
                      Status
                    </th>
                  </tr>
                </thead>
                <tbody>
                  {preview.feeds.map((f: FeedPlan) => (
                    <tr key={f.key} className="az-table__row--click">
                      <td>
                        <Checkbox
                          aria-label={`Import feed ${f.name}`}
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
                            {`Already here as ${f.existing_name ?? "a feed"}`}
                          </Badge>
                        ) : (
                          <Badge tone="good" icon="plus">
                            {f.enabled ? "New" : "New, switched off"}
                          </Badge>
                        )}
                        {(f.not_imported ?? []).map((n) => (
                          <small key={n} className="gz-set-err">
                            {`Not imported, ${n}`}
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
            title="Sorting"
            sub="SABnzbd sorters become sorters here, in the same order. Here a sorter leaves jobs that another app adds through an API alone, unless you turn that on for it."
          >
            <div
              className="gz-set-box__scroll"
              tabIndex={0}
              role="region"
              aria-label="Sorters in the file"
            >
              <table
                className="az-table gz-t gz-set-table"
                style={{ width: "100%" }}
              >
                <caption className="sr-only">Sorters in the file</caption>
                <thead>
                  <tr>
                    <th scope="col" style={{ width: "5%" }}>
                      <span className="sr-only">Import</span>
                    </th>
                    <th scope="col" style={{ width: "40%" }}>
                      Sorter
                    </th>
                    <th scope="col" style={{ width: "15%" }}>
                      Categories
                    </th>
                    <th scope="col" style={{ width: "40%" }}>
                      Status
                    </th>
                  </tr>
                </thead>
                <tbody>
                  {sorterPlans.map((o: SorterPlan) => (
                    <tr key={o.key} className="az-table__row--click">
                      <td>
                        <Checkbox
                          aria-label={`Import sorter ${o.name}`}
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
                      <td>{(o.categories ?? []).join(", ") || "None"}</td>
                      <td>
                        {!o.importable ? (
                          <Badge tone="bad" icon="circle-x">
                            Not imported
                          </Badge>
                        ) : o.status === "duplicate" ? (
                          <Badge tone="outline">
                            {`Already here as ${o.existing_name ?? "a sorter"}`}
                          </Badge>
                        ) : (
                          <Badge tone="good" icon="plus">
                            {o.enabled ? "New" : "New, switched off"}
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
          title="Speed limit"
          sub={`SABnzbd limit ${preview.bandwidth.raw || "none"} becomes ${
            preview.bandwidth.bytes_per_second > 0
              ? formatSpeed(preview.bandwidth.bytes_per_second)
              : "no limit"
          }${
            preview.bandwidth.conflict
              ? ` (currently ${preview.bandwidth.current > 0 ? formatSpeed(preview.bandwidth.current) : "no limit"})`
              : ""
          }`}
        >
          <Checkbox
            label="Apply the speed limit"
            checked={bandwidth}
            onChange={(e) => setBandwidth(e.target.checked)}
          />
        </Box>
      )}

      <Box
        pad
        title="Not imported"
        sub="These SABnzbd settings have no gonzbd equivalent or are out of scope"
      >
        <div style={{ display: "flex", flexDirection: "column" }}>
          {rows.map((r) => (
            <div className="gz-set-kv" key={r.label}>
              <span>{r.count > 0 ? `${r.label} (${r.count})` : r.label}</span>
              <span>{r.reason}</span>
            </div>
          ))}
        </div>
        <details>
          <summary>All settings in the file ({preview.items.length})</summary>
          <table
            className="az-table gz-t gz-set-table"
            style={{ width: "100%" }}
          >
            <caption className="sr-only">
              Every SABnzbd setting and what happens to it
            </caption>
            <thead>
              <tr>
                <th scope="col">Setting</th>
                <th scope="col">Result</th>
                <th scope="col">Detail</th>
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
                      {it.status === "unsupported" ? "Not imported" : it.status}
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
        <Alert tone="bad" title="The import failed">
          {error}
        </Alert>
      )}
      <div className="az-card gz-set-endbar">
        <span className="gz-set-note">
          A backup of your current settings is made first and listed under
          Settings › Backup and import. Undo from there any time.
        </span>
        <span style={{ display: "flex", gap: 8 }}>
          <Button variant="ghost" size="sm" icon="arrow-left" onClick={onBack}>
            Back
          </Button>
          <Button
            size="sm"
            icon="check"
            disabled={busy || total === 0}
            onClick={() => void apply()}
          >
            {busy ? "Importing…" : `Apply ${plural(total, "setting")}`}
          </Button>
        </span>
      </div>
    </>
  );
}
