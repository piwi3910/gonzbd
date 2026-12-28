import { t } from "../i18n/index.ts";

/** The toast after the Add download dialog submitted: how many were added, and how many NZBs inside archives were refused as duplicates. */
export function addedToast(
  count: number,
  paused: boolean,
  refused = 0,
): string {
  return t("add.toast.added", {
    count,
    paused: paused ? "yes" : "no",
    refused,
  });
}
