import { useCallback, useRef, useState, type ReactNode } from "react";
import { Toast, ToastStack } from "../ds/index.ts";

export interface ToastItem {
  id: number;
  tone: "good" | "warn" | "bad" | "info" | "neutral";
  title: string;
  body?: string;
}

const LIFETIME_MS = 8000;

/** Floating toasts that dismiss themselves; `node` goes anywhere in the page. */
export function useToasts(): {
  push: (t: Omit<ToastItem, "id">) => void;
  node: ReactNode;
} {
  const [items, setItems] = useState<ToastItem[]>([]);
  const next = useRef(1);
  const close = useCallback(
    (id: number) => setItems((l) => l.filter((t) => t.id !== id)),
    [],
  );
  const push = useCallback(
    (t: Omit<ToastItem, "id">) => {
      const id = next.current++;
      setItems((l) => [...l.slice(-3), { ...t, id }]);
      setTimeout(() => close(id), LIFETIME_MS);
    },
    [close],
  );
  const node =
    items.length === 0 ? null : (
      <ToastStack>
        {items.map((t) => (
          <Toast
            key={t.id}
            tone={t.tone}
            title={t.title}
            onClose={() => close(t.id)}
          >
            {t.body}
          </Toast>
        ))}
      </ToastStack>
    );
  return { push, node };
}
