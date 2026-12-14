import { Fragment, type ReactNode } from "react";

/** Stands for a link or other element inside a translated sentence: t("key", { link: SLOT }). */
export const SLOT = "\u0000";

/** The translated sentence with its SLOT replaced by `node`, so word order stays the translator's. */
export function fillSlot(text: string, node: ReactNode): ReactNode {
  const [before = "", ...rest] = text.split(SLOT);
  return (
    <>
      {before}
      {rest.length > 0 && <Fragment>{node}</Fragment>}
      {rest.join("")}
    </>
  );
}
