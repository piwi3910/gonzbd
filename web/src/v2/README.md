# v2 building blocks

Shared pieces of the v2 pages. Import from `../v2/index.ts`; that also loads `v2.css`. The classes are
`gz2-*` (the artboards' `gz-*`, renamed so they never collide with the rules of the pages not rebuilt
yet). Tokens are the `--az-*` ones, so the light theme needs nothing of its own.

The floors the design review asked for are in the CSS and tested: text is never smaller than 12px, a
table row is at least 28px (36px at the comfortable density, 44px on a touch screen), a chip is at
least 28px high.

## Components

### `PageHeader`

Breadcrumbs, the page title (the page's one `h1`), a line of context and the page's actions.

```tsx
<PageHeader
  crumbs={[
    { label: "Gonzo", href: "#/overview" },
    { label: t("app.route.queue") },
  ]}
  title={t("app.route.queue")}
  sub="14 jobs"
  actions={
    <Button icon="plus" onClick={add}>
      Add
    </Button>
  }
/>
```

Props: `crumbs?: {label, href?}[]` (the last is the page), `title`, `sub?`, `actions?`.

### `Panel`

A card with an optional header. The unit of a page.

```tsx
<Panel title="Throughput" subtitle="MiB/s by protocol" actions={<SegmentedControl … />} flush>
  <LineChart … />
</Panel>
```

Props: `title?`, `subtitle?`, `actions?`, `flush?` (no padding, for a table), `className?`.

### `StatCard` and `StatStrip`

A compact figure; a strip puts several in one bordered card, as the top of the Overview.

```tsx
<StatStrip label="Totals">
  <StatCard
    label="Download"
    value="86.3"
    unit="MiB/s"
    sub="Usenet 61 · Torrent 18"
  />
  <StatCard
    label="Incomplete disk"
    value="88"
    unit="%"
    tone="warn"
    href="#/settings/storage"
  />
</StatStrip>
```

`StatCard` props: `label`, `value`, `unit?`, `sub?`, `icon?`, `tone?: "good" | "warn" | "bad"` (status only), `href?`, `card?` (own border outside a strip). Format speeds with `formatSpeed` / `<Speed>`, never "MB/s" by hand.

### `Grid` and `Col`

The twelve-column grid. A column takes `span` columns from 1280px, `md` from 768px to 1279px and `sm` below.

```tsx
<Grid>
  <Col span={8}>…throughput…</Col>
  <Col span={4}>…protocols…</Col>
</Grid>
```

`Col` props: `span` (1–12), `md?` (default: 12 for a span above 6, else double), `sm?` (default 12).

### `ProtocolChip`

The protocol of a job or source: icon and name, never a colour. Five kinds: `nzb` (Usenet), `torrent`, `debrid`, `http` (alias `web`), `remote`. An unknown or empty kind is an NZB.

```tsx
<ProtocolChip kind={job.source_kind} />
<ProtocolChip kind="torrent" iconOnly />   {/* a narrow column; the name is its text alternative */}
```

Also exported: `KINDS`, `KIND_ICON`, `asKind`, `ProtocolKind`.

### `StatePill`

One state as a badge, with a word and an icon or dot. The set is closed: the 13 job states, `seeding`, and the source states `healthy`, `slow`, `down`, `idle`, `disabled`. "Fetching metadata" and "at service" are stages, not states.

```tsx
<StatePill state={job.state} />
<StatePill state="healthy" />
```

Also exported: `pillLook(state)` (tone, icon, label), `SOURCE_STATES`, `PillState`.

### `FilterBar`

Toggle chips (buttons with `aria-pressed`), one chosen at a time or several (`multiple`).

```tsx
<FilterBar
  label="Protocol"
  value={kind}
  onChange={setKind}
  options={[
    { value: "all", label: "All", count: 14 },
    { value: "nzb", label: "Usenet", icon: "newspaper", count: 6 },
  ]}
/>
```

Props: `options: {value, label, icon?, count?}[]`, `label` (the group's name), `value`, `onChange`, `multiple?` (then `value` and `onChange` use string arrays).

### `SplitView`

A list with a detail pane at its right (Downloads, Sources, History). Below 1100px the pane replaces the list. Escape inside the pane or its close button calls `onClose`; focus then returns to the list.

```tsx
<SplitView list={<DataTable … />} detail={selected && <JobPanel job={selected} />} detailLabel="Job details" onClose={() => select(null)} />
```

Props: `list`, `detail?` (null closes), `detailLabel`, `onClose?`.

### `DataTable`

A compact table with column definitions, optional row activation (click, Enter, Space, arrow keys), optional checkbox selection and an `empty` fallback.

```tsx
<DataTable
  label="Downloads"
  rows={jobs}
  rowKey={(j) => j.id}
  columns={[
    { id: "name", header: "Name", cell: (j) => j.name },
    { id: "size", header: "Size", cell: (j) => formatBytes(j.bytes), align: "end", hideBelow: "md" },
  ]}
  activeKey={openId}
  onActivate={(j) => open(j.id)}
  selection={{ keys, onChange: setKeys }}
  rowLabel={(j) => j.name}
  empty={<EmptyBlock … />}
/>
```

Props: `columns: {id, header, cell, width?, align?, hideBelow?}[]`, `rows`, `rowKey`, `label`, `activeKey?`, `onActivate?`, `selection?`, `rowLabel?`, `empty?`, `density?`.

### `EmptyBlock`, `LoadingBlock`, `ErrorBlock`

The states of G2States for a list or a card.

```tsx
<EmptyBlock icon="server" title="No sources yet" description="…" action={<Button>Add a source</Button>} />
<LoadingBlock rows={4} />
<ErrorBlock message={t("…")} onRetry={reload} />
```

`ErrorBlock` takes the reason as a catalogue text built from a code and its params; a server sentence must not reach the screen.

### Density

`useDensity()` returns `"comfortable"` or `"compact"` (the user's preference; the page also carries it as `data-density` on `<html>`, which the CSS reads). `<DensityScope density="compact">` pins a part of the page; `DataTable` takes `density` too.

## Tests

`v2.test.tsx` covers each block, including the 12px and 28px floors of the stylesheet.
