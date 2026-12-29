import { describe, expect, it } from "vitest";
import { importMessageText } from "./importMessage.ts";

describe("importMessageText", () => {
  it("words a code with the server's parameters, joining a list", () => {
    expect(
      importMessageText({
        code: "import.server_differs",
        params: { existing: "Main", fields: ["tls", "max_conns"] },
      }),
    ).toBe(
      "A server Main with this address and user differs in tls, max_conns; importing replaces those settings.",
    );
  });

  it("shows the code of one it does not know, never nothing", () => {
    expect(importMessageText({ code: "import.from_the_future" })).toBe(
      "import.from_the_future",
    );
  });
});
