import { Button, IconButton, Input, RadioGroup, Switch } from "../ds/index.ts";
import { t } from "../i18n/index.ts";
import {
  MAX_ENDPOINTS,
  type EndpointValue,
  type FieldErrors,
  type FormValues,
} from "./form.ts";

interface Props {
  uid: string;
  v: FormValues;
  errors: FieldErrors;
  set: <K extends keyof FormValues>(k: K, val: FormValues[K]) => void;
  /** Replaces the form's address fields and alternatives in one step. */
  patch: (p: Partial<FormValues>) => void;
}

const blank = (): EndpointValue => ({
  id: "",
  label: "",
  host: "",
  port: "563",
  tls: true,
});

/**
 * The server's alternative addresses (GONZBD-247): the same account reached
 * another way, such as a regional front end or an alternative port. The first
 * address is the form's own host, port and TLS switch; this adds the others,
 * lets them be reordered and says how they share the connections.
 */
export function EndpointsField({ uid, v, errors, set, patch }: Props) {
  const many = v.extra.length > 0;

  function move(i: number, by: -1 | 1) {
    const j = i + by;
    if (j < 0 || j >= v.extra.length) return;
    const next = v.extra.slice();
    [next[i], next[j]] = [next[j]!, next[i]!];
    set("extra", next);
  }

  /** Swaps the alternative with the primary: it becomes the preferred address. */
  function makePrimary(i: number) {
    const x = v.extra[i]!;
    const next = v.extra.slice();
    next[i] = {
      id: v.primaryId,
      label: v.primaryLabel,
      host: v.host,
      port: v.port,
      tls: v.tls,
    };
    patch({
      primaryId: x.id,
      primaryLabel: x.label,
      host: x.host,
      port: x.port,
      tls: x.tls,
      extra: next,
    });
  }

  const update = (i: number, p: Partial<EndpointValue>) =>
    set(
      "extra",
      v.extra.map((x, k) => (k === i ? { ...x, ...p } : x)),
    );

  return (
    <div className="gz-eps" data-testid="endpoints-field">
      {many && (
        <Input
          id={`${uid}-label`}
          label={t("servers.endpoints.primaryLabel")}
          value={v.primaryLabel}
          error={errors["label"]}
          hint={t("servers.endpoints.label.hint")}
          onChange={(e) => set("primaryLabel", e.target.value)}
        />
      )}
      {v.extra.map((x, i) => {
        const at = `endpoints[${i + 1}]`;
        const n = i + 1;
        return (
          <fieldset
            key={`${i}-${x.id}`}
            className="gz-eps__row"
            aria-label={t("servers.endpoints.row", { n })}
          >
            <legend className="az-eyebrow">
              {t("servers.endpoints.row", { n })}
            </legend>
            <Input
              id={`${uid}-ep${n}-label`}
              label={t("servers.endpoints.label")}
              value={x.label}
              error={errors[`${at}.label`]}
              onChange={(e) => update(i, { label: e.target.value })}
            />
            <div className="gz-form__hostport">
              <Input
                id={`${uid}-ep${n}-host`}
                label={t("servers.serverForm.host")}
                mono
                autoComplete="off"
                value={x.host}
                error={errors[`${at}.host`]}
                onChange={(e) => update(i, { host: e.target.value })}
              />
              <Input
                id={`${uid}-ep${n}-port`}
                label={t("servers.serverForm.port")}
                mono
                inputMode="numeric"
                value={x.port}
                error={errors[`${at}.port`]}
                onChange={(e) => update(i, { port: e.target.value })}
              />
            </div>
            <Switch
              label={t("servers.serverForm.tls")}
              checked={x.tls}
              onChange={(e) => update(i, { tls: e.target.checked })}
            />
            <div className="gz-eps__actions">
              <Button
                variant="secondary"
                size="sm"
                onClick={() => makePrimary(i)}
                aria-label={t("servers.endpoints.makePrimary.aria", { n })}
              >
                {t("servers.endpoints.makePrimary")}
              </Button>
              <IconButton
                icon="arrow-up"
                label={t("servers.endpoints.moveUp", { n })}
                disabled={i === 0}
                onClick={() => move(i, -1)}
              />
              <IconButton
                icon="arrow-down"
                label={t("servers.endpoints.moveDown", { n })}
                disabled={i === v.extra.length - 1}
                onClick={() => move(i, 1)}
              />
              <IconButton
                icon="trash-2"
                label={t("servers.endpoints.remove", { n })}
                onClick={() =>
                  set(
                    "extra",
                    v.extra.filter((_, k) => k !== i),
                  )
                }
              />
            </div>
          </fieldset>
        );
      })}
      {v.extra.length + 1 < MAX_ENDPOINTS && (
        <div>
          <Button
            variant="secondary"
            size="sm"
            icon="plus"
            onClick={() => set("extra", [...v.extra, blank()])}
          >
            {t("servers.endpoints.add")}
          </Button>
          {!many && (
            <p className="gz-form__note">{t("servers.endpoints.hint")}</p>
          )}
        </div>
      )}
      {many && (
        <>
          <RadioGroup
            label={t("servers.endpoints.mode")}
            name={`${uid}-endpoint-mode`}
            value={v.endpointMode}
            options={[
              {
                value: "failover",
                label: t("servers.endpoints.mode.failover"),
                hint: t("servers.endpoints.mode.failover.hint"),
              },
              {
                value: "balance",
                label: t("servers.endpoints.mode.balance"),
                hint: t("servers.endpoints.mode.balance.hint"),
              },
            ]}
            onChange={(m) =>
              set("endpointMode", m as FormValues["endpointMode"])
            }
          />
          <Switch
            label={t("servers.endpoints.tuning")}
            hint={t("servers.endpoints.tuning.hint")}
            checked={v.endpointTuning}
            onChange={(e) => set("endpointTuning", e.target.checked)}
          />
          <Switch
            label={t("servers.endpoints.spools")}
            hint={t("servers.endpoints.spools.hint")}
            checked={v.distinctSpools}
            onChange={(e) => set("distinctSpools", e.target.checked)}
          />
          <p className="gz-form__note">{t("servers.endpoints.ceiling")}</p>
        </>
      )}
    </div>
  );
}
