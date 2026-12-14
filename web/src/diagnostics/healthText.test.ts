import { afterEach, describe, expect, it } from "vitest";
import { setCatalogueForTest } from "../i18n/index.ts";
import nl from "../i18n/nl/index.ts";
import type { HealthCheck } from "./health.ts";
import { checkName, findingText, fixLabel } from "./healthText.ts";

afterEach(() => setCatalogueForTest("en", {}));

const check = (c: Partial<HealthCheck>): HealthCheck => ({
  id: "x",
  title: "Server title",
  severity: "warning",
  detail: "Server detail",
  ...c,
});

describe("health findings in the language in force", () => {
  it("writes a finding from its code and facts, with the plural of the names", () => {
    const one = check({
      code: "servers_no_tls",
      params: { names: ["Eweka"] },
    });
    expect(findingText(one).detail).toMatch(/^Eweka connects without TLS/);
    const two = check({
      code: "servers_no_tls",
      params: { names: ["Eweka", "Newshosting"] },
    });
    expect(findingText(two).detail).toMatch(
      /^Eweka and Newshosting connect without TLS/,
    );
    setCatalogueForTest("nl", nl);
    expect(findingText(one).detail).toMatch(/^Eweka verbindt zonder TLS/);
    expect(findingText(two).detail).toMatch(
      /^Eweka en Newshosting verbinden zonder TLS/,
    );
  });

  it("names the folder by its role and the speed in the speed unit", () => {
    const slow = check({
      code: "folder_slow",
      params: {
        role: "incomplete",
        path: "/data/incomplete",
        bytes_per_sec: 10 * 1024 * 1024,
        line_bytes_per_sec: 0,
      },
    });
    expect(findingText(slow)).toEqual({
      title: "The incomplete folder writes slowly",
      detail: expect.stringContaining("/data/incomplete ran at 10.0 MiB/s."),
    });
    setCatalogueForTest("nl", nl);
    expect(findingText(slow).title).toBe(
      "De map voor onvolledige downloads schrijft traag",
    );
    expect(findingText(slow).detail).toContain("10,0 MiB/s");
  });

  it("starts a list of folders with a capital", () => {
    const f = findingText(
      check({
        code: "folders_overlap",
        params: {
          pairs: [
            {
              a_role: "incomplete",
              a_path: "/d",
              b_role: "complete",
              b_path: "/d/c",
            },
          ],
        },
      }),
    );
    expect(f.detail).toMatch(
      /^The incomplete folder \(\/d\) and the complete folder \(\/d\/c\): /,
    );
  });

  it("says which way the clock is off", () => {
    const ahead = check({
      code: "clock_off",
      params: { seconds: 90, ahead: true, source: "news.example.com" },
    });
    expect(findingText(ahead).detail).toContain(
      "is 1m 30s ahead of news.example.com",
    );
    const behind = check({
      code: "clock_far_off",
      params: { seconds: 90, ahead: false, source: "news.example.com" },
    });
    expect(findingText(behind).title).toBe("The clock is far off");
    expect(findingText(behind).detail).toContain("behind news.example.com");
  });

  it("shows the server's English text for a code this build does not know", () => {
    setCatalogueForTest("nl", nl);
    expect(findingText(check({ code: "from_the_future" }))).toEqual({
      title: "Server title",
      detail: "Server detail",
    });
    expect(findingText(check({}))).toEqual({
      title: "Server title",
      detail: "Server detail",
    });
    expect(checkName("from_the_future")).toBe("from_the_future");
    expect(fixLabel({ label: "Open the new screen", href: "#/new" })).toBe(
      "Open the new screen",
    );
  });

  it("translates the link to the setting", () => {
    const fix = { label: "Open Servers", href: "#/servers" };
    expect(fixLabel(fix)).toBe("Open Servers");
    setCatalogueForTest("nl", nl);
    expect(fixLabel(fix)).toBe("Servers openen");
    expect(checkName("clock")).toBe("klok");
  });
});
