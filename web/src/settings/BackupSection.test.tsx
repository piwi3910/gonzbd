import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";
import { cleanup, render, screen, waitFor } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { setCsrfToken } from "../api/client.ts";
import { BackupSection } from "./BackupSection.tsx";

beforeEach(() => setCsrfToken("tok"));
afterEach(() => {
  cleanup();
  vi.unstubAllGlobals();
  vi.restoreAllMocks();
});

describe("Backup section", () => {
  // A backup is a POST (it makes a consistent copy) whose body is saved as a file under the server's name.
  it("POSTs /backup and saves the answer as a file", async () => {
    const fetchMock = vi.fn(
      async () =>
        new Response("archive-bytes", {
          status: 200,
          headers: {
            "Content-Disposition":
              'attachment; filename="gonzbd-2026-07-01.tar"',
          },
        }),
    );
    vi.stubGlobal("fetch", fetchMock);
    const create = vi.fn(() => "blob:fake");
    Object.assign(URL, { createObjectURL: create, revokeObjectURL: vi.fn() });
    const clicked: string[] = [];
    vi.spyOn(HTMLAnchorElement.prototype, "click").mockImplementation(function (
      this: HTMLAnchorElement,
    ) {
      clicked.push(this.download);
    });
    render(<BackupSection />);
    await userEvent.click(
      screen.getByRole("button", { name: "Download backup" }),
    );
    expect(
      await screen.findByText("Backup downloaded as gonzbd-2026-07-01.tar."),
    ).toBeTruthy();
    const [url, init] = fetchMock.mock.calls[0] as unknown as [
      string,
      RequestInit,
    ];
    expect(url).toContain("/api/v1/backup");
    expect(init.method).toBe("POST");
    expect((init.headers as Record<string, string>)["X-CSRF-Token"]).toBe(
      "tok",
    );
    expect(clicked).toEqual(["gonzbd-2026-07-01.tar"]);
  });

  // Until the endpoint exists the button must explain, not break.
  it("tolerates a server without backups", async () => {
    vi.stubGlobal(
      "fetch",
      vi.fn(
        async () =>
          new Response(JSON.stringify({ error: "not found" }), { status: 404 }),
      ),
    );
    render(<BackupSection />);
    await userEvent.click(
      screen.getByRole("button", { name: "Download backup" }),
    );
    await waitFor(() =>
      expect(
        screen.getByText("Backups are not available on this server yet."),
      ).toBeTruthy(),
    );
  });

  // A real failure keeps the server's wording so the user knows why.
  it("shows the server's reason when the backup fails", async () => {
    vi.stubGlobal(
      "fetch",
      vi.fn(
        async () =>
          new Response(
            JSON.stringify({ error: "backup failed", detail: "disk full" }),
            { status: 500 },
          ),
      ),
    );
    render(<BackupSection />);
    await userEvent.click(
      screen.getByRole("button", { name: "Download backup" }),
    );
    expect(
      await screen.findByText("The backup failed: backup failed: disk full"),
    ).toBeTruthy();
  });
});
