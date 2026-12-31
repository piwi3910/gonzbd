import type { ReactNode } from "react";
import { useToasts } from "../ui/toasts.tsx";
import type { Push } from "./common.tsx";

/** Renders a section of the Sources page with the toast stack its `push` writes to. */
export function WithToasts({
  children,
}: {
  children: (push: Push) => ReactNode;
}) {
  const own = useToasts();
  return (
    <>
      {children(own.push)}
      {own.node}
    </>
  );
}
