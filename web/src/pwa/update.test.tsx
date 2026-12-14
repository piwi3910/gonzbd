import { act, render, screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";
import { useUpdateToast } from "./UpdateToast.tsx";
import {
  applyUpdate,
  resetUpdateState,
  waitingWorker,
  watchForUpdate,
} from "./update.ts";

/** A worker that reports state changes the way a browser does. */
class FakeWorker extends EventTarget {
  state = "installing";
  postMessage = vi.fn();
  setState(s: string) {
    this.state = s;
    this.dispatchEvent(new Event("statechange"));
  }
}

class FakeRegistration extends EventTarget {
  installing: FakeWorker | null = null;
  waiting: FakeWorker | null = null;
}

class FakeContainer extends EventTarget {
  controller: object | null = {};
}

function Host() {
  return <>{useUpdateToast()}</>;
}

describe("service worker update flow", () => {
  let container: FakeContainer;
  beforeEach(() => {
    container = new FakeContainer();
    Object.defineProperty(window.navigator, "serviceWorker", {
      value: container,
      configurable: true,
    });
    resetUpdateState();
  });
  afterEach(() => {
    Reflect.deleteProperty(window.navigator, "serviceWorker");
    resetUpdateState();
  });

  const asReg = (r: FakeRegistration) =>
    r as unknown as ServiceWorkerRegistration;

  it("offers a reload when a new release installs while the app is running, and reloads once it takes over", async () => {
    const reg = new FakeRegistration();
    watchForUpdate(asReg(reg));
    render(<Host />);
    expect(screen.queryByText("Update available")).toBeNull();

    // A new release starts installing and finishes: it waits.
    const w = new FakeWorker();
    reg.installing = w;
    act(() => {
      reg.dispatchEvent(new Event("updatefound"));
      w.setState("installed");
    });
    expect(await screen.findByText("Update available")).toBeTruthy();
    expect(waitingWorker()).toBe(w);
    // Nothing swaps under the open page until the user asks.
    expect(w.postMessage).not.toHaveBeenCalled();

    const reload = vi.fn();
    // The toast's button calls applyUpdate with the default reload; spy on the
    // controllerchange it waits for instead of reloading jsdom.
    const original = window.location;
    Object.defineProperty(window, "location", {
      configurable: true,
      value: { ...original, reload },
    });
    try {
      await userEvent.click(screen.getByRole("button", { name: "Reload" }));
      expect(w.postMessage).toHaveBeenCalledWith({ type: "SKIP_WAITING" });
      expect(reload).not.toHaveBeenCalled(); // not before the new worker controls
      container.dispatchEvent(new Event("controllerchange"));
      expect(reload).toHaveBeenCalledTimes(1);
    } finally {
      Object.defineProperty(window, "location", {
        configurable: true,
        value: original,
      });
    }
  });

  it("does not offer a reload for the first install, which has no controller to replace", () => {
    container.controller = null;
    const reg = new FakeRegistration();
    watchForUpdate(asReg(reg));
    const w = new FakeWorker();
    reg.installing = w;
    reg.dispatchEvent(new Event("updatefound"));
    w.setState("installed");
    expect(waitingWorker()).toBeNull();
  });

  it("offers the reload for a worker that was already waiting when the page opened", () => {
    const reg = new FakeRegistration();
    reg.waiting = new FakeWorker();
    watchForUpdate(asReg(reg));
    expect(waitingWorker()).toBe(reg.waiting);
  });

  it("applyUpdate does nothing when no release is waiting", () => {
    const reload = vi.fn();
    expect(applyUpdate(reload)).toBe(false);
    expect(reload).not.toHaveBeenCalled();
  });

  it("applyUpdate reloads once, however many times the controller changes", () => {
    const reg = new FakeRegistration();
    reg.waiting = new FakeWorker();
    watchForUpdate(asReg(reg));
    const reload = vi.fn();
    expect(applyUpdate(reload)).toBe(true);
    container.dispatchEvent(new Event("controllerchange"));
    container.dispatchEvent(new Event("controllerchange"));
    expect(reload).toHaveBeenCalledTimes(1);
  });
});
