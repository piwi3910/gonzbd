// Web Push in the browser (GONZBD-139): the service worker, the subscription
// of this device and the id the server gives it.
import { api } from "../api/client.ts";
import { t } from "../i18n/index.ts";
import { keepPushLabels } from "../pwa/pushLabels.ts";
import { deviceName, type PushDevice } from "./webhooks.ts";

/** Why push cannot work here, or "" when it can. */
export function pushUnsupported(): string {
  if (typeof window === "undefined") return t("settings.push.needsBrowser");
  if (!window.isSecureContext) return t("settings.push.needsHttps");
  if (
    !("serviceWorker" in navigator) ||
    !("PushManager" in window) ||
    !("Notification" in window)
  )
    return t("settings.push.unsupported");
  return "";
}

/** Registers the service worker served at the app root; its scope is the app. */
export function registerWorker(): Promise<ServiceWorkerRegistration> {
  return navigator.serviceWorker.register(new URL("sw.js", document.baseURI));
}

/** The id the server gives a subscription: 16 hex characters of SHA-256(endpoint). */
export async function subscriptionId(endpoint: string): Promise<string> {
  const d = await crypto.subtle.digest(
    "SHA-256",
    new TextEncoder().encode(endpoint),
  );
  return [...new Uint8Array(d).slice(0, 8)]
    .map((b) => b.toString(16).padStart(2, "0"))
    .join("");
}

function keyBytes(b64url: string): Uint8Array<ArrayBuffer> {
  const pad = "=".repeat((4 - (b64url.length % 4)) % 4);
  const raw = atob((b64url + pad).replace(/-/g, "+").replace(/_/g, "/"));
  const out = new Uint8Array(new ArrayBuffer(raw.length));
  for (let i = 0; i < raw.length; i++) out[i] = raw.charCodeAt(i);
  return out;
}

/** The subscription of this browser, if there is one. */
export async function currentSubscription(): Promise<PushSubscription | null> {
  if (pushUnsupported()) return null;
  const reg = await navigator.serviceWorker.getRegistration();
  return (await reg?.pushManager.getSubscription()) ?? null;
}

/**
 * Asks for permission, subscribes this browser and tells the server.
 * Throws an Error with a message fit to show.
 */
export async function enableOnThisDevice(): Promise<PushDevice> {
  const why = pushUnsupported();
  if (why) throw new Error(why);
  const perm = await Notification.requestPermission();
  if (perm !== "granted") throw new Error(t("settings.push.blocked"));
  const reg = await registerWorker();
  await navigator.serviceWorker.ready;
  keepPushLabels();
  const { public_key } = await api<{ public_key: string }>(
    "/api/v1/push/vapid-key",
  );
  const sub =
    (await reg.pushManager.getSubscription()) ??
    (await reg.pushManager.subscribe({
      userVisibleOnly: true,
      applicationServerKey: keyBytes(public_key),
    }));
  const json = sub.toJSON();
  return api<PushDevice>("/api/v1/push/subscriptions", {
    method: "POST",
    body: {
      endpoint: json.endpoint,
      keys: { p256dh: json.keys?.p256dh, auth: json.keys?.auth },
      device: deviceName(),
    },
  });
}

/** Removes this browser's subscription from the browser and the server. */
export async function disableOnThisDevice(): Promise<void> {
  const sub = await currentSubscription();
  if (!sub) return;
  const id = await subscriptionId(sub.endpoint);
  await api(`/api/v1/push/subscriptions/${id}`, { method: "DELETE" }).catch(
    () => undefined,
  );
  await sub.unsubscribe();
}
