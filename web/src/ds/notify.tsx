import type { ReactNode } from "react";
import { t } from "../i18n/index.ts";
import { IconButton } from "./actions.tsx";
import { Icon } from "./Icon.tsx";
import type { Styled } from "./util.ts";

const TOAST_ICONS = {
  good: "circle-check",
  warn: "triangle-alert",
  bad: "circle-x",
  info: "info",
  neutral: "bell",
};

export interface ToastProps extends Styled {
  tone?: keyof typeof TOAST_ICONS;
  title?: ReactNode;
  icon?: string;
  action?: ReactNode;
  onClose?: () => void;
  /** Renders in flow instead of floating, for static layouts. */
  static?: boolean;
  children?: ReactNode;
}

export function Toast({
  tone = "neutral",
  title,
  children,
  icon,
  action,
  onClose,
  static: isStatic,
  className = "",
  style,
}: ToastProps) {
  return (
    <div
      className={
        "az-toast az-toast--" +
        tone +
        (isStatic ? " az-toast--static" : "") +
        (className ? " " + className : "")
      }
      role={tone === "bad" ? "alert" : "status"}
      style={style}
    >
      <Icon name={icon || TOAST_ICONS[tone]} size={16} />
      <div className="az-toast__body">
        {title && <div className="az-toast__title">{title}</div>}
        {children && <div>{children}</div>}
        {action && <div className="az-toast__action">{action}</div>}
      </div>
      {onClose && (
        <IconButton icon="x" label={t("ds.notify.dismiss")} onClick={onClose} />
      )}
    </div>
  );
}

export function ToastStack({ children }: { children?: ReactNode }) {
  return <div className="az-toast-stack">{children}</div>;
}
