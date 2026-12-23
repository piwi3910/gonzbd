import { useEffect, useState } from "react";
import { api } from "../api/client.ts";
import type { SpeedLimits, SpeedTarget, Status } from "../api/types.ts";
import {
  Button,
  DropdownMenu,
  Input,
  Modal,
  type MenuItem,
} from "../ds/index.ts";
import { formatSpeed, useSpeedMode } from "../format.ts";
import { t } from "../i18n/index.ts";
import { parseLimit } from "../queue/order.ts";
import { DEFAULT_UNIT } from "../settings/units.ts";
import {
  CustomLimitDialog,
  limitLabel,
  limitMenuItems,
  type LimitUpdate,
} from "./limit.tsx";

/** The limits under the global one, in the order of the menu. */
const GROUPS: { target: SpeedTarget; name: () => string }[] = [
  { target: "usenet", name: () => t("shell.speed.usenet") },
  { target: "direct", name: () => t("shell.speed.direct") },
  { target: "torrent", name: () => t("shell.speed.torrent") },
  { target: "torrent_up", name: () => t("shell.speed.torrentUp") },
];

/** Asks for the limit of one protocol, a speed in the chosen unit; 0 removes it. */
function ProtocolLimitDialog({
  target,
  onClose,
  onSet,
}: {
  target: SpeedTarget | null;
  onClose: () => void;
  onSet: (target: SpeedTarget, bytes: number) => void;
}) {
  const [text, setText] = useState("");
  const mode = useSpeedMode();
  const unit = DEFAULT_UNIT[mode];
  const example = mode === "bits" ? "300" : "75";
  const parsed = parseLimit(text, mode);
  const valid = parsed !== null && "bytes" in parsed;
  const group = GROUPS.find((g) => g.target === target);
  const submit = () => {
    if (!target || !parsed || !("bytes" in parsed)) return;
    onSet(target, parsed.bytes);
    setText("");
    onClose();
  };
  return (
    <Modal
      open={target !== null}
      title={t("shell.speed.dialogTitle", { name: group?.name() ?? "" })}
      description={t("shell.speed.dialogDescription", { unit, example })}
      onClose={onClose}
      width={420}
      actions={
        <>
          <Button variant="secondary" size="sm" onClick={onClose}>
            {t("common.cancel")}
          </Button>
          <Button size="sm" icon="gauge" disabled={!valid} onClick={submit}>
            {t("shell.limit.set")}
          </Button>
        </>
      }
    >
      <form
        onSubmit={(e) => {
          e.preventDefault();
          submit();
        }}
      >
        <Input
          label={t("shell.limit.label")}
          placeholder={example}
          value={text}
          error={
            text === "" || valid
              ? undefined
              : t("shell.speed.invalid", { unit })
          }
          onChange={(e) => setText(e.target.value)}
        />
      </form>
    </Modal>
  );
}

/**
 * The speed menu of the header (GONZBD-251): the global limit with its presets, the limit of each
 * protocol under it, and the switch of the alternative speeds. A protocol limit or the switch goes
 * to /api/v1/settings/speed-limits; the answer is the new speed document, which replaces the one in
 * the status. An older server that sends no `speed` shows the global limit alone.
 */
export function SpeedMenu({
  status,
  setLimit,
  onStatus,
  onError,
  onDialog,
}: {
  status: Status;
  /** Sets the global limit (PUT /api/v1/status). */
  setLimit: (u: LimitUpdate) => void;
  onStatus: (s: Status) => void;
  onError: (message: string) => void;
  /** Told when one of the dialogs opens or closes, so the shell holds its keyboard shortcuts. */
  onDialog?: (open: boolean) => void;
}) {
  useSpeedMode();
  const [custom, setCustom] = useState(false);
  const [target, setTarget] = useState<SpeedTarget | null>(null);
  const speed = status.speed;
  const dialogOpen = custom || target !== null;
  useEffect(() => onDialog?.(dialogOpen), [dialogOpen, onDialog]);

  async function put(body: object) {
    try {
      const doc = await api<SpeedLimits>("/api/v1/settings/speed-limits", {
        method: "PUT",
        body,
      });
      onStatus({ ...status, speed: doc });
    } catch (e) {
      onError(e instanceof Error ? e.message : t("shell.app.limitError"));
    }
  }

  const items: MenuItem[] = limitMenuItems(status, {
    set: setLimit,
    custom: () => setCustom(true),
  });
  if (speed) {
    items.push({ divider: true }, { heading: t("shell.speed.heading") });
    for (const g of GROUPS) {
      const n = speed.effective[g.target];
      const alt = speed.alt_active && speed.alt[g.target] > 0;
      const value = n > 0 ? formatSpeed(n) : t("shell.limit.none");
      items.push({
        label: t(alt ? "shell.speed.itemAlt" : "shell.speed.item", {
          name: g.name(),
          speed: value,
        }),
        icon: alt ? "check" : "gauge",
        onSelect: () => setTarget(g.target),
      });
    }
    items.push(
      { divider: true },
      {
        label: t(speed.alt_active ? "shell.speed.altOff" : "shell.speed.altOn"),
        icon: speed.alt_active ? "check" : "gauge",
        onSelect: () => void put({ alt_active: !speed.alt_active }),
      },
    );
  }

  return (
    <>
      <DropdownMenu
        align="end"
        trigger={
          <Button
            variant="secondary"
            size="sm"
            icon="gauge"
            iconRight="chevron-down"
            aria-haspopup="menu"
            title={t("shell.app.changeLimit")}
          >
            {limitLabel(status)}
          </Button>
        }
        items={items}
      />
      <CustomLimitDialog
        open={custom}
        onClose={() => setCustom(false)}
        onSet={setLimit}
      />
      <ProtocolLimitDialog
        target={target}
        onClose={() => setTarget(null)}
        onSet={(tg, bytes) => void put({ limits: { [tg]: bytes } })}
      />
    </>
  );
}
