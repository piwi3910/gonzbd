import { useMemo, useState } from "react";
import { Alert, Button, Checkbox, Icon, Spinner } from "../ds/index.ts";
import { formatBytes, formatList } from "../format.ts";
import { t } from "../i18n/index.ts";
import type { FilesState, TorrentPreviewFile } from "./actions.ts";

interface Node {
  name: string;
  path: string;
  /** Every file below this folder (the file itself for a file). */
  files: TorrentPreviewFile[];
  children: Node[];
  file?: TorrentPreviewFile;
}

/** The folders and files of the list, folders first and by name. */
function buildTree(files: TorrentPreviewFile[]): Node[] {
  const root: Node = { name: "", path: "", files: [], children: [] };
  for (const f of files) {
    let at = root;
    const parts = f.path.split("/");
    parts.forEach((part, i) => {
      at.files.push(f);
      const path = parts.slice(0, i + 1).join("/");
      let next = at.children.find((c) => c.path === path);
      if (!next) {
        next = { name: part, path, files: [], children: [] };
        at.children.push(next);
      }
      at = next;
    });
    at.files.push(f);
    at.file = f;
  }
  const order = (n: Node) => {
    n.children.sort(
      (a, b) =>
        Number(!!a.file) - Number(!!b.file) || a.name.localeCompare(b.name),
    );
    n.children.forEach(order);
  };
  order(root);
  return root.children;
}

const sum = (fs: TorrentPreviewFile[]) => fs.reduce((n, f) => n + f.size, 0);

export interface TorrentFilesProps {
  /** What the tree is called for a screen reader: the entry's name. */
  label: string;
  files: FilesState;
  onSelect: (selected: number[]) => void;
  /** Give up waiting: the torrent is added with every file the rules allow. */
  onSkip: () => void;
  onRetry: () => void;
}

/**
 * The files of one torrent in the Add download dialog (GONZBD-250): a tree with folders that fold, a
 * box per file and folder, the sizes, the selected total, select all and none, and the note about the
 * files the unwanted-extension rules left unselected. Before the list is there it shows the wait (a
 * magnet link has to ask the swarm), and when it cannot come it says why and what happens instead.
 */
export function TorrentFiles({
  label,
  files,
  onSelect,
  onSkip,
  onRetry,
}: TorrentFilesProps) {
  if (files.state === "idle" || files.state === "skipped") {
    return files.state === "skipped" ? (
      <p className="gz-tf-note">{t("add.files.skipped")}</p>
    ) : null;
  }
  if (files.state === "loading") {
    return (
      <div className="gz-tf" role="status">
        <span className="gz-tf-wait">
          <Spinner size={14} />
          {files.magnet
            ? t("add.files.loadingMagnet")
            : t("add.files.loadingFile")}
        </span>
        <Button size="sm" variant="ghost" onClick={onSkip}>
          {t("add.files.skip")}
        </Button>
      </div>
    );
  }
  if (files.state === "failed") {
    return (
      <div className="gz-tf">
        <Alert tone={files.refused ? "bad" : files.down ? "warn" : "info"}>
          {files.message} {files.refused ? "" : t("add.files.fallback")}
        </Alert>
        <Button size="sm" variant="ghost" onClick={onRetry}>
          {t("add.files.retry")}
        </Button>
      </div>
    );
  }
  return (
    <Tree
      label={label}
      preview={files.preview}
      selected={files.selected}
      onSelect={onSelect}
    />
  );
}

function Tree({
  label,
  preview,
  selected,
  onSelect,
}: {
  label: string;
  preview: Extract<FilesState, { state: "ready" }>["preview"];
  selected: number[];
  onSelect: (selected: number[]) => void;
}) {
  const tree = useMemo(() => buildTree(preview.files), [preview.files]);
  // A long list starts folded; a short one is shown whole.
  const [open, setOpen] = useState<Set<string>>(() =>
    preview.files.length <= 40
      ? new Set(
          preview.files.flatMap((f) =>
            f.path
              .split("/")
              .slice(0, -1)
              .map((_, i, a) => a.slice(0, i + 1).join("/")),
          ),
        )
      : new Set(),
  );
  const on = new Set(selected);
  const chosen = preview.files.filter((f) => on.has(f.index));
  const setMany = (fs: TorrentPreviewFile[], value: boolean) => {
    const next = new Set(on);
    for (const f of fs) {
      if (value) next.add(f.index);
      else next.delete(f.index);
    }
    onSelect([...next].sort((a, b) => a - b));
  };
  const toggle = (path: string) =>
    setOpen((cur) => {
      const next = new Set(cur);
      if (!next.delete(path)) next.add(path);
      return next;
    });

  // The files the rules refuse and the person has not taken back.
  const left = preview.files.filter((f) => f.unwanted && !on.has(f.index));
  const rule = preview.rules;

  const rows = (nodes: Node[], depth: number): React.ReactNode =>
    nodes.map((n) => {
      const picked = n.files.filter((f) => on.has(f.index)).length;
      const folder = !n.file;
      const expanded = open.has(n.path);
      return (
        <li
          key={n.path}
          role="treeitem"
          aria-expanded={folder ? expanded : undefined}
          aria-selected={picked === n.files.length}
        >
          <div className="gz-tf-row" style={{ paddingLeft: depth * 16 }}>
            {folder ? (
              <button
                type="button"
                className="gz-tf-fold"
                aria-label={t(expanded ? "add.files.hide" : "add.files.show", {
                  name: n.name,
                })}
                onClick={() => toggle(n.path)}
              >
                <Icon
                  name={expanded ? "chevron-down" : "chevron-right"}
                  size={14}
                />
              </button>
            ) : (
              <span className="gz-tf-fold" aria-hidden="true" />
            )}
            <Checkbox
              aria-label={t("add.files.select.aria", { name: n.name })}
              checked={picked === n.files.length}
              indeterminate={picked > 0 && picked < n.files.length}
              onChange={(e) => setMany(n.files, e.target.checked)}
            />
            <span className="gz-mono gz-tf-name" title={n.path}>
              {n.name}
            </span>
            <span className="gz-add-sub gz-tf-size">
              {formatBytes(sum(n.files))}
            </span>
          </div>
          {folder && expanded && (
            <ul role="group" className="gz-tf-list">
              {rows(n.children, depth + 1)}
            </ul>
          )}
        </li>
      );
    });

  return (
    <div className="gz-tf">
      <div className="gz-tf-head">
        <span className="gz-add-sub" aria-live="polite">
          {t("add.files.summary", {
            selected: chosen.length,
            total: preview.files.length,
            selectedSize: formatBytes(sum(chosen)),
            totalSize: formatBytes(preview.total),
          })}
        </span>
        <Button
          size="sm"
          variant="ghost"
          onClick={() => setMany(preview.files, true)}
        >
          {t("add.files.selectAll")}
        </Button>
        <Button
          size="sm"
          variant="ghost"
          onClick={() => setMany(preview.files, false)}
        >
          {t("add.files.selectNone")}
        </Button>
      </div>
      {left.length > 0 && rule && (
        <p className="gz-tf-note" role="note">
          {t(
            rule.mode === "allow"
              ? "add.files.unwanted.allow"
              : "add.files.unwanted.block",
            {
              count: left.length,
              extensions: rule.extensions.join(", "),
              names:
                formatList(left.slice(0, 3).map((f) => f.path)) +
                (left.length > 3 ? "…" : ""),
            },
          )}
        </p>
      )}
      {chosen.length === 0 && (
        <p className="gz-add-bad">{t("add.files.none")}</p>
      )}
      <ul
        role="tree"
        className="gz-tf-list gz-tf-tree"
        aria-label={t("add.files.tree.aria", { name: label })}
      >
        {rows(tree, 0)}
      </ul>
    </div>
  );
}
