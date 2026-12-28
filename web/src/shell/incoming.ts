import { useEffect, useRef } from "react";

// Download files (NZB, torrent, Metalink) dropped on any page and links (web,
// magnet, remote) pasted with Cmd+V or Ctrl+V open Add download with them already
// in its list (GONZBD-157, GONZBD-283). Add download shows the protocol, the
// duplicate check and the category guessed for each before anything is sent.

/** What came in from outside: files or links for the Add download dialog. */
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
const OTHER_FILE = /\.(torrent|meta4|metalink)$/i;
const DOWNLOAD_LINK =
  /^(https?|ftps?|sftp|webdavs?|s3):\/\/\S+$|^magnet:\?\S+$/i;

/** An NZB, optionally compressed. */
export const isNzbFile = (f: File) =>
  NZB_FILE.test(f.name) || f.type === "application/x-nzb";

/** A file the intake can read: an NZB (optionally compressed), a torrent or a Metalink. */
export const isDownloadFile = (f: File) =>
  NZB_FILE.test(f.name) ||
  OTHER_FILE.test(f.name) ||
  f.type === "application/x-nzb" ||
  f.type === "application/x-bittorrent";

/** The links of pasted text: every non-empty line must be a web, magnet or remote link. */
export function urlsOf(text: string): string[] {
  const lines = text
    .split(/\r?\n/)
    .map((l) => l.trim())
    .filter(Boolean);
  return lines.length > 0 && lines.every((l) => DOWNLOAD_LINK.test(l))
    ? lines
    : [];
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
 * Listens on the window for dropped download files and pasted links and hands them
 * to onIncoming. While Add download itself is open it takes drops on its own, so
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
      const files = [...(e.dataTransfer?.files ?? [])].filter(isDownloadFile);
      if (files.length > 0) cb.current({ id: nextIncoming++, files, urls: [] });
    };
    const paste = (e: ClipboardEvent) => {
      if (inField(e.target)) return;
      const files = [...(e.clipboardData?.files ?? [])].filter(isDownloadFile);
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
