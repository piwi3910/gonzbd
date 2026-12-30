import { afterEach, describe, expect, it } from "vitest";
import {
  formatBytes,
  formatClock,
  formatDate,
  formatDayMonth,
  formatDuration,
  formatEta,
  formatList,
  formatMoney,
  formatNumber,
  formatPercent,
  formatSpeed,
  formatSpeedNumber,
  joinText,
  localizeRates,
  setSpeedMode,
  speedChartUnit,
} from "./format.ts";
import { setCatalogueForTest } from "./i18n/index.ts";
import { formatMessage } from "./i18n/message.ts";
import nl from "./i18n/nl/index.ts";

afterEach(() => setCatalogueForTest("en", {}));
const dutch = () => setCatalogueForTest("nl", nl);

describe("formats for the language in force", () => {
  it("English keeps the formats the interface always had", () => {
    expect(formatBytes(1536)).toBe("1.5 KiB");
    expect(formatBytes(5 * 1024 ** 3)).toBe("5.0 GiB");
    expect(formatSpeed(12.5 * 1024 ** 2)).toBe("12.5 MiB/s");
    expect(formatSpeed(12_500_000, "bits")).toBe("100 Mbit/s");
    expect(formatSpeedNumber(95.4 * 1024 ** 2)).toBe("95.4");
    expect(formatEta(252)).toBe("4m 12s");
    expect(formatEta(3780)).toBe("1h 03m");
    expect(formatDuration(3 * 86400 + 4 * 3600)).toBe("3d 4h");
    expect(formatNumber(1234567.891)).toBe("1,234,567.891");
    expect(formatPercent(0.425, 1)).toBe("42.5%");
    expect(formatMoney(1.24, "USD")).toBe("$1.24");
    expect(formatDate("2026-12-14T15:42:00Z")).toContain("2026");
  });

  it("Dutch uses a decimal comma, dot-grouped thousands and its own unit letters", () => {
    dutch();
    expect(formatBytes(1536)).toBe("1,5 KiB");
    expect(formatSpeed(12.5 * 1024 ** 2)).toBe("12,5 MiB/s");
    expect(formatSpeed(1.5 * 125_000 * 1000, "bits")).toBe("1,5 Gbit/s");
    expect(formatSpeedNumber(95.4 * 1024 ** 2)).toBe("95,4");
    expect(formatNumber(1234567.891)).toBe("1.234.567,891");
    expect(formatPercent(0.425, 1)).toBe("42,5%");
    expect(formatEta(3780)).toBe("1u 03m");
    expect(formatDuration(3 * 86400 + 4 * 3600)).toBe("3d 4u");
    expect(formatEta(252)).toBe("4m 12s");
  });

  it("writes dates and clock times the way the language does", () => {
    const iso = "2026-12-14T15:42:00";
    const en = formatDate(iso);
    dutch();
    const nlText = formatDate(iso);
    expect(en).toMatch(/12\/14\/2026/);
    expect(nlText).toMatch(/14-12-2026/);
    expect(formatClock(iso)).toBe("15:42");
  });

  it("writes amounts of money in the language, with the currency kept", () => {
    dutch();
    expect(formatMoney(1234.5, "EUR").replace(/\s/g, " ")).toBe("€ 1.234,50");
  });

  it("keeps the unknown values an em dash", () => {
    dutch();
    expect(formatEta(NaN)).toBe("—");
    expect(formatDuration(-1)).toBe("—");
    expect(formatDate("not a date")).toBe("—");
    expect(formatBytes(-1)).toBe("0 B");
  });

  it("joins a list the way the language does", () => {
    expect(formatList(["a", "b", "c"])).toBe("a, b, and c");
    expect(formatList(["a"])).toBe("a");
    dutch();
    expect(formatList(["a", "b", "c"])).toBe("a, b en c");
  });
});

describe("formats in the eleven added languages (GONZBD-216)", () => {
  const as = (code: string) => setCatalogueForTest(code, {});
  const flat = (s: string) => s.replace(/[\s  ]/g, " ");

  it("numbers follow the locale's separators", () => {
    const cases: [string, string][] = [
      ["de", "1.234.567,891"],
      ["fr", "1 234 567,891"],
      ["es", "1.234.567,891"],
      ["it", "1.234.567,891"],
      ["pt-BR", "1.234.567,891"],
      ["pl", "1 234 567,891"],
      ["sv", "1 234 567,891"],
      ["cs", "1 234 567,891"],
      ["ru", "1 234 567,891"],
      // The CJK languages group by thousands like English.
      ["zh-CN", "1,234,567.891"],
      ["ja", "1,234,567.891"],
    ];
    for (const [code, want] of cases) {
      as(code);
      expect(flat(formatNumber(1234567.891)), code).toBe(want);
    }
  });

  it("sizes and speeds use the locale's decimal separator", () => {
    as("de");
    expect(formatBytes(1536)).toBe("1,5 KiB");
    as("ru");
    expect(formatSpeed(12.5 * 1024 ** 2)).toContain("12,5");
    as("ja");
    expect(formatBytes(1536)).toBe("1.5 KiB");
    as("zh-CN");
    expect(formatPercent(0.425, 1)).toBe("42.5%");
  });

  it("dates, clocks and the day of a backup follow the language", () => {
    const iso = "2026-12-14T15:42:00";
    as("de");
    expect(formatDate(iso)).toMatch(/14\.12\.2026/);
    as("ja");
    expect(formatDate(iso)).toMatch(/2026\/12\/14/);
    as("zh-CN");
    expect(formatDate(iso)).toMatch(/2026\/12\/14/);
    expect(formatClock(iso)).toBe("15:42");
    expect(formatDayMonth(iso)).toBe("12月14日");
    as("ja");
    expect(formatDayMonth(iso)).toBe("12月14日");
    as("ru");
    expect(formatDayMonth(iso)).toMatch(/^14 дек/);
    as("en");
    expect(formatDayMonth(iso)).toBe("14 Dec");
  });

  it("joins lists with the language's word", () => {
    as("de");
    expect(formatList(["a", "b", "c"])).toBe("a, b und c");
    as("ja");
    expect(formatList(["a", "b", "c"])).toBe("a、b、c");
    as("zh-CN");
    expect(formatList(["a", "b", "c"])).toBe("a、b和c");
  });

  it("sentences are joined with a space, except in Chinese and Japanese", () => {
    expect(joinText("A.", "", null, "B.")).toBe("A. B.");
    as("zh-CN");
    expect(joinText(" 甲。", "乙。 ")).toBe("甲。乙。");
    as("ja");
    expect(joinText("甲。", false, "乙。")).toBe("甲。乙。");
  });

  it("plural forms come from Intl for Polish, Czech and Russian", () => {
    const pl =
      "{n, plural, one {# plik} few {# pliki} many {# plików} other {# pliku}}";
    expect(
      [1, 2, 5, 12, 22, 25, 1.5].map((n) => formatMessage(pl, "pl", { n })),
    ).toEqual([
      "1 plik",
      "2 pliki",
      "5 plików",
      "12 plików",
      "22 pliki",
      "25 plików",
      "1,5 pliku",
    ]);
    const cs =
      "{n, plural, one {# soubor} few {# soubory} many {# souboru} other {# souborů}}";
    expect([1, 3, 5, 1.5].map((n) => formatMessage(cs, "cs", { n }))).toEqual([
      "1 soubor",
      "3 soubory",
      "5 souborů",
      "1,5 souboru",
    ]);
    const ru =
      "{n, plural, one {# файл} few {# файла} many {# файлов} other {# файла}}";
    expect(
      [1, 2, 5, 11, 21, 104, 1.5].map((n) =>
        flat(formatMessage(ru, "ru", { n })),
      ),
    ).toEqual([
      "1 файл",
      "2 файла",
      "5 файлов",
      "11 файлов",
      "21 файл",
      "104 файла",
      "1,5 файла",
    ]);
  });

  it("Chinese and Japanese have one plural form, and French counts 0 as singular", () => {
    expect(formatMessage("{n, plural, other {# 个}}", "zh-CN", { n: 1 })).toBe(
      "1 个",
    );
    expect(formatMessage("{n, plural, other {#件}}", "ja", { n: 12345 })).toBe(
      "12,345件",
    );
    const fr = "{n, plural, one {# fichier} other {# fichiers}}";
    expect([0, 1, 2].map((n) => formatMessage(fr, "fr", { n }))).toEqual([
      "0 fichier",
      "1 fichier",
      "2 fichiers",
    ]);
  });
});

describe("every speed follows the bytes/bits setting (GONZBD-354)", () => {
  afterEach(() => setSpeedMode("bytes"));

  // Fails if one of the speed formats keeps a unit of its own when the setting changes.
  it("formatSpeed, the chart unit, the chart numbers and rates in prose switch together", () => {
    const bps = 12_500_000;
    expect(formatSpeed(bps)).toBe("11.9 MiB/s");
    expect(speedChartUnit()).toEqual({ unit: "MiB/s", scale: 1024 ** 2 });
    expect(formatSpeedNumber(bps)).toBe("11.9");
    expect(localizeRates("limited to 50.0 MiB/s")).toBe(
      "limited to 50.0 MiB/s",
    );
    setSpeedMode("bits");
    expect(formatSpeed(bps)).toBe("100 Mbit/s");
    expect(speedChartUnit()).toEqual({ unit: "Mbit/s", scale: 125_000 });
    expect(formatSpeedNumber(bps)).toBe("100.0");
    expect(localizeRates("limited to 50.0 MiB/s")).toBe(
      "limited to 419 Mbit/s",
    );
  });
});
