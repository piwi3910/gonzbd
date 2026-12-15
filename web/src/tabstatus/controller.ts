// Keeps the tab title, the favicon and the app badge in step with the queue.
// Pushes come from the event stream (a timer would be throttled in a
// background tab, an event is not), so a push applies at once when the last
// one is a second old and otherwise waits for the rest of that second.

import { badgeCount, composeTitle, IDLE, type TabStatus } from "./model.ts";
import { setBadge } from "./badge.ts";
import { FaviconSink, pageFaviconEnv } from "./favicon.ts";

/** The least time between two updates of the title, icon and badge. */
export const MIN_INTERVAL_MS = 1000;

export interface Sinks {
  title: (text: string) => void;
  favicon: { apply: (s: TabStatus) => void; restore: () => void };
  badge: (n: number) => void;
}

export class TabStatusController {
  private base = "";
  private status: TabStatus = IDLE;
  private count = 0;
  private enabled = true;
  private shownTitle: string | null = null;
  private last = -Infinity;
  private timer: ReturnType<typeof setTimeout> | undefined;

  private sinks: Sinks;
  constructor(sinks: Sinks) {
    this.sinks = sinks;
  }

  /** The title of the page without any status; applies at once. */
  setBase(title: string): void {
    this.base = title;
    this.render();
  }

  /** The state of the queue; applies at most once per second. */
  push(status: TabStatus, count: number): void {
    this.status = status;
    this.count = count;
    if (!this.enabled) return;
    const wait = this.last + MIN_INTERVAL_MS - Date.now();
    if (wait <= 0) {
      this.flush();
    } else if (this.timer === undefined) {
      this.timer = setTimeout(() => this.flush(), wait);
    }
  }

  /** Off puts the plain title, icon and badge back at once; on shows the status again. */
  setEnabled(on: boolean): void {
    if (on === this.enabled) return;
    this.enabled = on;
    this.flush();
  }

  private flush(): void {
    clearTimeout(this.timer);
    this.timer = undefined;
    this.last = Date.now();
    this.render();
    const on = this.enabled;
    if (on) this.sinks.favicon.apply(this.status);
    else this.sinks.favicon.restore();
    this.sinks.badge(on ? this.count : 0);
  }

  private render(): void {
    if (!this.base) return;
    const text = composeTitle(this.base, this.enabled ? this.status : IDLE);
    if (text === this.shownTitle) return;
    this.shownTitle = text;
    this.sinks.title(text);
  }

  /** Stops a waiting update. */
  dispose(): void {
    clearTimeout(this.timer);
    this.timer = undefined;
  }
}

let shared: TabStatusController | null = null;

/** The controller of this page. */
export function tabStatus(): TabStatusController {
  shared ??= new TabStatusController({
    title: (text) => {
      document.title = text;
    },
    favicon: new FaviconSink(pageFaviconEnv()),
    badge: setBadge,
  });
  return shared;
}

/** Sets the title of the page; the status goes in front of it while something runs. */
export const setBaseTitle = (title: string): void => tabStatus().setBase(title);

export { badgeCount };
