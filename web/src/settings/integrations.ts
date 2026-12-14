/** GET and PUT /api/v1/settings/integrations (GONZBD-155). */
export interface PathMapping {
  from: string;
  to: string;
}

export interface IntegrationSettings {
  /** Failed jobs are listed as Failed in the SABnzbd API history. */
  report_failures: boolean;
  /** Rewrites SABnzbd API paths from gonzbd's prefix to the client's. */
  path_mappings: PathMapping[];
  /** Extra folders the API call addlocalfile may add NZB files from. */
  local_folders: string[];
}

const trimSlash = (p: string) => (p.length > 1 ? p.replace(/[/\\]+$/, "") : p);

/**
 * The "Path seen by the tool" row maps gonzbd's complete folder; every other
 * mapping is an extra row. Returns the client's prefix of the first one and
 * the rest.
 */
export function splitMappings(
  list: PathMapping[],
  completeDir: string,
): { primary: string; extras: PathMapping[] } {
  const dir = trimSlash(completeDir);
  const i = dir ? list.findIndex((m) => trimSlash(m.from) === dir) : -1;
  if (i < 0) return { primary: "", extras: list };
  return {
    primary: list[i]!.to,
    extras: list.filter((_, j) => j !== i),
  };
}

/** The list to save: the primary mapping first, then the extras that are filled in. */
export function joinMappings(
  primary: string,
  extras: PathMapping[],
  completeDir: string,
): PathMapping[] {
  const out: PathMapping[] = [];
  if (primary.trim() && completeDir)
    out.push({ from: completeDir, to: primary.trim() });
  for (const m of extras) {
    const from = m.from.trim();
    const to = m.to.trim();
    if (from || to) out.push({ from, to });
  }
  return out;
}
