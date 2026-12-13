import { afterEach, describe, expect, it, vi } from "vitest";
import { act, cleanup, renderHook, waitFor } from "@testing-library/react";
import { mockApi } from "../test/helpers.ts";
import { useLoad } from "./hooks.ts";

afterEach(() => {
  cleanup();
  vi.unstubAllGlobals();
});

describe("useLoad", () => {
  // A form seeded from data in an effect loses the user's typing when a
  // reconnect refetches identical data as a new object; this catches that.
  it("keeps the same object when a reload returns the same data", async () => {
    let n = 0;
    const api = mockApi({
      "GET /api/v1/thing": () => {
        n++;
        return { name: "same" };
      },
    });
    vi.stubGlobal("fetch", api.fetch);
    const { result } = renderHook(() =>
      useLoad<{ name: string }>("/api/v1/thing"),
    );
    await waitFor(() => expect(result.current.data).not.toBeNull());
    const first = result.current.data;
    act(() => result.current.reload());
    await waitFor(() => expect(n).toBe(2));
    await waitFor(() => expect(result.current.loading).toBe(false));
    expect(result.current.data).toBe(first);
  });

  it("replaces the object when a reload returns different data", async () => {
    let name = "before";
    const api = mockApi({ "GET /api/v1/thing": () => ({ name }) });
    vi.stubGlobal("fetch", api.fetch);
    const { result } = renderHook(() =>
      useLoad<{ name: string }>("/api/v1/thing"),
    );
    await waitFor(() => expect(result.current.data?.name).toBe("before"));
    name = "after";
    act(() => result.current.reload());
    await waitFor(() => expect(result.current.data?.name).toBe("after"));
  });
});
