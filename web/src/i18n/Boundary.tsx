import { Fragment, type ReactNode } from "react";
import { useLanguage } from "./index.ts";

/**
 * Draws the interface again from the top when the language changes, so every
 * text, including those held in memoised components, follows at once.
 */
export function LanguageBoundary({ children }: { children: ReactNode }) {
  const lang = useLanguage();
  return <Fragment key={lang}>{children}</Fragment>;
}
