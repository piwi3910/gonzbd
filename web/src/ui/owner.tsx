import type { JobOwner } from "../api/types.ts";
import { t } from "../i18n/index.ts";

// Who owns a job (GONZBD-241, GONZBD-ADR-20). The queue and the history list the owners of their
// jobs; an admin or viewer sees the owner of each job and can filter by it, but only when there
// is more than one owner: a single-user install has nothing to choose between.

/** The owners to offer, or none when there is nobody to tell apart. */
export function ownerChoices(owners: JobOwner[] | undefined): JobOwner[] {
  return owners && owners.length > 1 ? owners : [];
}

/** The text of an owner: the username, or "System" for the jobs no person added. */
export function ownerName(o: { owner_id?: number; owner?: string }): string {
  if (!o.owner_id) return t("common.owner.system");
  return o.owner || t("common.owner.unknown");
}

/** The options of the owner filter; the value is a user id or "system". */
export function ownerOptions(owners: JobOwner[] | undefined) {
  return [
    { value: "", label: t("common.owner.all") },
    ...ownerChoices(owners).map((o) => ({
      value: o.id === 0 ? "system" : String(o.id),
      label: o.id === 0 ? t("common.owner.system") : o.name,
    })),
  ];
}

/** A small label of a job's owner, shown next to its category. */
export function OwnerChip({
  job,
}: {
  job: { owner_id?: number; owner?: string };
}) {
  return (
    <span
      className="gz-chip gz-chip--owner"
      title={t("common.owner.addedBy", { name: ownerName(job) })}
    >
      {ownerName(job)}
    </span>
  );
}
