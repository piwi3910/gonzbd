// Types and wording of the HTTPS certificate section, Settings -> Network (GONZBD-352).
import { t } from "../i18n/index.ts";

export type AcmeState = "off" | "pending" | "issuing" | "ready" | "failed";

/** A failure as the server reports it: a code with parameters, never a sentence. */
export interface AcmeProblem {
  code: string;
  params?: Record<string, unknown>;
}

export interface AcmeStatus {
  state: AcmeState;
  domains: string[];
  issuer?: string;
  not_after: string;
  renew_at: string;
  next_attempt: string;
  failures: number;
  last_error?: AcmeProblem;
}

export interface AcmeSettings {
  enabled: boolean;
  domains: string[];
  email: string;
  directory: string;
  accept_terms: boolean;
  https_listen: string;
  challenge_listen: string;
  challenge: "http-01" | "dns-01";
  dns_provider: "" | "cloudflare" | "rfc2136";
  dns_zone: string;
  dns_server: string;
  dns_key_name: string;
  dns_key_algorithm: string;
  /** The mask while a credential is stored, empty when none is; never the value. */
  dns_secret: string;
  directory_url: string;
  status: AcmeStatus;
}

/** The terms of service of Let's Encrypt, the authority behind the production and staging names. */
export const LETSENCRYPT_TERMS = "https://letsencrypt.org/repository/";

/** Whether a time from the API is a real one (the server sends the zero time for "none"). */
export const isSet = (iso: string | undefined): iso is string =>
  !!iso && new Date(iso).getFullYear() > 1;

const str = (v: unknown): string =>
  typeof v === "string" || typeof v === "number" ? String(v) : "—";

/** Why the last attempt failed, in the language in force. */
export function problemText(p: AcmeProblem): string {
  const a = p.params ?? {};
  switch (p.code) {
    case "directory_unreachable":
      return t("https.problem.directory_unreachable");
    case "account_failed":
      return t("https.problem.account_failed");
    case "order_failed":
      return t("https.problem.order_failed");
    case "challenge_failed":
      return t("https.problem.challenge_failed");
    case "finalize_failed":
      return t("https.problem.finalize_failed");
    case "store_failed":
      return t("https.problem.store_failed");
    case "rate_limited":
      return t("https.problem.rate_limited");
    case "no_solver":
      return t("https.problem.no_solver");
    case "dns_provider_failed":
      return t("https.problem.dns_provider_failed", {
        provider: str(a.provider),
        status: str(a.status),
        detail: str(a.detail),
      });
    case "listen_failed":
      return t("https.problem.listen_failed", {
        address: str(a.address),
        detail: str(a.detail),
      });
    default:
      return t("https.problem.unknown", { code: p.code });
  }
}

/** A refused setting, from the stable code of the 400; "" when the code is not known. */
export function fieldErrorText(reason: string): string {
  switch (reason) {
    case "terms_not_accepted":
      return t("https.err.terms_not_accepted");
    case "no_domain":
      return t("https.err.no_domain");
    case "too_many_domains":
      return t("https.err.too_many_domains");
    case "invalid_domain":
      return t("https.err.invalid_domain");
    case "invalid_email":
      return t("https.err.invalid_email");
    case "invalid_directory":
      return t("https.err.invalid_directory");
    case "invalid_address":
      return t("https.err.invalid_address");
    case "invalid_challenge":
      return t("https.err.invalid_challenge");
    case "dns_provider_missing":
      return t("https.err.dns_provider_missing");
    case "invalid_dns_provider":
      return t("https.err.invalid_dns_provider");
    case "invalid_dns_zone":
      return t("https.err.invalid_dns_zone");
    case "invalid_dns_server":
      return t("https.err.invalid_dns_server");
    case "invalid_dns_key_name":
      return t("https.err.invalid_dns_key_name");
    case "invalid_dns_key_algorithm":
      return t("https.err.invalid_dns_key_algorithm");
    case "invalid_dns_secret":
      return t("https.err.invalid_dns_secret");
    case "dns_secret_missing":
      return t("https.err.dns_secret_missing");
    case "dns_server_missing":
      return t("https.err.dns_server_missing");
    case "dns_key_name_missing":
      return t("https.err.dns_key_name_missing");
    case "dns_zone_missing":
      return t("https.err.dns_zone_missing");
    default:
      return "";
  }
}
