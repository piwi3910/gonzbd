import { describe, expect, it } from "vitest";
import { routeRows } from "./sourceText.ts";

// GONZBD-293: the route a torrent took and why, as text in the job's details and the history.
describe("routeRows", () => {
  it("says nothing for a job that went through no route decision", () => {
    // Fails if a job without a route shows rows.
    expect(routeRows(undefined)).toEqual([]);
  });

  it("names the service for the debrid route and the client for the BitTorrent route, with the reason", () => {
    // Fails if the route or the reason is missing, or the service is not named.
    expect(
      routeRows({
        route: "debrid",
        cache: "cached",
        reason_code: "cached",
        service: "TorBox",
      }),
    ).toEqual([
      { label: "Route", value: "Sent to TorBox" },
      { label: "Why", value: "Cached at TorBox" },
    ]);
    expect(
      routeRows({
        route: "torrent",
        cache: "not_cached",
        reason_code: "not_cached",
        service: "Premiumize",
      }),
    ).toEqual([
      { label: "Route", value: "BitTorrent client" },
      { label: "Why", value: "Not cached at Premiumize" },
    ]);
  });

  it("falls back to the server's English for a reason this build does not know", () => {
    // Fails if an unknown reason code shows a missing-key text.
    const rows = routeRows({
      route: "debrid",
      reason_code: "future" as never,
      reason: "something new",
      service: "TorBox",
    });
    expect(rows[1]?.value).toBe("something new");
  });
});
