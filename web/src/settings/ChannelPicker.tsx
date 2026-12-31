import { useMemo, useState } from "react";
import { groupLabel, GROUPS, type ChannelType } from "../activity/model.ts";
import { Icon, Input, Modal } from "../ds/index.ts";
import { t } from "../i18n/index.ts";
import { EmptyBlock, FilterBar } from "../v2/index.ts";
import "./v2notify.css";

/** True when a provider matches what the person typed (label, kind, group or summary). */
export const matchesType = (ty: ChannelType, q: string): boolean => {
  const n = q.trim().toLowerCase();
  if (!n) return true;
  return [ty.label, ty.kind, ty.group, ty.summary ?? ""].some((s) =>
    s.toLowerCase().includes(n),
  );
};

/**
 * The channel picker (G2SettingsNotify): every provider the server offers, searchable and filtered by
 * group, instead of a menu that grows with each provider.
 */
export function ChannelPicker({
  types,
  onPick,
  onClose,
}: {
  types: ChannelType[];
  onPick: (t: ChannelType) => void;
  onClose: () => void;
}) {
  const [q, setQ] = useState("");
  const [group, setGroup] = useState("all");
  const groups = useMemo(
    () => [
      ...GROUPS.filter((g) => types.some((ty) => ty.group === g)),
      ...[...new Set(types.map((ty) => ty.group))].filter(
        (g) => !GROUPS.includes(g),
      ),
    ],
    [types],
  );
  const rank = (g: string) => {
    const i = GROUPS.indexOf(g);
    return i < 0 ? GROUPS.length : i;
  };
  const shown = [...types]
    .sort((a, b) => rank(a.group) - rank(b.group))
    .filter(
      (ty) => (group === "all" || ty.group === group) && matchesType(ty, q),
    );
  return (
    <Modal
      title={t("v2n.picker.title")}
      description={t("v2n.picker.count", { count: types.length })}
      onClose={onClose}
      width={640}
    >
      <div className="gz-n2-picker">
        <Input
          label={t("v2n.picker.search")}
          value={q}
          autoFocus
          onChange={(e) => setQ(e.target.value)}
        />
        <FilterBar
          label={t("v2n.picker.group")}
          value={group}
          onChange={setGroup}
          options={[
            { value: "all", label: t("v2n.picker.all") },
            ...groups.map((g) => ({ value: g, label: groupLabel(g) })),
          ]}
        />
        {shown.length === 0 ? (
          <EmptyBlock
            icon="search"
            title={t("v2n.picker.none", { query: q })}
          />
        ) : (
          <ul className="gz-n2-picker__grid" aria-label={t("v2n.picker.title")}>
            {shown.map((ty) => (
              <li key={ty.kind}>
                <button
                  type="button"
                  className="gz-n2-picker__item"
                  onClick={() => onPick(ty)}
                >
                  <Icon name="bell" size={15} />
                  <span>
                    <strong>{ty.label}</strong>
                    <span className="gz-n2-muted">{groupLabel(ty.group)}</span>
                  </span>
                </button>
              </li>
            ))}
          </ul>
        )}
      </div>
    </Modal>
  );
}
