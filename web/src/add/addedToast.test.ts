import { describe, expect, it } from "vitest";
import { addedToast } from "./addedToast";

describe("addedToast", () => {
  it("says how many were added", () => {
    expect(addedToast(1, false)).toBe("Added 1 download to the queue.");
    expect(addedToast(3, true)).toBe("Added 3 downloads to the queue, paused.");
  });
  it("adds how many NZBs of archives were refused as duplicates", () => {
    expect(addedToast(2, false, 1)).toBe(
      "Added 2 downloads to the queue; 1 NZB inside archives refused as a duplicate.",
    );
    expect(addedToast(2, true, 3)).toBe(
      "Added 2 downloads to the queue, paused; 3 NZBs inside archives refused as duplicates.",
    );
  });
});
