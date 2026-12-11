import { useId, type ReactNode } from "react";
import type { Outcome } from "./helpers.ts";

export function OutcomeLine({ outcome }: { outcome: Outcome }) {
  // The region is always present so assistive technology announces the change.
  return (
    <p
      role={outcome?.kind === "error" ? "alert" : "status"}
      className={outcome?.kind === "error" ? "bad-text" : "ok-text"}
    >
      {outcome?.text ?? ""}
    </p>
  );
}

interface SectionProps {
  title: string;
  /** Anchor id, so the section can be linked. */
  id: string;
  children: ReactNode;
}

export function Section({ title, id, children }: SectionProps) {
  return (
    <section aria-labelledby={`${id}-h`} className="settings-section" id={id}>
      <h2 id={`${id}-h`} tabIndex={-1}>
        {title}
      </h2>
      {children}
    </section>
  );
}

interface FieldProps {
  /** Fixed id, when the form needs to focus the control by it. */
  id?: string;
  label: string;
  error?: string;
  hint?: string;
  /** Receives the id and ARIA wiring to put on the control. */
  children: (p: {
    id: string;
    "aria-invalid": boolean;
    "aria-describedby": string | undefined;
  }) => ReactNode;
}

export function Field({ id: fixed, label, error, hint, children }: FieldProps) {
  const auto = useId();
  const id = fixed ?? auto;
  const errId = `${id}-err`;
  const hintId = `${id}-hint`;
  const describedBy =
    [error ? errId : "", hint ? hintId : ""].filter(Boolean).join(" ") ||
    undefined;
  return (
    <div className="field">
      <label htmlFor={id}>{label}</label>
      {children({
        id,
        "aria-invalid": !!error,
        "aria-describedby": describedBy,
      })}
      {hint && (
        <p id={hintId} className="hint">
          {hint}
        </p>
      )}
      {error && (
        <p id={errId} className="field-error">
          {error}
        </p>
      )}
    </div>
  );
}
