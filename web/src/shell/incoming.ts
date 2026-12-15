import { useEffect, useRef } from "react";

// NZB files dropped on any page and NZB URLs pasted with Cmd+V or Ctrl+V open
// Add NZB with them already in its list (GONZBD-157). Add NZB shows the
// duplicate check and the category guessed for each before anything is sent.

/** What came in from outside: files or URLs for the Add NZB dialog. */
export interface Incoming {
  id: number;
  files: File[];
  urls: string[];
  /**
   * Set when the item came from the system share sheet (GONZBD-240): its links
   * are only put in the fields, never checked or sent before the user acts.
   */
  shared?: {
    /** One shared link, for the URL tab. */
    urlText: string;
    /** Several shared links, for the Link list tab. */
    linkText: string;
    /** Magnet links and torrent files that were left out. */
    unsupported: number;
    /** Nothing in the share could be used. */
    empty: boolean;
  };
}

let nextIncoming = 1;

/** A fresh id for an incoming item. */
export const nextIncomingId = () => nextIncoming++;

/** The paste shortcut as the platform words it. */
export function pasteKey(): string {
  const p = typeof navigator === "undefined" ? "" : navigator.platform;
  return /Mac|iPhone|iPad/i.test(p) ? "⌘V" : "Ctrl+V";
}

const NZB_FILE = /\.(nzb|gz|bz2|zip)$/i;
const HTTP_URL = /^https?:\/\/\S+$/i;

/** A file the intake can read: an NZB, optionally compressed. */
export const isNzbFile = (f: File) =>
  NZB_FILE.test(f.name) || f.type === "application/x-nzb";

/** The URLs of pasted text: every non-empty line must be an http or https URL. */
export function urlsOf(text: string): string[] {
  const lines = text
    .split(/\r?\n/)
    .map((l) => l.trim())
    .filter(Boolean);
  return lines.length > 0 && lines.every((l) => HTTP_URL.test(l)) ? lines : [];
}

const hasFiles = (e: DragEvent) =>
  [...(e.dataTransfer?.types ?? [])].includes("Files");

const inField = (t: EventTarget | null) => {
  const el = t as HTMLElement | null;
  return (
    !!el?.tagName &&
    (el.isContentEditable ||
      ["INPUT", "TEXTAREA", "SELECT"].includes(el.tagName))
  );
};

/**
 * Listens on the window for dropped NZB files and pasted URLs and hands them
 * to onIncoming. While Add NZB itself is open it takes drops on its own, so
 * `drops` is false then; a paste outside a text field goes to it either way.
 * A paste into a text field is the user typing: it is left alone.
 */
export function useIncoming(onIncoming: (i: Incoming) => void, drops: boolean) {
  const cb = useRef(onIncoming);
  cb.current = onIncoming;
  useEffect(() => {
    const over = (e: DragEvent) => {
      if (drops && hasFiles(e)) e.preventDefault();
    };
    const drop = (e: DragEvent) => {
      if (!drops || !hasFiles(e)) return;
      e.preventDefault(); // the browser would otherwise open the file
      const files = [...(e.dataTransfer?.files ?? [])].filter(isNzbFile);
      if (files.length > 0) cb.current({ id: nextIncoming++, files, urls: [] });
    };
    const paste = (e: ClipboardEvent) => {
      if (inField(e.target)) return;
      const files = [...(e.clipboardData?.files ?? [])].filter(isNzbFile);
      const urls = urlsOf(e.clipboardData?.getData("text/plain") ?? "");
      if (files.length === 0 && urls.length === 0) return;
      e.preventDefault();
      cb.current({ id: nextIncoming++, files, urls });
    };
    window.addEventListener("dragover", over);
    window.addEventListener("drop", drop);
    window.addEventListener("paste", paste);
    return () => {
      window.removeEventListener("dragover", over);
      window.removeEventListener("drop", drop);
      window.removeEventListener("paste", paste);
    };
  }, [drops]);
}
