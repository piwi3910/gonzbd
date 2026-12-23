import { useEffect, useMemo, useState, type FormEvent } from "react";
import { api, ApiError } from "../api/client.ts";
import type { Category } from "../api/types.ts";
import {
  Alert,
  Badge,
  Button,
  EmptyState,
  Icon,
  IconButton,
  Input,
  Modal,
  SegmentedControl,
  Select,
} from "../ds/index.ts";
import { formatBytes, formatNumber, formatPercent } from "../format.ts";
import { t } from "../i18n/index.ts";
import type { Indexer } from "../settings/indexers.ts";
import { PageHead } from "../shell/PageHead.tsx";
import { LoadingBlock } from "../states/States.tsx";
import { useToasts } from "../ui/toasts.tsx";
import {
  AGES,
  ageText,
  applyFilters,
  canSearch,
  categoryOptions,
  EMPTY_QUERY,
  NO_FILTERS,
  search,
  SIZES,
  isTorrent,
  sortHits,
  type Filters,
  type Hit,
  type IndexerOutcome,
  type Query,
  resultIndexers,
  type SearchKind,
  type SearchResponse,
  type SearchSource,
  type SortKey,
} from "./search.ts";
import "../queue/queue.css";
import "./search.css";

const message = (e: unknown) =>
  e instanceof ApiError
    ? e.detail
      ? `${e.message}: ${e.detail}`
      : e.message
    : e instanceof Error
      ? e.message
      : t("common.somethingWentWrong");

const PRIORITIES = (): { value: string; label: string }[] => [
  { value: "", label: t("search.priority.category") },
  { value: "-1", label: t("search.priority.low") },
  { value: "0", label: t("search.priority.normal") },
  { value: "1", label: t("search.priority.high") },
  { value: "2", label: t("search.priority.force") },
];

interface Health {
  checking?: boolean;
  /** The predicted share of articles the servers have, in percent. */
  health?: number | null;
  verdict?: string;
  error?: string;
}

/** One indexer's outcome of the last search, worded for a chip. */
function outcomeBadge(o: IndexerOutcome) {
  switch (o.status) {
    case "ok":
      return (
        <Badge tone="good">
          {t("search.indexer.ok", {
            name: o.name,
            count: formatNumber(o.count),
          })}
        </Badge>
      );
    case "limit":
      return (
        <Badge tone="warn" icon="clock">
          {t("search.indexer.limit", { name: o.name })}
        </Badge>
      );
    case "skipped":
      return (
        <Badge tone="neutral" icon="minus">
          {t("search.indexer.skipped", { name: o.name })}
        </Badge>
      );
    default:
      return (
        <Badge tone="bad" icon="triangle-alert">
          {t("search.indexer.error", { name: o.name })}
        </Badge>
      );
  }
}

/** Search the indexers and send a result to the queue (GONZBD-202). */
export function Search() {
  const { push, node: toasts } = useToasts();
  const [indexers, setIndexers] = useState<Indexer[] | null>(null);
  const [source, setSource] = useState<SearchSource>({ mode: "own" });
  const [categories, setCategories] = useState<Category[]>([]);
  const [query, setQuery] = useState<Query>(EMPTY_QUERY);
  const [filters, setFilters] = useState<Filters>(NO_FILTERS);
  const [sort, setSort] = useState<{ key: SortKey; asc: boolean }>({
    key: "age",
    asc: false,
  });
  const [res, setRes] = useState<SearchResponse | null>(null);
  const [busy, setBusy] = useState(false);
  const [error, setError] = useState("");
  const [addCategory, setAddCategory] = useState("");
  const [addPriority, setAddPriority] = useState("");
  const [health, setHealth] = useState<Record<string, Health>>({});
  const [added, setAdded] = useState<Record<string, string>>({});
  const [duplicate, setDuplicate] = useState<{
    hit: Hit;
    paused: boolean;
    detail: string;
  } | null>(null);

  useEffect(() => {
    api<{ indexers: Indexer[]; search?: SearchSource }>(
      "/api/v1/indexers",
    ).then(
      (r) => {
        setIndexers(r.indexers);
        if (r.search) setSource(r.search);
      },
      (e: unknown) => {
        setIndexers([]);
        setError(message(e));
      },
    );
    api<{ categories: Category[] }>("/api/v1/categories").then(
      (r) => setCategories(r.categories.filter((c) => c.name !== "*")),
      () => undefined,
    );
  }, []);

  const enabled = (indexers ?? []).filter((i) => i.enabled);
  /** Searches go to Prowlarr, which asks its own indexers (GONZBD-245). */
  const viaProwlarr = source.mode === "prowlarr";
  const usable = viaProwlarr || enabled.length > 0;
  const set = <K extends keyof Query>(k: K, v: Query[K]) =>
    setQuery((q) => ({ ...q, [k]: v }));

  async function run(e?: FormEvent) {
    e?.preventDefault();
    if (!canSearch(query) || busy) return;
    setBusy(true);
    setError("");
    setHealth({});
    setAdded({});
    try {
      const r = await search(query);
      setRes(r);
      setFilters(NO_FILTERS);
    } catch (err) {
      setRes(null);
      setError(message(err));
    } finally {
      setBusy(false);
    }
  }

  async function check(h: Hit) {
    setHealth((m) => ({ ...m, [h.id]: { checking: true } }));
    try {
      const r = await api<{
        checked: boolean;
        health: number | null;
        verdict: string;
        error?: string;
      }>(`/api/v1/indexers/results/${h.id}/health`, { method: "POST" });
      setHealth((m) => ({
        ...m,
        [h.id]: { health: r.health, verdict: r.verdict, error: r.error },
      }));
    } catch (err) {
      setHealth((m) => ({ ...m, [h.id]: { error: message(err) } }));
    }
  }

  async function add(h: Hit, paused: boolean, allow = false) {
    try {
      const r = await api<{ id: string; name: string; category: string }>(
        `/api/v1/indexers/results/${h.id}/add`,
        {
          method: "POST",
          body: {
            category: addCategory,
            priority: addPriority === "" ? null : Number(addPriority),
            paused,
            allow_duplicate: allow,
          },
        },
      );
      setAdded((m) => ({ ...m, [h.id]: r.id }));
      push({
        tone: "good",
        title: paused
          ? t("search.added.paused", { name: h.title })
          : t("search.added", { name: h.title }),
        body: r.category
          ? t("search.added.category", { category: r.category })
          : undefined,
      });
    } catch (err) {
      if (err instanceof ApiError && err.status === 409)
        setDuplicate({ hit: h, paused, detail: err.detail || err.message });
      else if (err instanceof ApiError && err.status === 410)
        push({
          tone: "warn",
          title: t("search.expired"),
          body: t("search.expired.body"),
        });
      else
        push({
          tone: "bad",
          title: t("search.addFailed", { name: h.title }),
          body: message(err),
        });
    }
  }

  const rows = useMemo(
    () =>
      sortHits(applyFilters(res?.results ?? [], filters), sort.key, sort.asc),
    [res, filters, sort],
  );
  const catOptions = useMemo(() => categoryOptions(res?.results ?? []), [res]);
  const failed = (res?.indexers ?? []).filter(
    (o) => o.status === "error" || o.status === "limit",
  );

  function sortBy(key: SortKey) {
    setSort((s) =>
      s.key === key ? { key, asc: !s.asc } : { key, asc: key === "title" },
    );
  }
  const ariaSort = (key: SortKey) =>
    sort.key !== key
      ? undefined
      : sort.asc
        ? ("ascending" as const)
        : ("descending" as const);

  const heads: {
    key: SortKey | null;
    label: string;
    align?: "right";
    width?: string;
  }[] = [
    { key: "title", label: t("search.col.title"), width: "32%" },
    { key: null, label: t("search.col.protocol") },
    { key: null, label: t("search.col.category") },
    { key: "size", label: t("search.col.size"), align: "right" },
    { key: "age", label: t("search.col.age"), align: "right" },
    { key: "grabs", label: t("search.col.grabs"), align: "right" },
    { key: "seeders", label: t("search.col.seeders"), align: "right" },
    { key: null, label: t("search.col.peers"), align: "right" },
    { key: null, label: t("search.col.indexer") },
  ];

  const typeOptions: { value: SearchKind; label: string }[] = [
    { value: "search", label: t("search.type.all") },
    { value: "tv", label: t("search.type.tv") },
    { value: "movie", label: t("search.type.movie") },
  ];

  return (
    <>
      <PageHead
        eyebrow={t("search.eyebrow")}
        title={t("search.title")}
        sub={
          indexers === null
            ? t("search.loading")
            : viaProwlarr
              ? t("search.sub.prowlarr", { name: source.name ?? "Prowlarr" })
              : t("search.sub", { count: enabled.length })
        }
      />
      {error && (
        <Alert tone="bad" title={t("search.error")}>
          {error}
        </Alert>
      )}
      {indexers !== null && !usable && (
        <section className="az-card gz-panel">
          <EmptyState
            icon="search"
            title={t("search.noIndexers.title")}
            description={t("search.noIndexers.body")}
            action={
              <a
                className="az-btn az-btn--secondary az-btn--sm"
                href="#/settings/indexers"
              >
                {t("search.noIndexers.action")}
              </a>
            }
          />
        </section>
      )}
      {usable && (
        <form
          className="az-card gz-panel gz-srch-form"
          onSubmit={(e) => void run(e)}
          aria-label={t("search.form.aria")}
        >
          <div className="gz-srch-row">
            <SegmentedControl
              aria-label={t("search.type.aria")}
              value={query.kind}
              onChange={(v) => set("kind", v as SearchKind)}
              options={typeOptions}
            />
            <div className="gz-srch-q">
              <Input
                type="search"
                icon="search"
                autoFocus
                aria-label={t("search.q.aria")}
                placeholder={
                  query.kind === "tv"
                    ? t("search.q.placeholder.tv")
                    : query.kind === "movie"
                      ? t("search.q.placeholder.movie")
                      : t("search.q.placeholder")
                }
                value={query.q}
                onChange={(e) => set("q", e.target.value)}
              />
            </div>
            <Button
              type="submit"
              icon="search"
              disabled={busy || !canSearch(query)}
            >
              {t("search.go")}
            </Button>
          </div>
          {query.kind === "tv" && (
            <div className="gz-srch-row gz-srch-ids">
              <Input
                label={t("search.season")}
                type="number"
                min={0}
                inputMode="numeric"
                value={query.season}
                onChange={(e) => set("season", e.target.value)}
              />
              <Input
                label={t("search.episode")}
                type="number"
                min={0}
                inputMode="numeric"
                value={query.episode}
                onChange={(e) => set("episode", e.target.value)}
              />
              <Input
                label={t("search.tvdb")}
                mono
                inputMode="numeric"
                value={query.tvdb}
                onChange={(e) => set("tvdb", e.target.value)}
              />
              <Input
                label={t("search.imdb")}
                mono
                placeholder="tt0944947"
                value={query.imdb}
                onChange={(e) => set("imdb", e.target.value)}
              />
            </div>
          )}
          {query.kind === "movie" && (
            <div className="gz-srch-row gz-srch-ids">
              <Input
                label={t("search.imdb")}
                mono
                placeholder="tt0113277"
                value={query.imdb}
                onChange={(e) => set("imdb", e.target.value)}
              />
            </div>
          )}
        </form>
      )}

      {busy && (
        <LoadingBlock label={t("search.searching")} cards={0} rows={5} />
      )}

      {!busy && res && (
        <>
          <div
            className="gz-srch-outcomes"
            role="status"
            aria-label={t("search.outcomes.aria")}
          >
            {res.indexers.map((o) => (
              <span key={o.id} title={o.error}>
                {outcomeBadge(o)}
              </span>
            ))}
          </div>
          {failed.length > 0 && (
            <Alert
              tone={viaProwlarr ? "bad" : "warn"}
              title={
                viaProwlarr
                  ? t("search.prowlarr.failed", {
                      name: source.name ?? "Prowlarr",
                    })
                  : t("search.partial.title")
              }
            >
              {failed.map((o) => `${o.name}: ${o.error ?? ""}`).join(" · ")}
            </Alert>
          )}
          <section className="az-card gz-tablecard" aria-labelledby="search-h">
            <h2 id="search-h" className="sr-only">
              {t("search.results.heading")}
            </h2>
            <div className="gz-toolbar gz-srch-filters">
              <div className="gz-filters">
                <div style={{ width: 150 }}>
                  <Select
                    size="sm"
                    aria-label={t("search.filter.category")}
                    value={filters.category}
                    onChange={(e) =>
                      setFilters((f) => ({ ...f, category: e.target.value }))
                    }
                    options={[
                      { value: "", label: t("search.filter.category.all") },
                      ...catOptions.map((c) => ({
                        value: String(c.id),
                        label: c.name,
                      })),
                    ]}
                  />
                </div>
                <div style={{ width: 150 }}>
                  <Select
                    size="sm"
                    aria-label={t("search.filter.indexer")}
                    value={filters.indexer}
                    onChange={(e) =>
                      setFilters((f) => ({ ...f, indexer: e.target.value }))
                    }
                    options={[
                      { value: "", label: t("search.filter.indexer.all") },
                      ...(viaProwlarr
                        ? resultIndexers(res.results)
                        : res.indexers
                      ).map((o) => ({
                        value: o.id,
                        label: o.name,
                      })),
                    ]}
                  />
                </div>
                <div style={{ width: 140 }}>
                  <Select
                    size="sm"
                    aria-label={t("search.filter.age")}
                    value={filters.age}
                    onChange={(e) =>
                      setFilters((f) => ({ ...f, age: e.target.value }))
                    }
                    options={[
                      { value: "", label: t("search.filter.age.any") },
                      ...AGES.map((d) => ({
                        value: String(d),
                        label: t("search.filter.age.within", { days: d }),
                      })),
                    ]}
                  />
                </div>
                <div style={{ width: 140 }}>
                  <Select
                    size="sm"
                    aria-label={t("search.filter.minSize")}
                    value={filters.minSize}
                    onChange={(e) =>
                      setFilters((f) => ({ ...f, minSize: e.target.value }))
                    }
                    options={[
                      { value: "", label: t("search.filter.minSize.any") },
                      ...SIZES.map((s) => ({
                        value: String(s),
                        label: t("search.filter.minSize.from", {
                          size: formatBytes(s),
                        }),
                      })),
                    ]}
                  />
                </div>
                <div style={{ width: 140 }}>
                  <Select
                    size="sm"
                    aria-label={t("search.filter.maxSize")}
                    value={filters.maxSize}
                    onChange={(e) =>
                      setFilters((f) => ({ ...f, maxSize: e.target.value }))
                    }
                    options={[
                      { value: "", label: t("search.filter.maxSize.any") },
                      ...SIZES.map((s) => ({
                        value: String(s),
                        label: t("search.filter.maxSize.upTo", {
                          size: formatBytes(s),
                        }),
                      })),
                    ]}
                  />
                </div>
              </div>
              <div className="gz-filters">
                <div style={{ width: 210 }}>
                  <Select
                    size="sm"
                    aria-label={t("search.addAs.category")}
                    value={addCategory}
                    onChange={(e) => setAddCategory(e.target.value)}
                    options={[
                      { value: "", label: t("search.addAs.auto") },
                      ...categories.map((c) => ({
                        value: c.name,
                        label: c.name,
                      })),
                    ]}
                  />
                </div>
                <div style={{ width: 230 }}>
                  <Select
                    size="sm"
                    aria-label={t("search.addAs.priority")}
                    value={addPriority}
                    onChange={(e) => setAddPriority(e.target.value)}
                    options={PRIORITIES()}
                  />
                </div>
              </div>
            </div>
            {rows.length === 0 ? (
              <p className="gz-none">
                {res.results.length === 0
                  ? t("search.none")
                  : t("search.noMatch", { count: res.results.length })}
              </p>
            ) : (
              <div className="gz-scroll">
                <table
                  className="az-table gz-t gz-srch-table"
                  style={{ width: "100%" }}
                >
                  <caption className="sr-only">
                    {t("search.results.heading")}
                  </caption>
                  <thead>
                    <tr>
                      {heads.map((h) => (
                        <th
                          key={h.label}
                          scope="col"
                          style={{ textAlign: h.align, width: h.width }}
                          aria-sort={h.key ? ariaSort(h.key) : undefined}
                        >
                          {h.key ? (
                            <button
                              type="button"
                              className="gz-sorthead"
                              onClick={() => sortBy(h.key!)}
                            >
                              {h.label}
                              {ariaSort(h.key) && (
                                <Icon
                                  name={
                                    ariaSort(h.key) === "descending"
                                      ? "arrow-down"
                                      : "arrow-up"
                                  }
                                  size={11}
                                />
                              )}
                            </button>
                          ) : (
                            h.label
                          )}
                        </th>
                      ))}
                      <th scope="col" style={{ textAlign: "right" }}>
                        <span className="sr-only">
                          {t("search.col.actions")}
                        </span>
                      </th>
                    </tr>
                  </thead>
                  <tbody>
                    {rows.map((h) => {
                      const hc = health[h.id];
                      return (
                        <tr key={h.id} data-result={h.id}>
                          <td>
                            <span className="az-table__primary gz-srch-title">
                              {h.title}
                            </span>
                            <small>
                              {hc && <HealthBadge h={hc} />}
                              {added[h.id] && (
                                <a href={`#/job/${added[h.id]}`}>
                                  {t("search.inQueue")}
                                </a>
                              )}
                              {h.details_url && (
                                <a
                                  href={h.details_url}
                                  target="_blank"
                                  rel="noopener noreferrer"
                                  aria-label={t("search.details.aria", {
                                    name: h.title,
                                  })}
                                >
                                  {t("search.details")}
                                </a>
                              )}
                            </small>
                          </td>
                          <td>
                            <Badge tone={isTorrent(h) ? "info" : "neutral"}>
                              {isTorrent(h)
                                ? t("search.protocol.torrent")
                                : t("search.protocol.usenet")}
                            </Badge>
                          </td>
                          <td>
                            {h.categories.length > 0 ? (
                              <span className="gz-chip">
                                {h.categories[0]!.name}
                              </span>
                            ) : (
                              "—"
                            )}
                          </td>
                          <td className="gz-mono gz-num">
                            {h.size > 0 ? formatBytes(h.size) : "—"}
                          </td>
                          <td className="gz-mono gz-num">
                            {ageText(h.published)}
                          </td>
                          <td className="gz-mono gz-num">
                            {h.grabs > 0 ? formatNumber(h.grabs) : "—"}
                          </td>
                          <td className="gz-mono gz-num">
                            {h.seeders !== undefined
                              ? formatNumber(h.seeders)
                              : "—"}
                          </td>
                          <td className="gz-mono gz-num">
                            {h.peers !== undefined
                              ? formatNumber(h.peers)
                              : "—"}
                          </td>
                          <td>{h.indexers.map((i) => i.name).join(", ")}</td>
                          <td style={{ textAlign: "right" }}>
                            <span className="gz-actions-cell">
                              {!isTorrent(h) && (
                                <IconButton
                                  icon="heart-pulse"
                                  label={t("search.check.aria", {
                                    name: h.title,
                                  })}
                                  disabled={hc?.checking}
                                  onClick={() => void check(h)}
                                />
                              )}
                              <IconButton
                                icon="pause"
                                label={t("search.addPaused.aria", {
                                  name: h.title,
                                })}
                                onClick={() => void add(h, true)}
                              />
                              <Button
                                size="sm"
                                icon="plus"
                                aria-label={t("search.add.aria", {
                                  name: h.title,
                                })}
                                onClick={() => void add(h, false)}
                              >
                                {t("search.add")}
                              </Button>
                            </span>
                          </td>
                        </tr>
                      );
                    })}
                  </tbody>
                </table>
              </div>
            )}
            {res.total > res.results.length && (
              <p className="gz-srch-more" role="status">
                {t("search.cut", {
                  shown: formatNumber(res.results.length),
                  total: formatNumber(res.total),
                })}
              </p>
            )}
          </section>
        </>
      )}

      {!busy && !res && usable && !error && (
        <section className="az-card gz-panel">
          <EmptyState
            icon="search"
            title={t("search.idle.title")}
            description={t("search.idle.body")}
          />
        </section>
      )}

      {duplicate && (
        <Modal
          title={t("search.duplicate.title")}
          description={duplicate.detail}
          onClose={() => setDuplicate(null)}
          actions={
            <>
              <Button
                variant="secondary"
                size="sm"
                onClick={() => setDuplicate(null)}
              >
                {t("common.cancel")}
              </Button>
              <Button
                size="sm"
                onClick={() => {
                  const d = duplicate;
                  setDuplicate(null);
                  void add(d.hit, d.paused, true);
                }}
              >
                {t("search.duplicate.addAnyway")}
              </Button>
            </>
          }
        >
          <p className="gz-set-note">{duplicate.hit.title}</p>
        </Modal>
      )}
      {toasts}
    </>
  );
}

/** The outcome of a health check before adding. */
function HealthBadge({ h }: { h: Health }) {
  if (h.checking)
    return <Badge tone="neutral">{t("search.health.checking")}</Badge>;
  if (h.error)
    return (
      <span title={h.error}>
        <Badge tone="warn" icon="triangle-alert">
          {t("search.health.failed")}
        </Badge>
      </span>
    );
  if (h.health === null || h.health === undefined)
    return <Badge tone="neutral">{t("search.health.unknown")}</Badge>;
  const share = h.health / 100;
  return (
    <Badge tone={share >= 0.95 ? "good" : share >= 0.8 ? "warn" : "bad"}>
      {t("search.health.value", { health: formatPercent(share) })}
    </Badge>
  );
}
