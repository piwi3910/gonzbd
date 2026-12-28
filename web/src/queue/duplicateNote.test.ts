import { describe, expect, it } from "vitest";
import type { JobDuplicate } from "../api/types.ts";
import { duplicateNote } from "./QueueTable.tsx";

const dup = (reason: JobDuplicate["reason"]): JobDuplicate => ({
  reason,
  action: "pause",
  backup: false,
  original_id: "orig",
  original_name: "Some.Release",
});

// GONZBD-284: a held duplicate says how it was recognised in the words of its kind.
describe("duplicateNote", () => {
  it("names the kind of the match", () => {
    expect(duplicateNote(dup("hash")).title).toBe(
      "same NZB; paused until you decide",
    );
    expect(duplicateNote(dup("info_hash")).title).toBe(
      "same torrent; paused until you decide",
    );
    expect(duplicateNote(dup("url")).title).toBe(
      "same address; paused until you decide",
    );
    expect(duplicateNote(dup("name")).title).toBe(
      "same name and size; paused until you decide",
    );
  });
});
