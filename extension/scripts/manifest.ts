// The manifest, one source for both browsers. The differences are the ones
// Manifest V3 still has between them:
//
//   - background: Chrome and Edge run a service worker ("service_worker");
//     Firefox does not support that key and runs an event page ("scripts").
//   - Firefox needs browser_specific_settings.gecko (the add-on id, the first
//     version that knows data_collection_permissions); Chrome rejects the key
//     with a warning, so it is left out there.

export type Target = "chrome" | "firefox";

export interface ManifestOptions {
  version: string;
  /** The end-to-end build also holds the test server's origin, so the test needs no permission prompt. */
  e2e?: boolean;
}

export const GECKO_ID = "gonzbd-extension@piwi3910.github.io";

/**
 * manifestVersion turns a release tag (v0.10.0, v1.2.3-rc1) into what stores
 * accept: up to four dot-separated integers. A suffix is kept as version_name
 * on Chrome.
 */
export function manifestVersion(tag: string): {
  version: string;
  name: string;
} {
  const name = tag.replace(/^v/, "");
  const m = /^(\d+)\.(\d+)\.(\d+)/.exec(name);
  if (!m) throw new Error(`not a version: ${tag}`);
  return { version: `${m[1]}.${m[2]}.${m[3]}`, name };
}

export function buildManifest(
  target: Target,
  opts: ManifestOptions,
): Record<string, unknown> {
  const { version, name } = manifestVersion(opts.version);
  const m: Record<string, unknown> = {
    manifest_version: 3,
    name: "__MSG_extName__",
    description: "__MSG_extDescription__",
    version,
    default_locale: "en",
    icons: {
      "16": "icons/icon-16.png",
      "32": "icons/icon-32.png",
      "48": "icons/icon-48.png",
      "128": "icons/icon-128.png",
    },
    // Granted at install: nothing that reads a page or reaches a server.
    permissions: ["contextMenus", "storage", "notifications"],
    // Asked for at run time, when the user switches the feature on.
    optional_permissions: ["downloads", "scripting"],
    // The patterns a request may name; none is granted at install. The address
    // of gonzbd is requested alone, as https://host:port/*.
    optional_host_permissions: ["http://*/*", "https://*/*"],
    options_ui: { page: "options.html", open_in_tab: true },
  };
  if (opts.e2e) m.host_permissions = ["http://127.0.0.1/*"];
  if (target === "chrome") {
    m.minimum_chrome_version = "120";
    m.background = { service_worker: "background.js" };
    if (name !== version) m.version_name = name;
  } else {
    m.background = { scripts: ["background.js"] };
    m.browser_specific_settings = {
      gecko: {
        id: GECKO_ID,
        strict_min_version: "142.0",
        // Nothing goes to the developer or a third party: links and the key go to
        // the user's own gonzbd.
        data_collection_permissions: { required: ["none"] },
      },
    };
  }
  return m;
}
