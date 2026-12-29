/**
 * copyText puts text on the clipboard. The async Clipboard API only exists in
 * a secure context (HTTPS or localhost); Gonzo is often opened over plain HTTP
 * on a LAN address, where navigator.clipboard is undefined. There it falls
 * back to a hidden textarea and document.execCommand("copy"), which browsers
 * still allow inside a click handler. It rejects when neither way works.
 */
export async function copyText(text: string): Promise<void> {
  if (navigator.clipboard?.writeText) {
    try {
      await navigator.clipboard.writeText(text);
      return;
    } catch {
      // Permission refused or document not focused: try the fallback.
    }
  }
  const area = document.createElement("textarea");
  area.value = text;
  area.setAttribute("readonly", "");
  area.style.position = "fixed";
  area.style.top = "0";
  area.style.left = "0";
  area.style.opacity = "0";
  area.style.pointerEvents = "none";
  const active = document.activeElement as HTMLElement | null;
  document.body.appendChild(area);
  area.focus();
  area.select();
  area.setSelectionRange(0, text.length);
  let ok = false;
  try {
    ok =
      typeof document.execCommand === "function" &&
      document.execCommand("copy");
  } finally {
    area.remove();
    active?.focus?.();
  }
  if (!ok) throw new Error("copy is not available");
}
