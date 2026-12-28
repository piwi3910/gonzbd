import { cleanup, render, screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { afterEach, describe, expect, it, vi } from "vitest";
import {
  DiskFull,
  EmptyQueue,
  ErrorAlert,
  LoadingBlock,
  NoServers,
  OfflineBanner,
  ToastList,
} from "./States.tsx";
import { StatesPage } from "./StatesPage.tsx";

afterEach(cleanup);

// The wording and structure are those of States.dc.html.
describe("states", () => {
  it("empty queue offers Add download", async () => {
    const onAdd = vi.fn();
    const { container } = render(<EmptyQueue onAdd={onAdd} />);
    expect(
      screen.getByRole("heading", { name: "Nothing in the queue" }),
    ).toBeTruthy();
    expect(container.querySelector(".az-empty i.icon-inbox")).toBeTruthy();
    expect(
      screen.getByText(
        /Drop NZB, torrent or Metalink files here, paste a link with/,
      ),
    ).toBeTruthy();
    await userEvent.click(screen.getByRole("button", { name: "Add download" }));
    expect(onAdd).toHaveBeenCalledOnce();
  });

  it("no protocol set up offers to set one up", async () => {
    const onAdd = vi.fn();
    render(<NoServers onAdd={onAdd} />);
    expect(
      screen.getByRole("heading", { name: "Set up a protocol to start" }),
    ).toBeTruthy();
    await userEvent.click(
      screen.getByRole("button", { name: "Set up a protocol" }),
    );
    expect(onAdd).toHaveBeenCalledOnce();
  });

  // The offline banner is a warning, says how long, and retries on demand.
  it("offline banner says how long updates have been missing and retries", async () => {
    const onRetry = vi.fn();
    const { container } = render(
      <OfflineBanner seconds={12} onRetry={onRetry} />,
    );
    expect(container.querySelector(".az-alert--warn i.icon-wifi")).toBeTruthy();
    expect(screen.getByText("Reconnecting to Gonzo…")).toBeTruthy();
    expect(screen.getByText(/Live updates stopped 12 s ago/)).toBeTruthy();
    await userEvent.click(screen.getByRole("button", { name: "Retry now" }));
    expect(onRetry).toHaveBeenCalledOnce();
  });

  // Disk full is an alert (role=alert), says nothing was deleted, and the meter turns red at 92%.
  it("disk full is an alert with the volume meter and the actions", async () => {
    const onResume = vi.fn();
    const { container } = render(
      <DiskFull
        path="/downloads/incomplete"
        usedPercent={92}
        usedLabel="472 / 512 GB"
        detail="40 GB free. Nothing was deleted."
        onResume={onResume}
        onPausePostProcessing={() => undefined}
        onChangeThreshold={() => undefined}
      />,
    );
    const alert = screen.getByRole("alert");
    expect(alert.textContent).toContain(
      "Downloads paused: /downloads/incomplete is 92% full",
    );
    expect(alert.textContent).toContain("Nothing was deleted.");
    const meter = screen.getByRole("meter", { name: "/downloads/incomplete" });
    expect(meter.getAttribute("aria-valuenow")).toBe("92");
    expect(
      (container.querySelector(".az-meter__bar") as HTMLElement).style
        .background,
    ).toContain("--az-bad");
    expect(
      screen.getByRole("button", { name: "Pause post-processing" }),
    ).toBeTruthy();
    expect(
      screen.getByRole("button", { name: "Change threshold" }),
    ).toBeTruthy();
    await userEvent.click(
      screen.getByRole("button", { name: "Resume anyway" }),
    );
    expect(onResume).toHaveBeenCalledOnce();
  });

  it("loading shows skeleton cards, lines and a spinner with its label", () => {
    const { container } = render(<LoadingBlock label="Loading queue…" />);
    expect(container.querySelectorAll(".az-card")).toHaveLength(3);
    expect(container.querySelectorAll(".az-skel-lines")).toHaveLength(4);
    expect(container.querySelector("[aria-busy='true']")).toBeTruthy();
    expect(screen.getByRole("status", { name: "Loading queue…" })).toBeTruthy();
  });

  it("an error alert carries the reason and an action", () => {
    render(
      <ErrorAlert
        title="Couldn't save the server"
        action={<button>Details</button>}
      >
        481 authentication rejected
      </ErrorAlert>,
    );
    expect(screen.getByRole("alert").textContent).toContain(
      "Couldn't save the server",
    );
    expect(screen.getByRole("button", { name: "Details" })).toBeTruthy();
  });

  it("toasts render in flow with tone, body and action, and dismiss", async () => {
    const onClose = vi.fn();
    render(
      <ToastList
        onClose={onClose}
        toasts={[
          { id: "1", tone: "good", title: "Added 2 NZBs", body: "queued" },
          { id: "2", tone: "bad", title: "Elephants.Dream failed" },
        ]}
      />,
    );
    expect(screen.getByText("Added 2 NZBs")).toBeTruthy();
    expect(screen.getByRole("alert").textContent).toContain(
      "Elephants.Dream failed",
    );
    await userEvent.click(
      screen.getAllByRole("button", { name: "Dismiss" })[1]!,
    );
    expect(onClose).toHaveBeenCalledWith("2");
  });

  // The reference page assembles every state, as the artboard does.
  it("the reference page shows every state section", () => {
    render(<StatesPage />);
    for (const t of [
      "Empty queue",
      "No servers yet",
      "Live updates lost",
      "Intake paused",
      "Loading",
      "Server error",
      "Toasts",
    ]) {
      expect(screen.getAllByText(new RegExp(t, "i")).length).toBeGreaterThan(0);
    }
    expect(screen.getByText("Clean 18 GB of orphans")).toBeTruthy();
  });
});
