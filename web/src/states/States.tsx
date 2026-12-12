import type { ReactNode } from "react";
import {
  Alert,
  Button,
  EmptyState,
  Meter,
  Skeleton,
  Spinner,
  Toast,
} from "../ds/index.ts";

// The states of the design reference (States.dc.html) as reusable pieces:
// empty, loading, offline, disk full, server error and toasts.

export function EmptyQueue({ onAdd }: { onAdd?: () => void }) {
  return (
    <>
      <EmptyState
        icon="inbox"
        title="Nothing in the queue"
        description={
          "Drop .nzb files here, paste a URL with ⌘V, or connect Sonarr and Radarr so they send jobs on their own."
        }
        action={
          <Button icon="plus" onClick={onAdd}>
            Add NZB
          </Button>
        }
      />
    </>
  );
}

export function NoServers({ onAdd }: { onAdd?: () => void }) {
  return (
    <>
      <EmptyState
        icon="server"
        title="Add a Usenet server to start"
        description="Jobs wait in the queue until a server is set up and passes its test."
        action={
          <Button icon="plus" onClick={onAdd}>
            Add server
          </Button>
        }
      />
    </>
  );
}

/** Live updates are lost: numbers may be stale until the stream is back. */
export function OfflineBanner({
  seconds,
  onRetry,
}: {
  /** How long updates have been missing, when known. */
  seconds?: number;
  onRetry?: () => void;
}) {
  return (
    <Alert
      tone="warn"
      icon="wifi"
      title={"Reconnecting to gonzbd…"}
      action={
        onRetry && (
          <Button
            variant="secondary"
            size="sm"
            icon="refresh-cw"
            onClick={onRetry}
          >
            Retry now
          </Button>
        )
      }
    >
      {seconds != null
        ? `Live updates stopped ${seconds} s ago. `
        : "Live updates stopped. "}
      Numbers below may be out of date; they refresh as soon as the connection
      is back.
    </Alert>
  );
}

export interface DiskFullProps {
  /** Path of the volume that is full. */
  path: string;
  usedPercent: number;
  /** Detail line, e.g. "40 GB free, 41 GB needed by jobs in progress." */
  detail: ReactNode;
  usedLabel?: string;
  /** Extra buttons placed before the standard ones. */
  actions?: ReactNode;
  onResume?: () => void;
  onPausePostProcessing?: () => void;
  onChangeThreshold?: () => void;
}

/** Intake paused because a volume is full: what happened and what to do. */
export function DiskFull({
  path,
  usedPercent,
  detail,
  usedLabel,
  actions,
  onResume,
  onPausePostProcessing,
  onChangeThreshold,
}: DiskFullProps) {
  return (
    <>
      <Alert
        tone="bad"
        title={`Downloads paused: ${path} is ${usedPercent}% full`}
        action={
          onResume && (
            <Button variant="secondary" size="sm" onClick={onResume}>
              Resume anyway
            </Button>
          )
        }
      >
        {detail}
      </Alert>
      <Meter
        value={usedPercent}
        tone="auto"
        label={path}
        valueLabel={usedLabel}
        size="lg"
      />
      <div className="gz-actions">
        {actions}
        {onPausePostProcessing && (
          <Button
            variant="secondary"
            size="sm"
            icon="pause"
            onClick={onPausePostProcessing}
          >
            Pause post-processing
          </Button>
        )}
        {onChangeThreshold && (
          <Button
            variant="ghost"
            size="sm"
            icon="settings"
            onClick={onChangeThreshold}
          >
            Change threshold
          </Button>
        )}
      </div>
    </>
  );
}

/** Skeleton cards, rows and a spinner while a screen loads. */
export function LoadingBlock({
  label = "Loading…",
  cards = 3,
  rows = 4,
}: {
  label?: string;
  cards?: number;
  rows?: number;
}) {
  return (
    <div className="gz-loading" aria-busy="true">
      {cards > 0 && (
        <div className="gz-loading__cards">
          {Array.from({ length: cards }, (_, i) => (
            <div key={i} className="az-card gz-loading__card">
              <Skeleton width="40%" height={10} />
              <Skeleton width="70%" height={28} />
              <Skeleton lines={2} />
            </div>
          ))}
        </div>
      )}
      {rows > 0 && <Skeleton lines={rows} gap={14} />}
      <Spinner label={label} />
    </div>
  );
}

/** A failed operation, with the reason and an optional follow-up action. */
export function ErrorAlert({
  title,
  children,
  action,
}: {
  title: string;
  children?: ReactNode;
  action?: ReactNode;
}) {
  return (
    <Alert tone="bad" title={title} action={action}>
      {children}
    </Alert>
  );
}

export interface ToastSpec {
  id: string;
  tone: "good" | "warn" | "bad" | "info" | "neutral";
  title: string;
  body?: ReactNode;
  action?: ReactNode;
}

/** Toasts in flow (static); the shell lays them out where it needs them. */
export function ToastList({
  toasts,
  onClose,
}: {
  toasts: ToastSpec[];
  onClose?: (id: string) => void;
}) {
  return (
    <div className="gz-toasts">
      {toasts.map((t) => (
        <Toast
          key={t.id}
          static
          tone={t.tone}
          title={t.title}
          action={t.action}
          onClose={onClose ? () => onClose(t.id) : undefined}
        >
          {t.body}
        </Toast>
      ))}
    </div>
  );
}
