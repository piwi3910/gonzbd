import { useEffect, useState } from "react";
import { api } from "../api/client.ts";
import type { Category } from "../api/types.ts";
import { Checkbox } from "../ds/index.ts";
import { t } from "../i18n/index.ts";

/** The default category is "*" in the API and in the allowed list. */
const DEFAULT = "*";

/**
 * Which categories a user of the user role may add downloads to (GONZBD-ADR-20). The admin picks
 * them; output goes to each category's folder, so the library paths stay with the admin.
 */
export function AllowedCategories({
  value,
  onChange,
}: {
  value: string[];
  onChange: (next: string[]) => void;
}) {
  const [names, setNames] = useState<string[]>([DEFAULT]);
  useEffect(() => {
    let off = false;
    api<{ categories: Category[] }>("/api/v1/categories").then(
      (r) => {
        if (!off)
          setNames([
            DEFAULT,
            ...(r.categories ?? [])
              .map((c) => c.name)
              .filter((n) => n && n !== DEFAULT),
          ]);
      },
      () => undefined,
    );
    return () => {
      off = true;
    };
  }, []);
  // A category that was taken away since stays visible while it is allowed, so it can be removed.
  const all = [
    ...names,
    ...value.filter(
      (v) => !names.some((n) => n.toLowerCase() === v.toLowerCase()),
    ),
  ];
  const has = (n: string) =>
    value.some((v) => v.toLowerCase() === n.toLowerCase());
  const toggle = (n: string) =>
    onChange(
      has(n)
        ? value.filter((v) => v.toLowerCase() !== n.toLowerCase())
        : [...value, n],
    );
  return (
    <fieldset className="gz-set-cats">
      <legend>{t("settings.usersBox.categories")}</legend>
      <p className="gz-set-note">{t("settings.usersBox.categories.hint")}</p>
      <div className="gz-set-cats__list">
        {all.map((n) => (
          <Checkbox
            key={n}
            label={
              n === DEFAULT ? t("settings.usersBox.categories.default") : n
            }
            checked={has(n)}
            onChange={() => toggle(n)}
          />
        ))}
      </div>
      {value.length === 0 && (
        <p className="gz-set-note" role="status">
          {t("settings.usersBox.categories.none")}
        </p>
      )}
    </fieldset>
  );
}
