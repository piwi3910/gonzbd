import { formatDuration, formatList, formatSpeed } from "../format.ts";
import { en } from "../i18n/en/index.ts";
import { t, type PlainKey } from "../i18n/index.ts";
import { tlsClassLabel } from "../settings/verifyTls.ts";
import type { HealthCheck } from "./health.ts";

// The words of a system health finding. The server sends a code and the facts
// behind it (internal/syshealth), the interface writes the sentence in the
// language of the person. A finding with a code this build does not know shows
// the server's English title and detail.

type Facts = Record<string, unknown>;

const text = (v: unknown): string => (typeof v === "string" ? v : "");
const num = (v: unknown): number => (typeof v === "number" ? v : 0);
const strings = (v: unknown): string[] =>
  Array.isArray(v) ? v.map((x) => String(x)) : [];
const objects = (v: unknown): Facts[] =>
  Array.isArray(v) ? (v as Facts[]) : [];
const upperFirst = (s: string): string =>
  s.charAt(0).toLocaleUpperCase() + s.slice(1);

function folderName(role: string): string {
  switch (role) {
    case "incomplete":
      return t("diagnostics.health.folder.incomplete");
    case "complete":
      return t("diagnostics.health.folder.complete");
    default:
      return t("diagnostics.health.folder.temp");
  }
}

const folderAt = (role: unknown, path: unknown): string =>
  t("diagnostics.health.folderAt", {
    folder: folderName(text(role)),
    path: text(path),
  });

/** The title and the plain explanation of a finding, in the language in force. */
export function findingText(c: HealthCheck): { title: string; detail: string } {
  const p: Facts = c.params ?? {};
  const names = strings(p.names);
  const count = names.length;
  const list = formatList(names);
  switch (c.code) {
    case "servers_none":
      return {
        title: t("diagnostics.health.servers_none.title"),
        detail: t("diagnostics.health.servers_none.detail"),
      };
    case "servers_all_off":
      return {
        title: t("diagnostics.health.servers_all_off.title"),
        detail: t("diagnostics.health.servers_all_off.detail"),
      };
    case "servers_only_fallback":
      return {
        title: t("diagnostics.health.servers_only_fallback.title"),
        detail: t("diagnostics.health.servers_only_fallback.detail"),
      };
    case "servers_no_tls":
      return {
        title: t("diagnostics.health.servers_no_tls.title"),
        detail: t("diagnostics.health.servers_no_tls.detail", {
          names: list,
          count,
        }),
      };
    case "server_no_username":
      return {
        title: t("diagnostics.health.server_no_username.title"),
        detail: t("diagnostics.health.server_no_username.detail", {
          names: list,
          count,
        }),
      };
    case "server_few_connections":
      return {
        title: t("diagnostics.health.server_few_connections.title"),
        detail: t("diagnostics.health.server_few_connections.detail", {
          names: list,
          count,
          limit: num(p.limit),
        }),
      };
    case "server_low_retention":
      return {
        title: t("diagnostics.health.server_low_retention.title"),
        detail: t("diagnostics.health.server_low_retention.detail", {
          names: list,
          count,
          days: num(p.days),
        }),
      };
    case "tls_verify_off": {
      const classes = strings(p.classes).map((c) =>
        c === "indexers" || c === "webhooks" || c === "remote"
          ? tlsClassLabel(c)
          : c,
      );
      return {
        title: t("diagnostics.health.tls_verify_off.title"),
        detail: t("diagnostics.health.tls_verify_off.detail", {
          names: formatList(classes),
        }),
      };
    }
    case "backup_no_verify":
      return {
        title: t("diagnostics.health.backup_no_verify.title"),
        detail: t("diagnostics.health.backup_no_verify.detail", {
          names: list,
          count,
        }),
      };
    case "folders_overlap": {
      const pairs = objects(p.pairs).map((x) =>
        t("diagnostics.health.folderPair", {
          a: folderAt(x.a_role, x.a_path),
          b: folderAt(x.b_role, x.b_path),
        }),
      );
      return {
        title: t("diagnostics.health.folders_overlap.title"),
        detail: t("diagnostics.health.folders_overlap.detail", {
          pairs: upperFirst(pairs.join("; ")),
        }),
      };
    }
    case "folder_unwritable": {
      const items = objects(p.items).map((x) =>
        t("diagnostics.health.folderError", {
          folder: folderAt(x.role, x.path),
          error: text(x.error),
        }),
      );
      return {
        title: t("diagnostics.health.folder_unwritable.title"),
        detail: t("diagnostics.health.folder_unwritable.detail", {
          items: upperFirst(items.join("; ")),
        }),
      };
    }
    case "folder_very_slow":
      return {
        title: upperFirst(
          t("diagnostics.health.folder_very_slow.title", {
            folder: folderName(text(p.role)),
          }),
        ),
        detail: t("diagnostics.health.folder_very_slow.detail", {
          path: text(p.path),
          rate: formatSpeed(num(p.bytes_per_sec)),
        }),
      };
    case "folder_slow": {
      const line = num(p.line_bytes_per_sec);
      const facts = {
        path: text(p.path),
        rate: formatSpeed(num(p.bytes_per_sec)),
      };
      return {
        title: upperFirst(
          t("diagnostics.health.folder_slow.title", {
            folder: folderName(text(p.role)),
          }),
        ),
        detail:
          line > 0
            ? t("diagnostics.health.folder_slow.detailLine", {
                ...facts,
                line: formatSpeed(line),
              })
            : t("diagnostics.health.folder_slow.detail", facts),
      };
    }
    case "folders_split_filesystem":
      return {
        title: t("diagnostics.health.folders_split_filesystem.title"),
        detail: t("diagnostics.health.folders_split_filesystem.detail"),
      };
    case "hardlinks_split_filesystem":
      return {
        title: t("diagnostics.health.hardlinks_split_filesystem.title"),
        detail: t("diagnostics.health.hardlinks_split_filesystem.detail", {
          error: text(p.error),
        }),
      };
    case "connections_too_few": {
      const rate = formatSpeed(num(p.per_conn_bytes_per_sec));
      const basis = p.measured
        ? t("diagnostics.health.connections_too_few.measured", { rate })
        : t("diagnostics.health.connections_too_few.assumed", { rate });
      return {
        title: t("diagnostics.health.connections_too_few.title"),
        detail: t("diagnostics.health.connections_too_few.detail", {
          line: formatSpeed(num(p.line_bytes_per_sec)),
          total: t("diagnostics.health.connections", { count: num(p.total) }),
          basis,
          need: t("diagnostics.health.connections", { count: num(p.need) }),
        }),
      };
    }
    case "clock_unknown":
      return {
        title: t("diagnostics.health.clock_unknown.title"),
        detail: t("diagnostics.health.clock_unknown.detail", {
          error: text(p.error),
        }),
      };
    case "clock_off":
    case "clock_far_off": {
      const facts = {
        offset: formatDuration(num(p.seconds)),
        source: text(p.source),
      };
      return {
        title:
          c.code === "clock_off"
            ? t("diagnostics.health.clock_off.title")
            : t("diagnostics.health.clock_far_off.title"),
        detail: p.ahead
          ? t("diagnostics.health.clock.detailAhead", facts)
          : t("diagnostics.health.clock.detailBehind", facts),
      };
    }
  }
  return { title: c.title, detail: c.detail };
}

/** The label of the link to the setting that fixes a finding; the server's English label for a screen this build does not know. */
export function fixLabel(fix: { label: string; href: string }): string {
  switch (fix.href) {
    case "#/servers":
      return t("diagnostics.health.fix.servers");
    case "#/settings/storage":
      return t("diagnostics.health.fix.storage");
    case "#/settings/pp":
      return t("diagnostics.health.fix.pp");
    case "#/settings/backup":
      return t("diagnostics.health.fix.backup");
    case "#/settings/general":
      return t("diagnostics.health.fix.general");
    case "#/settings/network":
      return t("diagnostics.health.fix.network");
    case "#/diagnostics":
      return t("diagnostics.health.fix.speed");
  }
  return fix.label;
}

/** What a check looked at, for the line under the findings; the id itself for a check this build does not know. */
export function checkName(id: string): string {
  // i18n: diagnostics.health.check.*
  const key = `diagnostics.health.check.${id}`;
  return key in en ? t(key as PlainKey) : id;
}
