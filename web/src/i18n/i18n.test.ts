import { act, render, screen } from "@testing-library/react";
import { createElement } from "react";
import { afterEach, beforeEach, describe, expect, it } from "vitest";
import { LanguageBoundary } from "./Boundary.tsx";
import {
  LANGUAGES,
  getLanguage,
  resolveLanguage,
  setCatalogueForTest,
  setLanguagePref,
  storedLanguagePref,
  t,
  useLanguage,
} from "./index.ts";
import { formatMessage, paramNames } from "./message.ts";
import type { ArgNames, ArgsOf } from "./types.ts";

/** An in-memory Storage: the test runtime has no usable localStorage. */
function fakeStorage(): Storage {
  const m = new Map<string, string>();
  return {
    get length() {
      return m.size;
    },
    clear: () => m.clear(),
    getItem: (k) => m.get(k) ?? null,
    key: (i) => [...m.keys()][i] ?? null,
    removeItem: (k) => void m.delete(k),
    setItem: (k, v) => void m.set(k, String(v)),
  };
}

beforeEach(() => {
  Object.defineProperty(window, "localStorage", {
    value: fakeStorage(),
    configurable: true,
  });
});
afterEach(() => setCatalogueForTest("en", {}));

describe("messages", () => {
  it("fills in arguments and formats numbers for the language", () => {
    expect(
      formatMessage("{n} files in {dir}", "en", { n: 1234.5, dir: "/a" }),
    ).toBe("1,234.5 files in /a");
    expect(formatMessage("{n} bestanden", "nl", { n: 1234.5 })).toBe(
      "1.234,5 bestanden",
    );
  });

  it("chooses the plural form of the language", () => {
    const m = "{n, plural, =0 {no files} one {# file} other {# files}}";
    expect(formatMessage(m, "en", { n: 0 })).toBe("no files");
    expect(formatMessage(m, "en", { n: 1 })).toBe("1 file");
    expect(formatMessage(m, "en", { n: 2500 })).toBe("2,500 files");
    // Polish has four forms; the rules come from Intl, not from us.
    const pl =
      "{n, plural, one {# plik} few {# pliki} many {# plików} other {# pliku}}";
    expect(formatMessage(pl, "pl", { n: 3 })).toBe("3 pliki");
    expect(formatMessage(pl, "pl", { n: 5 })).toBe("5 plików");
  });

  it("selects on a word and nests arguments in a plural", () => {
    const m =
      "{kind, select, job {Job {name}} other {Item}}: {n, plural, one {# left} other {# left over}}";
    expect(formatMessage(m, "en", { kind: "job", name: "x", n: 1 })).toBe(
      "Job x: 1 left",
    );
    expect(formatMessage(m, "en", { kind: "zzz", name: "x", n: 4 })).toBe(
      "Item: 4 left over",
    );
  });

  it("lists the arguments of a message", () => {
    expect(
      paramNames("{b} and {a, plural, one {# x {c}} other {# xs}}"),
    ).toEqual(["a", "b", "c"]);
  });

  it("refuses a broken message instead of printing it", () => {
    expect(() =>
      formatMessage("{n, plural, one # file}", "en", { n: 1 }),
    ).toThrow();
    expect(() =>
      formatMessage("{n, ordinal, other {#}}", "en", { n: 1 }),
    ).toThrow();
  });
});

describe("t()", () => {
  it("returns English by default and with arguments", () => {
    expect(t("common.save")).toBe("Save");
    expect(
      t("settings.general.restartBody", { running: "/", saved: "/g" }),
    ).toBe("gonzbd serves under / now; the saved base URL is /g.");
  });

  it("falls back to English for a key the language lacks", () => {
    setCatalogueForTest("nl", { "common.save": "Opslaan" });
    expect(t("common.save")).toBe("Opslaan");
    expect(t("common.cancel")).toBe("Cancel");
  });

  it("checks the arguments at compile time", () => {
    // These lines are checked by tsc (npm run build); the calls never run.
    const never = () => {
      // @ts-expect-error a message with arguments needs them
      t("settings.general.restartBody");
      // @ts-expect-error a missing argument
      t("settings.general.restartBody", { running: "/" });
      // @ts-expect-error an argument the message does not have
      t("common.save", { n: 1 });
      // @ts-expect-error a key that does not exist
      t("common.nope");
    };
    expect(never).toBeTypeOf("function");
    const names: ArgNames<"{n, plural, one {# file} other {# files}} in {dir}"> =
      "n";
    const dir: ArgNames<"{n, plural, one {# file} other {# files}} in {dir}"> =
      "dir";
    // @ts-expect-error plural case labels are not arguments
    const label: ArgNames<"{n, plural, one {# file} other {# files}}"> = "one";
    const none: ArgsOf<"Plain"> = [];
    expect([names, dir, label, none]).toBeTruthy();
  });
});

describe("the language list", () => {
  it("names each language in itself", () => {
    const names = Object.fromEntries(LANGUAGES.map((l) => [l.code, l.name]));
    expect(names).toEqual({
      en: "English",
      nl: "Nederlands",
      de: "Deutsch",
      fr: "Français",
      es: "Español",
      it: "Italiano",
      "pt-BR": "Português (Brasil)",
      pl: "Polski",
      sv: "Svenska",
      cs: "Čeština",
      "zh-CN": "简体中文",
      ja: "日本語",
      ru: "Русский",
    });
  });

  it("marks every language a machine draft until a reviewer approves it", () => {
    const reviewed = LANGUAGES.filter((l) => l.reviewed).map((l) => l.code);
    // Flipping a flag is the reviewer's pull request (docs/translations.md):
    // this list changes only with it.
    expect(reviewed).toEqual(["en", "nl"]);
    for (const l of LANGUAGES.filter((l) => !l.reviewed))
      expect(typeof l.reviewed, l.code).toBe("boolean");
  });

  it("labels a draft in the picker's language, from the catalogue", async () => {
    expect(t("settings.general.language.machineDraft")).toBe("machine draft");
    await setLanguagePref("de");
    expect(t("settings.general.language.machineDraft")).toBe(
      "Maschinenentwurf",
    );
    await setLanguagePref("en");
  });

  it("loads every language's catalogue and sets the document language", async () => {
    for (const l of LANGUAGES) {
      await setLanguagePref(l.code);
      expect(getLanguage()).toBe(l.code);
      expect(document.documentElement.lang).toBe(l.code);
      if (l.code !== "en") expect(t("common.cancel")).not.toBe("Cancel");
    }
    await setLanguagePref("en");
  });
});

describe("messages in the added languages", () => {
  it("accepts an empty plural body kept only to carry the count", () => {
    // zh-CN writes "{count, plural, other {}}" where the sentence needs no number.
    expect(
      formatMessage("共 {n} 项{count, plural, other {}}。", "zh-CN", {
        n: 3,
        count: 2,
      }),
    ).toBe("共 3 项。");
    expect(paramNames("{count, plural, other {}}")).toEqual(["count"]);
  });
});

describe("language choice", () => {
  it("follows the browser when the preference is auto, by primary subtag", () => {
    expect(resolveLanguage("auto", ["nl-BE", "en"])).toBe("nl");
    expect(resolveLanguage(undefined, ["xx-XX", "nl"])).toBe("nl");
    expect(resolveLanguage("auto", ["tr-TR", "ko"])).toBe("en");
    expect(resolveLanguage("auto", [])).toBe("en");
  });

  it("maps the browser's tags to the eleven added languages", () => {
    for (const [tag, code] of [
      ["de-AT", "de"],
      ["fr-CA", "fr"],
      ["es-MX", "es"],
      ["it-CH", "it"],
      ["pl", "pl"],
      ["sv-FI", "sv"],
      ["cs-CZ", "cs"],
      ["ja-JP", "ja"],
      ["ru-RU", "ru"],
      ["pt-BR", "pt-BR"],
      ["pt", "pt-BR"],
      ["pt-PT", "pt-BR"],
      ["zh-CN", "zh-CN"],
      ["zh-Hans", "zh-CN"],
      ["zh-Hans-CN", "zh-CN"],
      ["zh-SG", "zh-CN"],
      ["zh", "zh-CN"],
    ] as const) {
      expect(resolveLanguage("auto", [tag]), tag).toBe(code);
    }
  });

  it("does not show Traditional Chinese readers the Simplified script", () => {
    for (const tag of ["zh-TW", "zh-Hant", "zh-HK", "zh-Hant-TW", "zh-MO"]) {
      expect(resolveLanguage("auto", [tag]), tag).toBe("en");
    }
    // The next browser language still counts.
    expect(resolveLanguage("auto", ["zh-TW", "de"])).toBe("de");
  });

  it("accepts a stored choice in any case and with a region", () => {
    expect(resolveLanguage("PT-br", ["en"])).toBe("pt-BR");
    expect(resolveLanguage("zh-CN", ["en"])).toBe("zh-CN");
    expect(resolveLanguage("de-CH", ["en"])).toBe("de");
  });

  it("prefers the setting over the browser", () => {
    expect(resolveLanguage("en", ["nl"])).toBe("en");
    expect(resolveLanguage("nl", ["en"])).toBe("nl");
    expect(resolveLanguage("nl-NL", ["en"])).toBe("nl");
    expect(resolveLanguage("xx", ["nl"])).toBe("nl");
  });

  it("loads the catalogue, remembers the choice and sets the document language", async () => {
    await setLanguagePref("nl");
    expect(getLanguage()).toBe("nl");
    expect(t("common.cancel")).toBe("Annuleren");
    expect(storedLanguagePref()).toBe("nl");
    expect(document.documentElement.lang).toBe("nl");
    await setLanguagePref("en");
    expect(t("common.cancel")).toBe("Cancel");
  });

  it("draws the screen again in the new language", async () => {
    function Probe() {
      useLanguage();
      return createElement("button", null, t("common.cancel"));
    }
    render(createElement(LanguageBoundary, null, createElement(Probe)));
    expect(screen.getByRole("button", { name: "Cancel" })).toBeTruthy();
    await act(() => setLanguagePref("nl"));
    expect(screen.getByRole("button", { name: "Annuleren" })).toBeTruthy();
  });
});
