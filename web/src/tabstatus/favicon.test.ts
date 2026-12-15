import { describe, expect, it, vi } from "vitest";
import { FaviconSink, faviconKey, paintFavicon } from "./favicon.ts";
import type { TabStatus } from "./model.ts";

function fakeCtx() {
  return {
    clearRect: vi.fn(),
    drawImage: vi.fn(),
    beginPath: vi.fn(),
    arc: vi.fn(),
    stroke: vi.fn(),
    fillRect: vi.fn(),
    lineWidth: 0,
    lineCap: "",
    strokeStyle: "",
    fillStyle: "",
  };
}
const asCtx = (c: ReturnType<typeof fakeCtx>) =>
  c as unknown as CanvasRenderingContext2D;

const dl = (percent: number | null): TabStatus => ({
  kind: "downloading",
  speed: 1,
  queued: 1,
  percent,
});

describe("paintFavicon", () => {
  it("draws the icon and a ring filled to the percentage", () => {
    const ctx = fakeCtx();
    const base = {} as CanvasImageSource;
    paintFavicon(asCtx(ctx), 64, base, dl(25));
    expect(ctx.drawImage).toHaveBeenCalledTimes(1);
    // Track (full circle) and progress arc, from the top.
    expect(ctx.arc).toHaveBeenCalledTimes(2);
    const [, , , from, to] = ctx.arc.mock.calls[1]! as number[];
    expect(from).toBeCloseTo(-Math.PI / 2);
    expect(to).toBeCloseTo(-Math.PI / 2 + Math.PI / 2);
  });

  it("marks a paused queue with two bars and a full ring", () => {
    const ctx = fakeCtx();
    paintFavicon(asCtx(ctx), 64, null, { kind: "paused", queued: 2 });
    expect(ctx.fillRect).toHaveBeenCalledTimes(2);
    const [, , , from, to] = ctx.arc.mock.calls[1]! as number[];
    expect(to! - from!).toBeCloseTo(Math.PI * 2);
  });
});

describe("FaviconSink", () => {
  function setup(ratio = 1) {
    const link = document.createElement("link");
    link.setAttribute("rel", "icon");
    link.setAttribute("type", "image/png");
    link.setAttribute("sizes", "32x32");
    link.setAttribute("href", "icons/favicon-32.png");
    const ctx = fakeCtx();
    const onLoads: (() => void)[] = [];
    const canvases: { width: number; height: number }[] = [];
    const sink = new FaviconSink({
      link,
      pixelRatio: () => ratio,
      loadImage: (_src, onLoad) => {
        onLoads.push(onLoad);
        return {} as CanvasImageSource;
      },
      createCanvas: () => {
        const c = {
          width: 0,
          height: 0,
          getContext: () => ctx,
          toDataURL: () => "data:image/png;base64,AAAA",
        };
        canvases.push(c);
        return c as unknown as HTMLCanvasElement;
      },
    });
    return { link, ctx, sink, canvases, onLoads };
  }

  it("draws once per picture and not again while it is unchanged", () => {
    const { link, ctx, sink } = setup();
    sink.apply(dl(10));
    sink.apply(dl(10));
    expect(ctx.clearRect).toHaveBeenCalledTimes(1);
    expect(link.getAttribute("href")).toMatch(/^data:image\/png/);
    sink.apply(dl(11));
    expect(ctx.clearRect).toHaveBeenCalledTimes(2);
  });

  it("is sharp on a high-DPI screen", () => {
    const { sink, canvases } = setup(2);
    sink.apply(dl(10));
    expect(canvases[0]!.width).toBe(64);
    expect(canvases[0]!.height).toBe(64);
  });

  it("puts the normal icon back when idle", () => {
    const { link, sink } = setup();
    sink.apply(dl(10));
    sink.apply({ kind: "idle" });
    expect(link.getAttribute("href")).toBe("icons/favicon-32.png");
    expect(link.getAttribute("sizes")).toBe("32x32");
  });

  it("draws again once the page icon has loaded, so it sits inside the ring", () => {
    const { ctx, sink, onLoads } = setup();
    sink.apply(dl(10));
    expect(ctx.clearRect).toHaveBeenCalledTimes(1);
    onLoads[0]!();
    expect(ctx.clearRect).toHaveBeenCalledTimes(2);
  });

  it("keys equal pictures alike", () => {
    expect(faviconKey(dl(5))).toBe(
      faviconKey({ kind: "downloading", speed: 9, queued: 4, percent: 5 }),
    );
    expect(faviconKey(dl(5))).not.toBe(faviconKey(dl(6)));
  });
});
