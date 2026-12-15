import { readdirSync, readFileSync } from "node:fs";
import { join } from "node:path";
import { describe, expect, it } from "vitest";
import { buildManifest, manifestVersion } from "./manifest.ts";

const root = join(import.meta.dirname, "..");
const read = (p: string) => readFileSync(join(root, p), "utf8");

describe("manifest", () => {
  const chrome = buildManifest("chrome", { version: "0.9.0" });
  const firefox = buildManifest("firefox", { version: "0.9.0" });

  it("is Manifest V3 for both browsers", () => {
    expect(chrome.manifest_version).toBe(3);
    expect(firefox.manifest_version).toBe(3);
  });

  it("asks for the minimum at install: no host access, no page access", () => {
    for (const m of [chrome, firefox]) {
      expect(m.permissions).toEqual([
        "contextMenus",
        "storage",
        "notifications",
      ]);
      expect(m.host_permissions).toBeUndefined();
      expect(m.content_scripts).toBeUndefined();
      expect(JSON.stringify(m)).not.toContain("<all_urls>");
      expect(JSON.stringify(m)).not.toContain('"tabs"');
      expect(JSON.stringify(m)).not.toContain("activeTab");
      expect(m.optional_permissions).toEqual(["downloads", "scripting"]);
      expect(m.optional_host_permissions).toEqual([
        "http://*/*",
        "https://*/*",
      ]);
    }
  });

  it("differs only where the browsers differ", () => {
    expect(chrome.background).toEqual({ service_worker: "background.js" });
    expect(firefox.background).toEqual({ scripts: ["background.js"] });
    expect(chrome.browser_specific_settings).toBeUndefined();
    const gecko = (
      firefox.browser_specific_settings as { gecko: Record<string, unknown> }
    ).gecko;
    expect(gecko.id).toMatch(/^[\w.-]+@[\w.-]+$/);
    expect(gecko.data_collection_permissions).toEqual({ required: ["none"] });
    const strip = (m: Record<string, unknown>) => {
      const rest = { ...m };
      for (const k of [
        "background",
        "browser_specific_settings",
        "minimum_chrome_version",
      ])
        delete rest[k];
      return rest;
    };
    expect(strip(chrome)).toEqual(strip(firefox));
  });

  it("the end-to-end build adds only the loopback test origin", () => {
    expect(
      buildManifest("chrome", { version: "0.9.0", e2e: true }).host_permissions,
    ).toEqual(["http://127.0.0.1/*"]);
    expect(
      buildManifest("chrome", { version: "0.9.0" }).host_permissions,
    ).toBeUndefined();
  });

  it("turns release tags into store versions", () => {
    expect(manifestVersion("v0.10.0")).toEqual({
      version: "0.10.0",
      name: "0.10.0",
    });
    expect(manifestVersion("v1.2.3-rc1")).toEqual({
      version: "1.2.3",
      name: "1.2.3-rc1",
    });
    expect(() => manifestVersion("main")).toThrow();
    expect(
      buildManifest("chrome", { version: "v1.2.3-rc1" }).version_name,
    ).toBe("1.2.3-rc1");
    expect(
      buildManifest("firefox", { version: "v1.2.3-rc1" }).version_name,
    ).toBeUndefined();
  });

  it("every localized key exists in English and Dutch, and every message the code uses is defined", () => {
    const en = JSON.parse(read("_locales/en/messages.json")) as Record<
      string,
      { message: string }
    >;
    const nl = JSON.parse(read("_locales/nl/messages.json")) as Record<
      string,
      { message: string }
    >;
    expect(Object.keys(nl).sort()).toEqual(Object.keys(en).sort());
    for (const k of Object.keys(en)) expect(nl[k]?.message, k).toBeTruthy();
    const used = new Set<string>(["extName", "extDescription"]);
    for (const f of readdirSync(join(root, "src")).filter(
      (n) => n.endsWith(".ts") && !n.endsWith(".test.ts"),
    )) {
      const src = read(`src/${f}`);
      for (const m of src.matchAll(/(?:\bt\(|key: )"(\w+)"/g))
        used.add(m[1] as string);
      for (const m of src.matchAll(/notifyTitle\w+/g)) used.add(m[0]);
    }
    for (const m of read("static/options.html").matchAll(/data-i18n="(\w+)"/g))
      used.add(m[1] as string);
    for (const k of used)
      expect(en[k], `message ${k} is missing`).toBeDefined();
    // The manifest refers to messages of its own.
    expect(chrome.name).toBe("__MSG_extName__");
    expect(en.extName?.message.length).toBeLessThanOrEqual(45);
    expect(en.extDescription?.message.length).toBeLessThanOrEqual(132);
  });

  it("keeps the key on this device: storage.sync is never used", () => {
    for (const f of readdirSync(join(root, "src")).filter(
      (n) => n.endsWith(".ts") && !n.endsWith(".test.ts"),
    )) {
      const code = read(`src/${f}`)
        .split("\n")
        .filter((l) => !l.trim().startsWith("//"))
        .join("\n");
      expect(code, f).not.toMatch(/storage\.sync|\.sync\b/);
    }
  });

  it("reads nothing from pages: no tabs, history or cookies API and no remote code", () => {
    for (const f of readdirSync(join(root, "src")).filter(
      (n) => n.endsWith(".ts") && !n.endsWith(".test.ts"),
    )) {
      const src = read(`src/${f}`);
      expect(src, f).not.toMatch(
        /\.tabs\.|\.history\.|\.cookies\.|\.webRequest\.|eval\(|new Function/,
      );
    }
  });
});
