import { t } from "../i18n/index.ts";
import { useEffect, useId, useMemo, useRef, useState } from "react";
import { Icon, Input } from "../ds/index.ts";
import { formatZoneNow } from "./instance.ts";

/** The current time in a zone, ticking every second. */
export function ZoneClock({ zone, label }: { zone: string; label?: string }) {
  const [now, setNow] = useState(() => new Date());
  useEffect(() => {
    const timer = setInterval(() => setNow(new Date()), 1000);
    return () => clearInterval(timer);
  }, []);
  const text = formatZoneNow(zone, now);
  if (!text) return null;
  return (
    <span
      className="gz-tz__clock"
      role="timer"
      aria-label={label ?? t("settings.timeZoneField.currentTime")}
    >
      <Icon name="clock" size={13} />
      <span className="gz-tz__time">{text}</span>
    </span>
  );
}

/** A searchable list of IANA zones: type to narrow it, arrows and Enter to pick. */
export function TimeZonePicker({
  value,
  zones,
  onChange,
  disabled,
  error,
  label = t("settings.timeZoneField.label"),
}: {
  value: string;
  zones: string[];
  onChange: (zone: string) => void;
  disabled?: boolean;
  error?: string;
  label?: string;
}) {
  const [open, setOpen] = useState(false);
  const [query, setQuery] = useState<string | null>(null);
  const [active, setActive] = useState(0);
  const listId = useId();
  const listRef = useRef<HTMLUListElement>(null);
  const q = (query ?? "").trim().toLowerCase().replace(/\s+/g, "_");
  const shown = useMemo(
    () => (q ? zones.filter((z) => z.toLowerCase().includes(q)) : zones),
    [zones, q],
  );

  useEffect(() => {
    if (!open) return;
    listRef.current
      ?.querySelector<HTMLElement>('[aria-selected="true"]')
      ?.scrollIntoView?.({ block: "nearest" });
  }, [open, active]);

  const close = () => {
    setOpen(false);
    setQuery(null);
  };
  const pick = (z: string) => {
    onChange(z);
    close();
  };
  const openList = () => {
    if (open) return;
    setOpen(true);
    setQuery("");
    setActive(Math.max(0, zones.indexOf(value)));
  };

  return (
    <div
      className="gz-tz"
      onBlur={(e) => {
        if (!e.currentTarget.contains(e.relatedTarget)) close();
      }}
    >
      <Input
        size="sm"
        role="combobox"
        aria-label={label}
        aria-expanded={open}
        aria-controls={open ? listId : undefined}
        aria-autocomplete="list"
        aria-activedescendant={
          open && shown[active] ? `${listId}-${active}` : undefined
        }
        autoComplete="off"
        spellCheck={false}
        disabled={disabled}
        error={error}
        value={open ? (query ?? "") : value}
        placeholder={open ? value : undefined}
        onClick={openList}
        onChange={(e) => {
          const v = e.target.value;
          setQuery(open || !v.startsWith(value) ? v : v.slice(value.length));
          setOpen(true);
          setActive(0);
        }}
        onKeyDown={(e) => {
          if (e.key === "ArrowDown" || e.key === "ArrowUp") {
            e.preventDefault();
            if (!open) return openList();
            const step = e.key === "ArrowDown" ? 1 : -1;
            setActive((a) => Math.min(shown.length - 1, Math.max(0, a + step)));
          } else if (e.key === "Enter" && open) {
            e.preventDefault();
            if (shown[active]) pick(shown[active]);
          } else if (e.key === "Escape" && open) {
            e.preventDefault();
            e.stopPropagation();
            close();
          }
        }}
      />
      {open && (
        <ul
          ref={listRef}
          id={listId}
          role="listbox"
          aria-label={t("settings.timeZoneField.choices", { label })}
          className="gz-tz__list"
        >
          {shown.length === 0 && (
            <li className="gz-tz__none" role="presentation">
              {t("settings.timeZoneField.none")}
            </li>
          )}
          {shown.map((z, i) => (
            <li
              key={z}
              id={`${listId}-${i}`}
              role="option"
              aria-selected={i === active}
              className={
                "gz-tz__opt" + (z === value ? " gz-tz__opt--current" : "")
              }
              onMouseDown={(e) => e.preventDefault()}
              onClick={() => pick(z)}
              onMouseMove={() => i !== active && setActive(i)}
            >
              {z}
            </li>
          ))}
        </ul>
      )}
    </div>
  );
}
