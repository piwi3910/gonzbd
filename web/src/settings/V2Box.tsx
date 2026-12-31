import type { ReactNode } from "react";
import { Panel } from "../v2/index.ts";

/**
 * The v2 form of the settings `Box`: the same props, drawn as a v2 `Panel`. A table or list runs to
 * the edges of the panel; `pad` gives a body of padded text and controls.
 */
export function V2Box({
  title,
  sub,
  actions,
  children,
  pad,
  id,
}: {
  title: string;
  sub?: ReactNode;
  actions?: ReactNode;
  children?: ReactNode;
  /** The body is padded text instead of an edge-to-edge table. */
  pad?: boolean;
  /** Kept for the callers of `Box`; the panel has one head style. */
  plain?: boolean;
  id?: string;
}) {
  const panel = (
    <Panel title={title} subtitle={sub} actions={actions} flush={!pad}>
      {children}
    </Panel>
  );
  return id ? <div id={id}>{panel}</div> : panel;
}
