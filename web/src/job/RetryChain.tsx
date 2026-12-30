import type { ReactNode } from "react";
import type { RetryLink } from "../api/types.ts";
import { PropertyList } from "../ds/index.ts";
import { t } from "../i18n/index.ts";
import { retryKindName } from "./retryText.ts";

// The retry chain of a job (GONZBD-320): a job added by the cross-protocol retry names the failed job
// it replaces, and the failed job names the jobs added in its place. The server sends a code and params
// for each link; the words are here, so they follow the chosen language.

/** How the retry came about, in words: "Usenet to BitTorrent" for the cross-protocol retry. */
export function retryHow(l: RetryLink): string {
  if (l.code === "cross_protocol")
    return t("job.retry.crossProtocol", {
      from: retryKindName(l.params.from_kind),
      to: retryKindName(l.params.to_kind),
    });
  return t("job.retry.other");
}

function Link({ l }: { l: RetryLink }) {
  return (
    <>
      {l.deleted ? (
        <span>{l.name}</span>
      ) : (
        <a href={`#/job/${l.job_id}`}>{l.name}</a>
      )}{" "}
      <small>
        {retryHow(l)}
        {l.deleted ? " · " + t("job.retry.deleted") : ""}
      </small>
    </>
  );
}

/** The rows for a property list: one for the job this one retries, one for each job added for it. */
export function retryRows(
  of: RetryLink | null | undefined,
  as: RetryLink[] | undefined,
): { label: string; value: ReactNode }[] {
  return [
    ...(of ? [{ label: t("job.retry.of"), value: <Link l={of} /> }] : []),
    ...(as ?? []).map((l) => ({
      label: t("job.retry.as"),
      value: <Link l={l} />,
    })),
  ];
}

/** The card of a job's retry chain; nothing for a job outside a chain. */
export function RetryChain({
  retryOf,
  retriedAs,
}: {
  retryOf?: RetryLink | null;
  retriedAs?: RetryLink[];
}) {
  const rows = retryRows(retryOf, retriedAs);
  if (rows.length === 0) return null;
  return (
    <section className="az-card gz-panel" aria-labelledby="job-retry">
      <div className="gz-panel__head">
        <h2 id="job-retry" className="gz-panel__title">
          {t("job.retry.title")}
        </h2>
      </div>
      <PropertyList items={rows} />
    </section>
  );
}
