import { Badge, Icon } from "../ds/index.ts";
import { t } from "../i18n/index.ts";
import { hrefFor } from "../router.ts";
import type { DupAction, LinkItem, LinkListResult } from "./actions.ts";

const TONE = {
  added: "good",
  duplicate: "warn",
  invalid: "bad",
  unsupported: "neutral",
} as const;

const ICON = {
  added: "circle-check",
  duplicate: "copy",
  invalid: "circle-x",
  unsupported: "ban",
} as const;

const DUP_TEXT = {
  refuse: "add.links.dup.refuse",
  allow: "add.links.dup.allow",
  pause: "add.links.dup.pause",
  fail: "add.links.dup.fail",
  backup: "add.links.dup.backup",
} as const satisfies Record<DupAction, string>;

function badgeText(it: LinkItem): string {
  switch (it.status) {
    case "added":
      return t("add.links.status.added");
    case "duplicate":
      // A copy that was added anyway (the category's action is not "refuse") is not a skipped line.
      return it.id
        ? t("add.links.status.duplicateAdded")
        : t("add.links.status.duplicate");
    case "invalid":
      return t("add.links.status.invalid");
    case "unsupported":
      return t("add.links.status.unsupported");
  }
}

/** The second line of a row: the job, or why the line was skipped. */
function detail(it: LinkItem) {
  if (it.status === "added" && it.id)
    return <a href={hrefFor("job", it.id)}>{it.name || it.id}</a>;
  if (it.status === "duplicate") {
    const name = it.existing_name || it.existing_id || "";
    const action = it.duplicate_action;
    if (!action) return t("add.links.dup.repeat");
    return (
      <>
        {t(DUP_TEXT[action], { name })}
        {it.id && (
          <>
            {" · "}
            <a href={hrefFor("job", it.id)}>{it.name || it.id}</a>
          </>
        )}
      </>
    );
  }
  if (it.status === "unsupported") return t("add.links.unsupportedHint");
  return it.reason ?? "";
}

/** What a list of links came to: what was added and what was skipped, and why. */
export function LinkResults({ result }: { result: LinkListResult }) {
  const skippedItems = result.items.filter((i) => !i.id);
  const count = (s: string) =>
    skippedItems.filter((i) => i.status === s).length;
  return (
    <>
      <p className="gz-add-res-sum" role="status">
        {t("add.links.summary", {
          added: result.ids.length,
          skipped: skippedItems.length,
          duplicates: count("duplicate"),
          invalid: count("invalid"),
          unsupported: count("unsupported"),
        })}
      </p>
      <ul className="gz-add-list" aria-label={t("add.links.result.aria")}>
        {result.items.map((it) => (
          <li key={it.line} className="gz-add-row">
            <Icon name="link" size={16} />
            <span className="gz-add-main">
              <span className="gz-mono gz-add-name" title={it.url}>
                {it.line}. {it.url}
              </span>
              <span
                className={
                  "gz-add-sub gz-add-res-detail" +
                  (it.status === "invalid" ? " gz-add-bad" : "")
                }
              >
                {detail(it)}
              </span>
            </span>
            <Badge tone={TONE[it.status]} icon={ICON[it.status]}>
              {badgeText(it)}
            </Badge>
          </li>
        ))}
      </ul>
    </>
  );
}
