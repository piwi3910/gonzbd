import { useState } from "react";
import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";
import { cleanup, render, screen, waitFor } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { setCsrfToken } from "../api/client.ts";
import { mockApi } from "../test/helpers.ts";
import { PathInput } from "./PathInput.tsx";

beforeEach(() => setCsrfToken("tok"));
afterEach(() => {
  cleanup();
  vi.unstubAllGlobals();
});

const roots = [
  { label: "Complete", path: "/data/complete" },
  { label: "Root", path: "/" },
];
const dir = (name: string, extra = {}) => ({
  name,
  readable: true,
  writable: true,
  ...extra,
});
const tree: Record<string, string[]> = {
  "/": ["data"],
  "/data": ["complete", "media"],
  "/data/complete": ["tv", "movies"],
  "/data/complete/tv": [],
  "/data/complete/movies": [],
};
const listing = (path: string, fallback = false) => ({
  path,
  parent: path === "/" ? "" : path.slice(0, path.lastIndexOf("/")) || "/",
  fallback,
  dirs: (tree[path] ?? []).map((n) => dir(n)),
  truncated: false,
  writable: true,
  free_bytes: 2 * 1024 ** 4,
  roots,
});

function setup(initial = "", base?: string) {
  const api = mockApi({
    "GET /api/v1/fs/dirs": ({ url }: { url: URL }) => {
      const p = url.searchParams.get("path") ?? "";
      return p in tree ? listing(p) : listing("/data/complete", p !== "");
    },
    "POST /api/v1/fs/dirs": ({ init }: { init?: RequestInit }) => {
      const b = JSON.parse(String(init?.body)) as {
        path: string;
        name: string;
      };
      tree[`${b.path}/${b.name}`] = [];
      return new Response(JSON.stringify({ path: `${b.path}/${b.name}` }), {
        status: 201,
      });
    },
  });
  vi.stubGlobal("fetch", api.fetch);
  const typed = vi.fn();
  function Field() {
    const [v, setV] = useState(initial);
    return (
      <PathInput
        label="Output folder"
        base={base}
        value={v}
        onChange={(e) => {
          typed(e.target.value);
          setV(e.target.value);
        }}
      />
    );
  }
  render(<Field />);
  return { api, typed };
}

describe("PathInput", () => {
  it("drills into a folder and fills the field with the selected one, through onChange", async () => {
    const user = userEvent.setup();
    const { api, typed } = setup("/data");
    await user.click(
      screen.getByRole("button", { name: "Browse folders for Output folder" }),
    );
    const dlg = await screen.findByRole("dialog", { name: "Choose a folder" });
    // It starts at the field's value and lists folders only.
    await screen.findByRole("button", { name: /complete/ });
    expect(api.calls.at(-1)!.search).toBe("?path=%2Fdata");
    expect(screen.queryByText("secret.nzb")).toBeNull();

    await user.click(screen.getByRole("button", { name: /complete/ }));
    await screen.findByRole("button", { name: /tv/ });
    await user.click(screen.getByRole("button", { name: /tv/ }));
    await waitFor(() =>
      expect(
        screen.getByRole("navigation", { name: "Folder path" }),
      ).toBeTruthy(),
    );
    await user.click(
      screen.getByRole("button", { name: "Select this folder" }),
    );

    expect(typed).toHaveBeenLastCalledWith("/data/complete/tv");
    expect(
      (screen.getByLabelText("Output folder") as HTMLInputElement).value,
    ).toBe("/data/complete/tv");
    expect(screen.queryByRole("dialog")).toBeNull();
    expect(dlg.isConnected).toBe(false);
  });

  it("goes up and jumps by breadcrumb", async () => {
    const user = userEvent.setup();
    setup("/data/complete/tv");
    await user.click(
      screen.getByRole("button", { name: "Browse folders for Output folder" }),
    );
    await screen.findByRole("dialog");
    await waitFor(() =>
      expect(screen.getByRole("button", { name: "tv" })).toBeTruthy(),
    );
    await user.click(screen.getByRole("button", { name: "Up" }));
    await screen.findByRole("button", { name: /movies/ });
    await user.click(screen.getByRole("button", { name: "data" }));
    await screen.findByRole("button", { name: /media/ });
  });

  it("enters a path relative to the base when the folder is inside it", async () => {
    const user = userEvent.setup();
    const { typed } = setup("", "/data/complete");
    await user.click(
      screen.getByRole("button", { name: "Browse folders for Output folder" }),
    );
    await screen.findByRole("button", { name: /movies/ });
    await user.click(screen.getByRole("button", { name: /movies/ }));
    await user.click(
      screen.getByRole("button", { name: "Select this folder" }),
    );
    expect(typed).toHaveBeenLastCalledWith("movies");
  });

  it("creates a folder and opens it", async () => {
    const user = userEvent.setup();
    const { api } = setup("/data/complete");
    await user.click(
      screen.getByRole("button", { name: "Browse folders for Output folder" }),
    );
    await screen.findByRole("button", { name: /tv/ });
    await user.click(screen.getByRole("button", { name: "New folder" }));
    await user.type(screen.getByLabelText("New folder name"), "docs");
    await user.click(screen.getByRole("button", { name: "Create" }));
    await waitFor(() =>
      expect(
        api.calls.some(
          (c) => c.method === "POST" && c.path === "/api/v1/fs/dirs",
        ),
      ).toBe(true),
    );
    await waitFor(() =>
      expect(api.calls.at(-1)!.search).toBe("?path=%2Fdata%2Fcomplete%2Fdocs"),
    );
  });

  it("closes on Escape without touching the field", async () => {
    const user = userEvent.setup();
    const { typed } = setup("/data");
    await user.click(
      screen.getByRole("button", { name: "Browse folders for Output folder" }),
    );
    await screen.findByRole("dialog");
    await user.keyboard("{Escape}");
    expect(screen.queryByRole("dialog")).toBeNull();
    expect(typed).not.toHaveBeenCalled();
  });
});
