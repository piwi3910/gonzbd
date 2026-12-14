// Messages of the Plugins pane, the plugin manager (GONZBD-199). Keys: settings.pluginMgr.<name>.
export const pluginManager = {
  "settings.panes.plugins": "Plugins",

  "settings.pluginMgr.what": "the plugins",
  "settings.pluginMgr.title": "Plugins",
  "settings.pluginMgr.sub":
    "Small programs that gonzbd calls at fixed points in a job's life. A plugin does nothing until you enable it, and then only what you approved.",
  "settings.pluginMgr.install": "Install plugin",
  "settings.pluginMgr.keys": "Trusted keys",
  "settings.pluginMgr.rescan": "Rescan folder",
  "settings.pluginMgr.empty":
    "No plugins yet. Install one from a file, a catalogue or the address of a remote plugin.",
  "settings.pluginMgr.col.plugin": "Plugin",
  "settings.pluginMgr.col.kind": "Kind",
  "settings.pluginMgr.col.state": "State",
  "settings.pluginMgr.col.source": "Source",
  "settings.pluginMgr.col.on": "On",
  "settings.pluginMgr.col.actions": "Actions",
  "settings.pluginMgr.details.aria": "Details of {name}",
  "settings.pluginMgr.enable.aria": "Enable {name}",
  "settings.pluginMgr.failed": "{name} could not be changed",

  "settings.pluginMgr.kind.js": "JavaScript",
  "settings.pluginMgr.kind.wasm": "WebAssembly",
  "settings.pluginMgr.kind.remote": "Remote",

  "settings.pluginMgr.state.enabled": "Running",
  "settings.pluginMgr.state.disabled": "Off",
  "settings.pluginMgr.state.unusable": "Unusable",
  "settings.pluginMgr.state.switchedOff": "Switched off",
  "settings.pluginMgr.state.needsApproval": "Needs approval",

  "settings.pluginMgr.source.manual": "Added by hand",
  "settings.pluginMgr.source.file": "File",
  "settings.pluginMgr.source.catalogue": "Catalogue",
  "settings.pluginMgr.source.url": "Address",
  "settings.pluginMgr.sig.valid": "Signed by {signer}",
  "settings.pluginMgr.sig.validAnon": "Signed",
  "settings.pluginMgr.sig.unsigned": "Unsigned",
  "settings.pluginMgr.sig.unknown_key": "Unknown key",
  "settings.pluginMgr.sig.manual": "Not checked",

  "settings.pluginMgr.cap.events": "Receive events",
  "settings.pluginMgr.cap.events.hint":
    "Is told when the hooks it subscribed to happen.",
  "settings.pluginMgr.cap.job.read": "Read jobs",
  "settings.pluginMgr.cap.job.read.hint":
    "Sees a job's name, category, state, priority and size. Never its NZB, its password or the full address it came from: only the host it was fetched from and the NZB's meta tags, without passwords, when it asks.",
  "settings.pluginMgr.cap.job.write": "Change jobs",
  "settings.pluginMgr.cap.job.write.hint":
    "Can rename a job, move it to another category, change its priority, hold it back or fail it.",
  "settings.pluginMgr.cap.http": "Reach other servers",
  "settings.pluginMgr.cap.http.hint":
    "Makes web requests to the hosts listed below, and only to those. It can send a job's name and category to them.",
  "settings.pluginMgr.cap.kv": "Keep its own data",
  "settings.pluginMgr.cap.kv.hint":
    "A small store of its own: at most 256 keys and 1 MiB.",
  "settings.pluginMgr.cap.files": "List and remove files of a job's output",
  "settings.pluginMgr.cap.files.hint":
    "Just before a job's output is published, sees the files in it and can remove some of them. Only in that job's own output folder, never the downloaded files, and never anything outside it.",
  "settings.pluginMgr.cap.log": "Write to its log",
  "settings.pluginMgr.cap.log.hint": "Lines shown on its page, 200 at most.",

  "settings.pluginMgr.detail.about": "About {name}",
  "settings.pluginMgr.detail.asks": "What it may do",
  "settings.pluginMgr.detail.source": "Where it came from",
  "settings.pluginMgr.detail.usage": "Resource use",
  "settings.pluginMgr.detail.log": "Log",
  "settings.pluginMgr.detail.noDescription": "No description.",
  "settings.pluginMgr.detail.id": "Id",
  "settings.pluginMgr.detail.version": "Version",
  "settings.pluginMgr.detail.kind": "Kind",
  "settings.pluginMgr.detail.entry": "Events go to",
  "settings.pluginMgr.detail.limits": "Limits per call",
  "settings.pluginMgr.detail.limits.value": "{ms} ms, {mb} MB",
  "settings.pluginMgr.detail.lastCall": "Last call",
  "settings.pluginMgr.detail.never": "Never",
  "settings.pluginMgr.detail.reason": "Why it is off",
  "settings.pluginMgr.detail.error": "Why it cannot be used",
  "settings.pluginMgr.detail.lastError": "Last failure",
  "settings.pluginMgr.detail.key": "Credentials",
  "settings.pluginMgr.detail.key.value": "Key {prefix}…",
  "settings.pluginMgr.detail.noKey":
    "None yet: they are made when it is enabled.",
  "settings.pluginMgr.detail.installedFrom":
    "Installed from {source}, version {version}",
  "settings.pluginMgr.detail.signature": "Signature",
  "settings.pluginMgr.detail.checksum": "SHA-256",
  "settings.pluginMgr.detail.handPlaced":
    "This plugin was put in the plugins folder by hand. gonzbd has no record of where it came from and did not check a signature.",
  "settings.pluginMgr.detail.moreAsked":
    "Its files now ask for more than you approved: {what}. Approve it when you enable the plugin.",
  "settings.pluginMgr.close": "Close",

  "settings.pluginMgr.stats.calls": "Calls",
  "settings.pluginMgr.stats.failures": "Failed",
  "settings.pluginMgr.stats.time": "Time spent",
  "settings.pluginMgr.stats.longest": "Longest call",
  "settings.pluginMgr.stats.memory": "Memory, highest",
  "settings.pluginMgr.stats.memoryRemote":
    "Not measured: it runs in its own process",
  "settings.pluginMgr.stats.storage": "Storage",
  "settings.pluginMgr.stats.storage.value":
    "{total} ({kv} in its store, {files} in files)",
  "settings.pluginMgr.stats.ms": "{n} ms",

  "settings.pluginMgr.log.refresh": "Refresh",
  "settings.pluginMgr.log.empty": "Nothing logged yet.",
  "settings.pluginMgr.log.host": "gonzbd",
  "settings.pluginMgr.log.plugin": "plugin",

  "settings.pluginMgr.action.enable": "Enable",
  "settings.pluginMgr.action.disable": "Disable",
  "settings.pluginMgr.action.update": "Update",
  "settings.pluginMgr.action.remove": "Remove",
  "settings.pluginMgr.action.newKey": "New credentials",
  "settings.pluginMgr.enabled": "{name} is running",
  "settings.pluginMgr.disabled": "{name} is off",
  "settings.pluginMgr.removed": "{name} was removed",
  "settings.pluginMgr.installed": "{name} {version} was installed",
  "settings.pluginMgr.installedNotEnabled":
    "{name} was installed but could not be switched on: {why}",
  "settings.pluginMgr.upToDate": "{name} is up to date",
  "settings.pluginMgr.updateFailed": "{name} could not be updated",

  "settings.pluginMgr.remove.title": "Remove {name}?",
  "settings.pluginMgr.remove.body":
    "This deletes the plugin's files and everything gonzbd stored for it: its data, state and credentials. There is no way back. Jobs are not touched.",
  "settings.pluginMgr.remove.confirm": "Remove plugin and data",

  "settings.pluginMgr.install.title": "Install a plugin",
  "settings.pluginMgr.install.sub":
    "Nothing is installed yet: you see what the plugin asks for first.",
  "settings.pluginMgr.install.tab.file": "From a file",
  "settings.pluginMgr.install.tab.catalogue": "From a catalogue",
  "settings.pluginMgr.install.tab.url": "Remote plugin",
  "settings.pluginMgr.install.file": "Plugin package",
  "settings.pluginMgr.install.file.hint":
    "A .zip or .tar.gz file of at most 32 MiB.",
  "settings.pluginMgr.install.sigFile": "Signature file (optional)",
  "settings.pluginMgr.install.sigFile.hint":
    "The .sig file of the package, if its author gave you one.",
  "settings.pluginMgr.install.chooseFile": "Choose a package first.",
  "settings.pluginMgr.install.check": "Check package",
  "settings.pluginMgr.install.checking": "Checking…",
  "settings.pluginMgr.install.catalogueUrl": "Catalogue address",
  "settings.pluginMgr.install.catalogueUrl.hint":
    "The address of a JSON catalogue of plugins.",
  "settings.pluginMgr.install.load": "Load catalogue",
  "settings.pluginMgr.install.catalogue.empty":
    "The catalogue lists no plugins.",
  "settings.pluginMgr.install.catalogue.signed": "Signed",
  "settings.pluginMgr.install.catalogue.unsigned": "Unsigned",
  "settings.pluginMgr.install.catalogue.installed": "Installed: {version}",
  "settings.pluginMgr.install.catalogue.update": "Update to {version}",
  "settings.pluginMgr.install.catalogue.pick": "Install {version}",
  "settings.pluginMgr.install.catalogue.aria": "Plugins in the catalogue",
  "settings.pluginMgr.install.url": "Address of the manifest",
  "settings.pluginMgr.install.url.hint":
    "A remote plugin runs on another machine; this is the address of its gonzbd-plugin.json. It cannot be signed.",
  "settings.pluginMgr.install.fetch": "Read manifest",
  "settings.pluginMgr.install.needUrl": "Enter an address first.",

  "settings.pluginMgr.approve.title.install": "Install {name} {version}?",
  "settings.pluginMgr.approve.title.update":
    "Update {name} from {from} to {version}?",
  "settings.pluginMgr.approve.title.enable": "Enable {name}?",
  "settings.pluginMgr.approve.asks": "It asks for",
  "settings.pluginMgr.approve.new": "New",
  "settings.pluginMgr.approve.newIntro":
    "This version asks for more than you approved before: {what}.",
  "settings.pluginMgr.approve.nothing": "It asks for no capabilities.",
  "settings.pluginMgr.approve.hosts": "It may reach these hosts",
  "settings.pluginMgr.approve.hooks": "It is told about",
  "settings.pluginMgr.approve.ui": "It adds to the interface",
  "settings.pluginMgr.approve.entry": "Events are sent to {entry}.",
  "settings.pluginMgr.approve.check": "I approve what this plugin asks for.",
  "settings.pluginMgr.approve.checkMore":
    "I approve what this version asks for, including the new items.",
  "settings.pluginMgr.approve.enableAfter": "Switch it on after installing",
  "settings.pluginMgr.approve.confirmInstall": "Install",
  "settings.pluginMgr.approve.confirmUpdate": "Update",
  "settings.pluginMgr.approve.confirmEnable": "Enable",
  "settings.pluginMgr.approve.wasRunning":
    "It is running now and keeps its data. If the new version does not start, the old one is put back.",

  "settings.pluginMgr.sigBox.valid":
    "The signature is valid: this package was signed by {signer} (key {id}) and has not been changed.",
  "settings.pluginMgr.sigBox.unsigned.title": "This package is not signed",
  "settings.pluginMgr.sigBox.unsigned":
    "gonzbd cannot tell who made it or whether it was changed on the way. Install it only if you trust where it came from.",
  "settings.pluginMgr.sigBox.unknown.title":
    "Signed with a key you do not trust",
  "settings.pluginMgr.sigBox.unknown":
    "The package carries a signature of key {id}, which is not the first-party key and not one you added. gonzbd cannot check it. Add the key under Trusted keys to verify it next time.",
  "settings.pluginMgr.sigBox.accept":
    "I understand and want to install it without a verified signature.",
  "settings.pluginMgr.sigBox.remote":
    "A remote plugin runs on another machine and is not signed. It receives the events you subscribe it to, and the API key it gets reaches only what its capabilities allow.",

  "settings.pluginMgr.creds.title": "Credentials of {name}",
  "settings.pluginMgr.creds.body":
    "Copy them now: they are shown once. Only a hash of the key is stored; the signing secret is needed to check the events gonzbd sends.",
  "settings.pluginMgr.creds.key": "API key",
  "settings.pluginMgr.creds.secret": "Signing secret",

  "settings.pluginMgr.keys.title": "Trusted keys",
  "settings.pluginMgr.keys.sub":
    "Plugin signatures are checked against these public keys. The first-party key is part of gonzbd; add the key of an author you trust to verify their plugins too.",
  "settings.pluginMgr.keys.firstParty": "First party",
  "settings.pluginMgr.keys.id": "Key {id}",
  "settings.pluginMgr.keys.add": "Add a key",
  "settings.pluginMgr.keys.public": "Public key",
  "settings.pluginMgr.keys.public.hint":
    "The base64 text of the 32-byte public key, as printed by `gonzbd plugin keygen`.",
  "settings.pluginMgr.keys.label": "Label",
  "settings.pluginMgr.keys.label.placeholder": "Who it belongs to",
  "settings.pluginMgr.keys.added": "The key was added",
  "settings.pluginMgr.keys.removed": "The key was removed",
  "settings.pluginMgr.keys.remove.aria": "Stop trusting {label}",
  "settings.pluginMgr.keys.noLabel": "Unnamed key",
} as const;
