import { t } from "../i18n/index.ts";
import type { ReactNode } from "react";
import { Alert, Button, EmptyState, Skeleton } from "../ds/index.ts";
import type { ToastItem } from "../ui/toasts.tsx";

export type Push = (t: Omit<ToastItem, "id">) => void;

/** A card with the artboards' title block and an optional table or body. */
export function Box({
  title,
  sub,
  actions,
  children,
  pad,
  plain,
  id,
}: {
  title: string;
  sub?: ReactNode;
  actions?: ReactNode;
  children?: ReactNode;
  /** The body is padded text instead of an edge-to-edge table. */
  pad?: boolean;
  /** Uses the compact head of the Import artboard. */
  plain?: boolean;
  id?: string;
}) {
  const head = (
    <div className="gz-row" style={{ flexWrap: "wrap", gap: 12 }}>
      <div>
        <h2 className="gz-set-box__title">{title}</h2>
        {sub && <p className="gz-set-box__sub">{sub}</p>}
      </div>
      {actions && (
        <div className="gz-pagehead__actions" style={{ gap: 8 }}>
          {actions}
        </div>
      )}
    </div>
  );
  if (pad)
    return (
      <section className="az-card gz-set-box gz-set-box__pad" id={id}>
        {head}
        {children}
      </section>
    );
  return (
    <section className="az-card gz-set-box" id={id}>
      <div
        className={
          "gz-set-box__head" + (plain ? " gz-set-box__head--plain" : "")
        }
      >
        {head}
      </div>
      {children}
    </section>
  );
}

/** What a pane shows while its data loads, or when it could not be loaded. */
export function LoadState({
  loading,
  error,
  onRetry,
  what,
}: {
  loading: boolean;
  error: string;
  onRetry: () => void;
  what: string;
}) {
  if (loading)
    return (
      <div className="az-card gz-set-box__pad" role="status" aria-busy="true">
        <span className="sr-only">
          {t("settings.common.loadingWhat", { what })}
        </span>
        <Skeleton height={16} width="40%" />
        <Skeleton height={40} />
        <Skeleton height={40} />
      </div>
    );
  if (error)
    return (
      <Alert
        tone="bad"
        title={t("settings.common.couldNotLoad", { what })}
        action={
          <Button size="sm" variant="secondary" onClick={onRetry}>
            {t("common.tryAgain")}
          </Button>
        }
      >
        {error}
      </Alert>
    );
  return null;
}

/** A pane the design shows but the backend has nothing for yet. */
export function PlannedPane({
  title,
  icon,
  text,
}: {
  title: string;
  icon: string;
  text: string;
}) {
  return (
    <section className="az-card gz-set-box gz-set-planned">
      <EmptyState
        icon={icon}
        title={t("settings.common.notAvailableYet", { title })}
        description={text}
      />
    </section>
  );
}
