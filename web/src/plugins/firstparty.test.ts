import { readFileSync } from "node:fs";
import { resolve } from "node:path";
import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";

// The panels of the first-party plugins (GONZBD-200) are plain scripts that run in a plugin frame. They
// are run here against a fake of the page's side of the bridge, to see what they draw for a job.

type Call = (method: string, params?: Record<string, unknown>) => unknown;

interface Info {
  locale: string;
  context: { job?: string };
}

function run(file: string, info: Info, call: Call) {
  document.body.innerHTML = '<main id="root"></main>';
  const handlers: Record<string, Array<(d: unknown) => void>> = {};
  const calls: Array<[string, Record<string, unknown> | undefined]> = [];
  const gonzbdUI = {
    ready: () => Promise.resolve(info),
    call: (m: string, p?: Record<string, unknown>) => {
      calls.push([m, p]);
      try {
        return Promise.resolve(call(m, p));
      } catch (e) {
        return Promise.reject(e);
      }
    },
    on: (ev: string, fn: (d: unknown) => void) => {
      (handlers[ev] ??= []).push(fn);
    },
  };
  const src = readFileSync(
    resolve(__dirname, "../../../plugins", file),
    "utf8",
  );
  new Function("gonzbdUI", src)(gonzbdUI);
  return { calls, handlers };
}

const root = () => document.getElementById("root")!;
const settle = () => new Promise((r) => setTimeout(r, 0));

describe("failure-link panel", () => {
  const file = "failure-link/ui/panel.js";
  const links = JSON.stringify([
    { id: "j1", url: "https://geek.example/s?q=a", label: "geek.example" },
    { id: "j2", url: "", label: "My Indexer" },
  ]);
  const host =
    (job: Record<string, unknown>, stored: string | null): Call =>
    (m) => {
      if (m === "jobs.get") return job;
      if (m === "storage.get")
        return stored === null
          ? { found: false, value: null }
          : { found: true, value: stored };
      return { applied: true };
    };

  beforeEach(() => {
    document.body.innerHTML = "";
  });

  it("shows a button that opens the indexer's page of a failed job", async () => {
    const { calls } = run(
      file,
      { locale: "en", context: { job: "j1" } },
      host({ id: "j1", state: "failed" }, links),
    );
    await settle();
    const b = root().querySelector("button")!;
    expect(b.textContent).toBe("Open the page of geek.example");
    expect(root().textContent).toContain("https://geek.example/s?q=a");
    b.click();
    await settle();
    expect(calls).toContainEqual([
      "open",
      { url: "https://geek.example/s?q=a" },
    ]);
    expect(calls.map((c) => c[0])).toContain("resize");
  });

  it("speaks Dutch when the interface does, and follows a change of language", async () => {
    const { handlers } = run(
      file,
      { locale: "nl", context: { job: "j1" } },
      host({ id: "j1", state: "failed" }, links),
    );
    await settle();
    expect(root().querySelector("button")!.textContent).toBe(
      "Open de pagina van geek.example",
    );
    handlers.locale![0]!({ locale: "en" });
    await settle();
    expect(root().querySelector("button")!.textContent).toBe(
      "Open the page of geek.example",
    );
  });

  it("says why there is no link", async () => {
    for (const [job, stored, want] of [
      [{ id: "j1", state: "completed" }, links, "Only a failed job"],
      [{ id: "j9", state: "failed" }, links, "failed before this plugin"],
      [{ id: "j9", state: "failed" }, null, "failed before this plugin"],
      [
        { id: "j2", state: "failed" },
        links,
        "indexer of this release is not known",
      ],
    ] as const) {
      run(
        file,
        { locale: "en", context: { job: job.id } },
        host({ ...job }, stored),
      );
      await settle();
      expect(root().querySelector("button")).toBeNull();
      expect(root().textContent).toContain(want);
    }
  });

  it("never turns the plugin's data into markup", async () => {
    const evil = JSON.stringify([
      {
        id: "j1",
        url: "https://x.example/<img src=x onerror=alert(1)>",
        label: "<b>x</b>",
      },
    ]);
    run(
      file,
      { locale: "en", context: { job: "j1" } },
      host({ id: "j1", state: "failed" }, evil),
    );
    await settle();
    expect(root().querySelector("b, img")).toBeNull();
  });

  afterEach(() => vi.restoreAllMocks());
});

describe("tagging panel", () => {
  const file = "tagging/ui/panel.js";
  const store =
    (value: string | null): Call =>
    (m, p) => {
      if (m === "storage.get") {
        expect(p).toEqual({ key: "tags.j1" });
        return value === null
          ? { found: false, value: null }
          : { found: true, value };
      }
      return { applied: true };
    };

  it("shows the tags of the job", async () => {
    run(file, { locale: "en", context: { job: "j1" } }, store('["4K","Big"]'));
    await settle();
    expect(
      [...root().querySelectorAll("li")].map((l) => l.textContent),
    ).toEqual(["4K", "Big"]);
  });

  it("says so when there are none, in the language of the interface", async () => {
    run(file, { locale: "nl", context: { job: "j1" } }, store(null));
    await settle();
    expect(root().textContent).toContain("geen tags");
    run(file, { locale: "en", context: { job: "j1" } }, store("not json"));
    await settle();
    expect(root().textContent).toContain("no tags");
  });

  it("draws a tag as text", async () => {
    run(file, { locale: "en", context: { job: "j1" } }, store('["<i>x</i>"]'));
    await settle();
    expect(root().querySelector("i")).toBeNull();
    expect(root().textContent).toBe("<i>x</i>");
  });
});
