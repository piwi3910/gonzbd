import type { ReactNode } from "react";
import { Button, EmptyState, Skeleton } from "../ds/index.ts";
import { t } from "../i18n/index.ts";

export interface EmptyBlockProps {
  icon?: string;
  title: ReactNode;
  description?: ReactNode;
  /** The one thing to do next ("Add a source"). */
  action?: ReactNode;
}

/** Nothing here yet: what is missing and the one next step (G2States "empty"). */
export function EmptyBlock({
  icon,
  title,
  description,
  action,
}: EmptyBlockProps) {
  return (
    <div className="gz2-state">
      <EmptyState
        icon={icon}
        title={title}
        description={description}
        action={action}
      />
    </div>
  );
}

/** A placeholder while a list or a card loads; announced as busy, never as text that moves. */
export function LoadingBlock({
  rows = 4,
  label,
}: {
  /** How many placeholder lines. */
  rows?: number;
  /** What is loading, for a screen reader; "Loading…" by default. */
  label?: string;
}) {
  return (
    <div className="gz2-skel" role="status" aria-busy="true" aria-live="polite">
      <span className="sr-only">{label ?? t("shell.v2.loading")}</span>
      {Array.from({ length: rows }, (_, i) => (
        <Skeleton key={i} height={14} width={i % 3 === 2 ? "70%" : "100%"} />
      ))}
    </div>
  );
}

export interface ErrorBlockProps {
  /** What could not be done; "Could not load this" by default. */
  title?: ReactNode;
  /** The reason in the catalogue's words, built from a code and its params, never a server sentence. */
  message?: ReactNode;
  onRetry?: () => void;
}

/** A request failed: say what, give the reason when there is one, and a Retry button. */
export function ErrorBlock({ title, message, onRetry }: ErrorBlockProps) {
  return (
    <div className="gz2-state" role="alert">
      <div className="gz2-error">
        <b>{title ?? t("shell.v2.errorTitle")}</b>
        {message && <span>{message}</span>}
        {onRetry && (
          <Button
            variant="secondary"
            size="sm"
            icon="refresh-cw"
            onClick={onRetry}
          >
            {t("common.retry")}
          </Button>
        )}
      </div>
    </div>
  );
}
