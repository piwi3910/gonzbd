import { t } from "../i18n/index.ts";

// The words of a speed test refusal or failure. The server sends a code and its
// parameters (internal/syshealth), the interface writes the sentence in the
// language of the person. A code this build does not know gives null, and the
// caller shows the server's English text instead.

type Params = Record<string, unknown> | undefined;

const text = (v: unknown): string => (typeof v === "string" ? v : "");

/** Why a request failed, as a short phrase. */
function reasonText(r: unknown): string {
  switch (text(r)) {
    case "timeout":
      return t("diagnostics.speed.reason.timeout");
    case "dns_failed":
      return t("diagnostics.speed.reason.dns_failed");
    case "connection_refused":
      return t("diagnostics.speed.reason.connection_refused");
    case "tls_failed":
      return t("diagnostics.speed.reason.tls_failed");
    case "connection_lost":
      return t("diagnostics.speed.reason.connection_lost");
    case "auth_failed":
      return t("diagnostics.speed.reason.auth_failed");
    case "blocked_address":
      return t("diagnostics.speed.reason.blocked_address");
    case "articles_missing":
      return t("diagnostics.speed.reason.articles_missing");
    default:
      return t("diagnostics.speed.reason.failed");
  }
}

/** The sentence of an error code, or null when the code is not known here. */
export function speedErrorText(code: string, p?: Params): string | null {
  switch (code) {
    case "speedtest_not_supported":
      return t("diagnostics.speed.code.not_supported", {
        protocol: text(p?.protocol),
      });
    case "speedtest_target_required":
      return t("diagnostics.speed.code.target_required");
    case "speedtest_target_invalid":
      return t("diagnostics.speed.code.target_invalid");
    case "speedtest_no_such_target":
      return t("diagnostics.speed.code.no_such_target");
    case "speedtest_invalid":
      return t("diagnostics.speed.code.invalid");
    case "speedtest_busy":
      return t("diagnostics.speed.code.busy");
    case "speedtest_slots_busy":
      return t("diagnostics.speed.code.slots_busy");
    case "speedtest_unavailable":
      return t("diagnostics.speed.code.unavailable");
    case "speedtest_connect_failed":
      return t("diagnostics.speed.code.connect_failed", {
        reason: reasonText(p?.reason),
      });
    case "speedtest_no_articles_downloaded":
      return t("diagnostics.speed.code.no_articles", {
        reason: reasonText(p?.reason),
      });
    case "speedtest_fetch_failed":
      return t("diagnostics.speed.code.fetch_failed", {
        reason: reasonText(p?.reason),
      });
    case "speedtest_http_status":
      return t("diagnostics.speed.code.http_status", {
        status: typeof p?.status === "number" ? p.status : text(p?.status),
      });
    case "speedtest_empty":
      return t("diagnostics.speed.code.empty");
    case "speedtest_no_file":
      return t("diagnostics.speed.code.no_file");
    case "speedtest_failed":
      return t("diagnostics.speed.code.failed");
    default:
      return null;
  }
}

/** The sentence of a note code (a run that ended but measured only part), or null. */
export function speedNoteText(code: string): string | null {
  switch (code) {
    case "speedtest_note_no_articles":
      return t("diagnostics.speed.note.no_articles");
    case "speedtest_note_no_job":
      return t("diagnostics.speed.note.no_job");
    case "speedtest_note_no_url":
      return t("diagnostics.speed.network.skipped");
    default:
      return null;
  }
}
