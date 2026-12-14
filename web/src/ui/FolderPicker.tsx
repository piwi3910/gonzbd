import { useEffect, useState } from "react";
import { createPortal } from "react-dom";
import { api } from "../api/client.ts";
import { Alert, Button, Icon, Input, Modal } from "../ds/index.ts";
import { formatBytes } from "../format.ts";
import { errorText } from "../settings/helpers.ts";

export interface FsListing {
  path: string;
  parent: string;
  fallback: boolean;
  dirs: { name: string; readable: boolean; writable: boolean }[];
  truncated: boolean;
  writable: boolean;
  free_bytes?: number;
  roots: { label: string; path: string }[];
}

/** The path of abs inside base, "" for base itself, or abs when it lies outside. */
export function relativeTo(base: string, abs: string): string {
  const b = base.replace(/\/+$/, "");
  if (abs === b || abs === "/") return abs === b ? "" : abs;
  return abs.startsWith(b + "/") ? abs.slice(b.length + 1) : abs;
}

const join = (dir: string, name: string) =>
  dir === "/" ? "/" + name : `${dir}/${name}`;

/** What the browser asks for first: the field's value, made absolute against base. */
function startPath(value: string, base?: string): string {
  if (value.startsWith("/")) return value;
  if (base && value) return join(base.replace(/\/+$/, "") || "/", value);
  return base ?? "";
}

function crumbs(path: string): { name: string; path: string }[] {
  const out = [{ name: "/", path: "/" }];
  let at = "";
  for (const part of path.split("/").filter(Boolean)) {
    at += "/" + part;
    out.push({ name: part, path: at });
  }
  return out;
}

/**
 * The server-side folder browser: a breadcrumb, the sub-folders of the folder
 * being looked at, Up, new folder, and "Select this folder". Only folders are
 * listed; the server never sends file names.
 */
export function FolderPicker({
  value,
  base,
  onPick,
  onClose,
}: {
  value: string;
  base?: string;
  onPick: (absolutePath: string) => void;
  onClose: () => void;
}) {
  const [want, setWant] = useState(() => startPath(value, base));
  const [listing, setListing] = useState<FsListing | null>(null);
  const [error, setError] = useState("");
  const [loading, setLoading] = useState(true);
  const [creating, setCreating] = useState(false);
  const [name, setName] = useState("");
  const [nameError, setNameError] = useState("");
  const [first] = useState(value);

  useEffect(() => {
    const ctl = new AbortController();
    setLoading(true);
    setError("");
    api<FsListing>(`/api/v1/fs/dirs?path=${encodeURIComponent(want)}`, {
      signal: ctl.signal,
    })
      .then((l) => {
        setListing(l);
        setLoading(false);
      })
      .catch((e: unknown) => {
        if (ctl.signal.aborted) return;
        setError(errorText(e));
        setLoading(false);
      });
    return () => ctl.abort();
  }, [want]);

  // Escape closes only this dialog, not the one the field sits in.
  useEffect(() => {
    const k = (e: KeyboardEvent) => {
      if (e.key !== "Escape") return;
      e.stopImmediatePropagation();
      onClose();
    };
    window.addEventListener("keydown", k, true);
    return () => window.removeEventListener("keydown", k, true);
  }, [onClose]);

  async function create() {
    if (!listing) return;
    setNameError("");
    try {
      const r = await api<{ path: string }>("/api/v1/fs/dirs", {
        method: "POST",
        body: { path: listing.path, name: name.trim() },
      });
      setCreating(false);
      setName("");
      setWant(r.path);
    } catch (e) {
      setNameError(errorText(e));
    }
  }

  const missing =
    !!listing?.fallback && first !== "" && want === startPath(first, base);
  const body = (
    <Modal
      title="Choose a folder"
      description="Folders on the server gonzbd runs on"
      width={560}
      onClose={onClose}
      actions={
        <>
          <Button variant="secondary" onClick={onClose}>
            Cancel
          </Button>
          <Button
            icon="check"
            disabled={!listing || loading}
            onClick={() => listing && onPick(listing.path)}
          >
            Select this folder
          </Button>
        </>
      }
    >
      <div className="gz-fp">
        <div className="gz-fp__bar">
          <Button
            size="sm"
            variant="secondary"
            icon="arrow-up"
            disabled={!listing?.parent}
            onClick={() => listing?.parent && setWant(listing.parent)}
          >
            Up
          </Button>
          {(listing?.roots ?? []).map((r) => (
            <Button
              key={r.path}
              size="sm"
              variant="ghost"
              icon={r.path === "/" ? "hard-drive" : "folder-root"}
              onClick={() => setWant(r.path)}
            >
              {r.label}
            </Button>
          ))}
          <Button
            size="sm"
            variant="ghost"
            icon="folder-plus"
            disabled={!listing?.writable}
            onClick={() => setCreating((c) => !c)}
          >
            New folder
          </Button>
        </div>
        <nav aria-label="Folder path" className="gz-fp__crumbs">
          {crumbs(listing?.path ?? "/").map((c, i, all) => (
            <span key={c.path} className="gz-fp__crumb">
              <button
                type="button"
                className="gz-fp__crumbbtn"
                aria-current={i === all.length - 1 ? "location" : undefined}
                onClick={() => setWant(c.path)}
              >
                {c.name}
              </button>
              {i > 0 && i < all.length - 1 && (
                <Icon name="chevron-right" size={12} />
              )}
              {i === 0 && all.length > 1 && (
                <Icon name="chevron-right" size={12} />
              )}
            </span>
          ))}
        </nav>
        {creating && (
          <form
            className="gz-fp__new"
            onSubmit={(e) => {
              e.preventDefault();
              if (name.trim()) void create();
            }}
          >
            <Input
              size="sm"
              mono
              aria-label="New folder name"
              placeholder="Folder name"
              value={name}
              error={nameError || undefined}
              autoFocus
              onChange={(e) => setName(e.target.value)}
            />
            <Button size="sm" type="submit" disabled={!name.trim()}>
              Create
            </Button>
          </form>
        )}
        {error && (
          <Alert tone="bad" title="Cannot open this folder">
            {error}
          </Alert>
        )}
        {missing && !error && (
          <Alert tone="warn" title="That folder does not exist yet">
            Showing the closest folder that does.
          </Alert>
        )}
        <ul className="gz-fp__list" aria-label="Folders" aria-busy={loading}>
          {loading && !listing && <li className="gz-fp__note">Loading…</li>}
          {listing && listing.dirs.length === 0 && !loading && (
            <li className="gz-fp__note">No folders in here</li>
          )}
          {listing?.dirs.map((d) => (
            <li key={d.name}>
              <button
                type="button"
                className="gz-fp__item"
                disabled={!d.readable}
                onClick={() => setWant(join(listing.path, d.name))}
              >
                <Icon name="folder" size={16} />
                <span className="gz-fp__name">{d.name}</span>
                {!d.readable ? (
                  <small>No access</small>
                ) : (
                  !d.writable && <small>Read-only</small>
                )}
              </button>
            </li>
          ))}
        </ul>
        {listing?.truncated && (
          <p className="gz-fp__meta">
            Showing the first {listing.dirs.length} folders. Type the path to
            reach others.
          </p>
        )}
        {listing && (
          <p className="gz-fp__meta">
            <span className="gz-mono">{listing.path}</span>
            {listing.free_bytes !== undefined &&
              ` · ${formatBytes(listing.free_bytes)} free`}
            {!listing.writable && " · gonzbd cannot write here"}
          </p>
        )}
      </div>
    </Modal>
  );
  // In a portal so the field's own dialog does not clip or scroll it.
  return createPortal(body, document.body);
}
