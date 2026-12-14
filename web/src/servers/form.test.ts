import { describe, expect, it } from "vitest";
import type { ServerEntry } from "../api/types.ts";
import {
  emptyValues,
  MASK,
  NEW_ACCOUNT,
  nextPasswordInput,
  splitBytes,
  toBytes,
  toRequest,
  validate,
  valuesFrom,
  type FormValues,
} from "./form.ts";

const stored: ServerEntry = {
  id: "s1",
  name: "Main",
  host: "news.example.com",
  port: 563,
  tls: true,
  username: "me",
  password: MASK,
  max_conns: 20,
  pipeline_depth: 2,
  priority: 0,
  role: "primary",
  enabled: true,
  retention_days: 3000,
  skip_past_retention: true,
  account: "",
  account_max_conns: 0,
  quota_bytes: 0,
  quota_period: "none",
  quota_reset_day: 0,
};

const ok = (over: Partial<FormValues> = {}): FormValues => ({
  ...emptyValues,
  host: "news.example.com",
  ...over,
});

describe("validate", () => {
  // Each rule mirrors Server.normalize in internal/servers/model.go; dropping one lets a 400 through.
  it.each([
    [{ host: "  " }, "host"],
    [{ port: "0" }, "port"],
    [{ port: "70000" }, "port"],
    [{ port: "abc" }, "port"],
    [{ maxConns: "0" }, "max_conns"],
    [{ pipelineDepth: "-1" }, "pipeline_depth"],
    [{ retentionDays: "-5" }, "retention_days"],
    [
      { accountId: NEW_ACCOUNT, newAccountName: " ", newAccountMax: "4" },
      "account_name",
    ],
    [
      { accountId: NEW_ACCOUNT, newAccountName: "acme", newAccountMax: "0" },
      "account_max",
    ],
    [{ costAmount: "-1" }, "cost"],
    [{ costAmount: "5", costCurrency: "dollars" }, "cost"],
    [{ quotaPeriod: "none", quotaAmount: "5" }, "quota_period"],
    [{ quotaPeriod: "daily", quotaAmount: "-1" }, "quota_bytes"],
    [{ quotaPeriod: "weekly", quotaResetDay: "7" }, "quota_reset_day"],
    [{ quotaPeriod: "monthly", quotaResetDay: "0" }, "quota_reset_day"],
    [{ quotaPeriod: "monthly", quotaResetDay: "29" }, "quota_reset_day"],
  ] as [Partial<FormValues>, string][])("rejects %j on %s", (over, field) => {
    expect(validate(ok(over))[field]).toBeTruthy();
  });

  // Rejecting values the server accepts (blank name, blank pipeline depth) would block valid saves.
  it("accepts a minimal and a full valid form", () => {
    expect(validate(ok())).toEqual({});
    expect(validate(ok({ pipelineDepth: "" }))).toEqual({});
    expect(
      validate(
        ok({
          accountId: NEW_ACCOUNT,
          newAccountName: "acme",
          newAccountMax: "30",
          quotaPeriod: "monthly",
          quotaAmount: "500",
          quotaResetDay: "28",
          costAmount: "9.5",
        }),
      ),
    ).toEqual({});
    expect(
      validate(
        ok({ quotaPeriod: "weekly", quotaResetDay: "0", quotaAmount: "1" }),
      ),
    ).toEqual({});
    expect(validate(ok({ quotaPeriod: "block", quotaAmount: "500" }))).toEqual(
      {},
    );
  });
});

describe("skip past retention", () => {
  // The option must survive the round trip, or editing a server would silently switch it off.
  it("is read from the server and sent back, and is off when the server says nothing", () => {
    expect(valuesFrom(stored).skipPastRetention).toBe(true);
    expect(toRequest(valuesFrom(stored)).skip_past_retention).toBe(true);
    const { skip_past_retention: _, ...older } = stored;
    expect(valuesFrom(older).skipPastRetention).toBe(false);
    expect(toRequest(valuesFrom(older)).skip_past_retention).toBe(false);
  });
});

describe("when it is unreachable and the provider group", () => {
  // Required, optional and the group must survive the round trip, or editing a server would silently drop them.
  it("round-trips the required and optional flags and the group", () => {
    const req = valuesFrom({ ...stored, required: true, provider_group: "P1" });
    expect(req.whenDown).toBe("required");
    expect(req.providerGroup).toBe("P1");
    expect(toRequest(req)).toMatchObject({
      required: true,
      optional: false,
      provider_group: "P1",
    });
    const opt = valuesFrom({ ...stored, optional: true });
    expect(toRequest(opt)).toMatchObject({ required: false, optional: true });
    expect(toRequest(valuesFrom(stored))).toMatchObject({
      required: false,
      optional: false,
      provider_group: "",
    });
  });

  // The server refuses a group name over 64 characters; the form says so first.
  it("rejects a group name over 64 characters", () => {
    expect(validate(ok({ providerGroup: "x".repeat(65) }))).toHaveProperty(
      "provider_group",
    );
    expect(validate(ok({ providerGroup: "x".repeat(64) }))).toEqual({});
  });
});

describe("password semantics", () => {
  // Sending the mask or the old value would overwrite the stored password with garbage.
  it("an untouched stored password is sent as an empty string", () => {
    const v = valuesFrom(stored);
    expect(v.password).toBe(MASK);
    expect(toRequest(v).password).toBe("");
  });

  // Typing must replace the mask, not append to it.
  it("typing replaces the mask and is then sent", () => {
    let v = valuesFrom(stored);
    v = { ...v, ...nextPasswordInput(v, MASK + "n") };
    expect(v).toMatchObject({ password: "n", passwordTouched: true });
    v = { ...v, ...nextPasswordInput(v, "new-secret") };
    expect(toRequest(v).password).toBe("new-secret");
  });

  // A select-all and type (no mask left in the value) must also count as replacing.
  it("select-all typing counts as a replacement", () => {
    const v = valuesFrom(stored);
    expect(nextPasswordInput(v, "abc")).toEqual({
      password: "abc",
      passwordTouched: true,
    });
  });

  // Backspacing into the mask must clear it rather than leave a few asterisks as a real password.
  it("deleting part of the mask clears the field", () => {
    const v = valuesFrom(stored);
    expect(nextPasswordInput(v, MASK.slice(0, -1))).toEqual({
      password: "",
      passwordTouched: true,
    });
    expect(
      toRequest({ ...v, ...nextPasswordInput(v, MASK.slice(0, -1)) }).password,
    ).toBe("");
  });

  // A new server has no stored password, so typed text is plain.
  it("a new server sends what was typed", () => {
    const v = { ...emptyValues, ...nextPasswordInput(emptyValues, "pw") };
    expect(toRequest(v).password).toBe("pw");
  });
});

describe("quota units", () => {
  // Picking a lossy unit on edit would silently change the stored quota on save.
  it("round-trips exact byte counts through the unit helper", () => {
    for (const b of [
      0,
      1,
      1024 ** 2,
      5 * 1024 ** 3,
      2 * 1024 ** 4,
      1536 * 1024 ** 2,
      1000,
    ]) {
      const { amount, unit } = splitBytes(b);
      expect(toBytes(amount, unit)).toBe(b);
    }
    expect(splitBytes(5 * 1024 ** 3)).toEqual({ amount: "5", unit: "GiB" });
  });

  // The request must carry bytes and a zero reset day unless the period uses one.
  it("builds the request body with bytes and the reset day only when used", () => {
    const body = toRequest(
      ok({
        quotaPeriod: "daily",
        quotaAmount: "2",
        quotaUnit: "GiB",
        quotaResetDay: "9",
      }),
    );
    expect(body).toMatchObject({
      quota_bytes: 2 * 1024 ** 3,
      quota_period: "daily",
      quota_reset_day: 0,
    });
    expect(
      toRequest(ok({ quotaPeriod: "none", quotaAmount: "2" })).quota_bytes,
    ).toBe(0);
  });
});

describe("account and cost", () => {
  // The request names the account by id: sending the legacy name would create a second account.
  it("sends the chosen account id and leaves the legacy fields empty", () => {
    const body = toRequest(ok({ accountId: "a1" }));
    expect(body).toMatchObject({
      account_id: "a1",
      account: "",
      account_max_conns: 0,
    });
    expect(toRequest(ok({ accountId: NEW_ACCOUNT })).account_id).toBe("");
  });

  // A cost round-trips and an empty amount clears it, because PUT replaces the whole server.
  it("builds the cost and clears it when the amount is empty", () => {
    const body = toRequest(
      ok({ costAmount: "15.5", costCurrency: "usd", costPer: "block" }),
    );
    expect(body.cost).toEqual({ amount: 15.5, currency: "USD", per: "block" });
    expect(toRequest(ok()).cost).toBeNull();
    const v = valuesFrom({
      ...stored,
      cost: { amount: 9, currency: "EUR", per: "month" },
      account_id: "a2",
    });
    expect(v).toMatchObject({
      costAmount: "9",
      costCurrency: "EUR",
      costPer: "month",
      accountId: "a2",
    });
  });
});
