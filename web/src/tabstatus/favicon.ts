// The status drawn onto the favicon: a ring around the icon that fills with
// the progress of the queue, a pause mark for a paused queue, and a ring in
// another colour while files are processed. It goes back to the normal icon
// when there is nothing to show.

import type { TabStatus } from "./model.ts";

const COLOURS = {
  track: "rgba(128, 138, 152, 0.4)",
  download: "#3b9cff",
  paused: "#f0a020",
  processing: "#a371f7",
};

/** Draws the status on a square canvas context of `size` pixels. */
export function paintFavicon(
  ctx: CanvasRenderingContext2D,
  size: number,
  base: CanvasImageSource | null,
  s: TabStatus,
): void {
  ctx.clearRect(0, 0, size, size);
  const line = size * 0.15;
  const radius = (size - line) / 2;
  const mid = size / 2;
  if (base && s.kind !== "paused") {
    const inset = line * 1.5;
    ctx.drawImage(base, inset, inset, size - 2 * inset, size - 2 * inset);
  }
  ctx.lineWidth = line;
  ctx.lineCap = "butt";
  ctx.strokeStyle = COLOURS.track;
  ctx.beginPath();
  ctx.arc(mid, mid, radius, 0, Math.PI * 2);
  ctx.stroke();
  if (s.kind === "idle") return;
  const colour =
    s.kind === "paused"
      ? COLOURS.paused
      : s.kind === "processing"
        ? COLOURS.processing
        : COLOURS.download;
  const share = s.kind === "paused" ? 1 : (s.percent ?? 100) / 100;
  ctx.strokeStyle = colour;
  ctx.beginPath();
  ctx.arc(mid, mid, radius, -Math.PI / 2, -Math.PI / 2 + Math.PI * 2 * share);
  ctx.stroke();
  if (s.kind === "paused") {
    ctx.fillStyle = colour;
    const w = size * 0.13;
    const h = size * 0.38;
    ctx.fillRect(mid - w * 1.5, mid - h / 2, w, h);
    ctx.fillRect(mid + w * 0.5, mid - h / 2, w, h);
  }
}

/** What the status looks like as an icon: equal keys draw the same picture. */
export const faviconKey = (s: TabStatus): string =>
  s.kind === "idle"
    ? "idle"
    : s.kind === "paused"
      ? "paused"
      : `${s.kind}:${s.percent ?? "-"}`;

export interface FaviconEnv {
  link: HTMLLinkElement | null;
  createCanvas: () => HTMLCanvasElement;
  /** Device pixels per CSS pixel, so the icon stays crisp on a high-DPI screen. */
  pixelRatio: () => number;
  /** Loads the page's own icon to draw inside the ring; onLoad runs once it can be drawn. */
  loadImage: (src: string, onLoad: () => void) => CanvasImageSource | null;
}

/** Puts the status on the page's icon link, and the original back when idle. */
export class FaviconSink {
  private key = "idle";
  private original: { href: string; type: string; sizes: string } | null = null;
  private image: CanvasImageSource | null = null;
  private last: TabStatus = { kind: "idle" };

  private env: FaviconEnv;
  constructor(env: FaviconEnv) {
    this.env = env;
  }

  apply(s: TabStatus): void {
    const link = this.env.link;
    if (!link) return;
    this.last = s;
    const key = faviconKey(s);
    if (key === this.key) return;
    if (s.kind === "idle") {
      this.restore();
      return;
    }
    if (!this.original) {
      this.original = {
        href: link.getAttribute("href") ?? "",
        type: link.getAttribute("type") ?? "",
        sizes: link.getAttribute("sizes") ?? "",
      };
      this.image = this.env.loadImage(link.href, () => {
        // Draw again with the icon in it, unless the picture has moved on.
        this.key = "";
        this.apply(this.last);
      });
    }
    const size =
      32 * Math.min(4, Math.max(1, Math.ceil(this.env.pixelRatio())));
    const canvas = this.env.createCanvas();
    canvas.width = size;
    canvas.height = size;
    const ctx = canvas.getContext("2d");
    if (!ctx) return;
    paintFavicon(ctx, size, this.image, s);
    this.key = key;
    link.setAttribute("type", "image/png");
    link.removeAttribute("sizes");
    link.setAttribute("href", canvas.toDataURL("image/png"));
  }

  /** The icon of the page as it was before anything was drawn. */
  restore(): void {
    this.key = "idle";
    const link = this.env.link;
    const o = this.original;
    if (!link || !o) return;
    link.setAttribute("href", o.href);
    if (o.type) link.setAttribute("type", o.type);
    if (o.sizes) link.setAttribute("sizes", o.sizes);
    this.original = null;
  }
}

/** The environment of a real page. */
export function pageFaviconEnv(): FaviconEnv {
  return {
    link: document.querySelector<HTMLLinkElement>('link[rel~="icon"]'),
    createCanvas: () => document.createElement("canvas"),
    pixelRatio: () => window.devicePixelRatio || 1,
    loadImage: (src, onLoad) => {
      const img = new Image();
      img.onload = onLoad;
      img.src = src;
      return img;
    },
  };
}
