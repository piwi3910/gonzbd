import { afterEach, describe, expect, it, vi } from "vitest";
import { installFakeChrome } from "./fakechrome.ts";
import {
  dropHostPermission,
  dropMagnetPermission,
  hasDownloadsPermission,
  hasHostPermission,
  MAGNET_PATTERNS,
  originPattern,
  requestDownloadsPermission,
  requestHostPermission,
  requestMagnetPermission,
  sameOrigin,
} from "./permissions.ts";

afterEach(() => vi.unstubAllGlobals());

describe("permissions", () => {
  it("names the origin of the address and nothing wider", () => {
    expect(originPattern("https://g.example/gonzbd/")).toBe(
      "https://g.example/*",
    );
    expect(originPattern("http://192.168.1.5:8080")).toBe(
      "http://192.168.1.5:8080/*",
    );
    expect(() => originPattern("not an address")).toThrow();
  });

  it("requests the gonzbd origin only, never all URLs", async () => {
    const f = installFakeChrome();
    expect(await requestHostPermission("https://g.example:8443/x")).toBe(true);
    expect(f.fake.permissions.request).toHaveBeenCalledTimes(1);
    expect(f.fake.permissions.request).toHaveBeenCalledWith({
      permissions: [],
      origins: ["https://g.example:8443/*"],
    });
    expect(JSON.stringify(f.fake.permissions.request.mock.calls)).not.toContain(
      "<all_urls>",
    );
    expect(await hasHostPermission("https://g.example:8443")).toBe(true);
    expect(await hasHostPermission("https://other.example")).toBe(false);
  });

  it("does not ask again for what is granted", async () => {
    const f = installFakeChrome({
      granted: { origins: ["https://g.example/*"] },
    });
    expect(await requestHostPermission("https://g.example")).toBe(true);
    expect(f.fake.permissions.request).not.toHaveBeenCalled();
  });

  it("reports a refusal", async () => {
    installFakeChrome({ allow: false });
    expect(await requestHostPermission("https://g.example")).toBe(false);
    expect(await requestDownloadsPermission()).toBe(false);
    expect(await requestMagnetPermission()).toBe(false);
  });

  it("asks for downloads only when catching downloads is switched on", async () => {
    const f = installFakeChrome();
    expect(await hasDownloadsPermission()).toBe(false);
    expect(await requestDownloadsPermission()).toBe(true);
    expect(f.fake.permissions.request).toHaveBeenCalledWith({
      permissions: ["downloads"],
      origins: [],
    });
    expect(await hasDownloadsPermission()).toBe(true);
  });

  it("asks for the page access of magnet clicks only on that switch, and gives it back", async () => {
    const f = installFakeChrome();
    expect(await requestMagnetPermission()).toBe(true);
    expect(f.fake.permissions.request).toHaveBeenCalledWith({
      permissions: ["scripting"],
      origins: MAGNET_PATTERNS,
    });
    expect(MAGNET_PATTERNS).toEqual(["http://*/*", "https://*/*"]);
    await dropMagnetPermission();
    expect(f.granted.origins.size).toBe(0);
    expect(f.granted.permissions.size).toBe(0);
  });

  it("gives back the origin that is no longer used, and ignores an address that does not parse", async () => {
    const f = installFakeChrome({
      granted: { origins: ["https://old.example/*"] },
    });
    await dropHostPermission("https://old.example");
    expect(f.granted.origins.size).toBe(0);
    await dropHostPermission("");
    await dropHostPermission("garbage");
  });

  it("compares origins", () => {
    expect(sameOrigin("https://a.example/x", "https://a.example/y")).toBe(true);
    expect(sameOrigin("https://a.example", "http://a.example")).toBe(false);
    expect(sameOrigin("junk", "https://a.example")).toBeNull();
  });
});
