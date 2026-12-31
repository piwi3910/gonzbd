import type { v2Settings } from "../en/v2Settings.ts";

// de. Typed against the English keys: a key missing here fails tsc.
export const deV2Settings = {
  "settings.v2.sub.general":
    "Sprache, Darstellung, Duplikatprüfung und was neue Downloads tun",
  "settings.v2.sub.protocols":
    "Jedes Protokoll ein- oder ausschalten, Geschwindigkeitsgrenze und Seeding-Ziele festlegen",
  "settings.v2.sub.storage":
    "Ordner, Kategorien, Sortierregeln, der überwachte Ordner und was aufgeräumt wird",
  "settings.v2.sub.pp":
    "Was mit einem Download nach dem Abschluss geschieht: Reparatur, Entpacken und Passwörter",
  "settings.v2.sub.arr":
    "Medien-Apps über die SABnzbd- und qBittorrent-API verbinden",
  "settings.v2.sub.notify":
    "Wo Gonzo Ihnen mitteilt, was passiert ist: Kanäle, Ereignisse, Kontingent-Warnungen, Webhooks und Push",
  "settings.v2.sub.plugins":
    "Plugins installieren, prüfen was jedes darf und festlegen, wem vertraut wird",
  "settings.v2.sub.rss": "Feeds, die Downloads von selbst hinzufügen",
  "settings.v2.sub.users": "Konten, Kontingente, API-Schlüssel und Tokens",
  "settings.v2.sub.network":
    "DNS, Proxys, Zertifikate, Ports und die Metrik-Endpunkte",
  "settings.v2.sub.backup":
    "Die Konfiguration sichern und wiederherstellen oder von einem anderen Client übernehmen",
  "settings.v2.sub.about":
    "Die laufende Version und ob eine neuere erschienen ist",
  "settings.v2.sub.plugin": "Die Einstellungen dieses Plugins",
  "settings.v2.unsaved.title": "Nicht gespeicherte Änderungen",
  "settings.v2.unsaved.save": "Änderungen speichern",
  "settings.v2.unsaved.discard": "Änderungen verwerfen",
  "settings.v2.unsaved.section": "Dieser Abschnitt",
  "settings.v2.leave.title": "Ohne Speichern verlassen?",
  "settings.v2.leave.body":
    "Diese haben nicht gespeicherte Änderungen: {names}.",
  "settings.v2.leave.stay": "Hier bleiben",
  "settings.v2.leave.leave": "Ohne Speichern verlassen",
  "settings.v2.protocols.title": "Protokolle",
  "settings.v2.protocols.sub":
    "Ein ausgeschaltetes Protokoll nimmt keine neuen Aufträge an, seine wartenden Aufträge warten",
  "settings.v2.protocols.col.protocol": "Protokoll",
  "settings.v2.protocols.col.limit": "Aktuelle Geschwindigkeitsgrenze",
  "settings.v2.protocols.col.state": "Status",
  "settings.v2.protocols.use": "{name} verwenden",
  "settings.v2.protocols.switchedOn": "{name} eingeschaltet",
  "settings.v2.protocols.switchedOff":
    "{name} ausgeschaltet, die wartenden Aufträge sind pausiert",
  "settings.v2.protocols.loadError":
    "Die Protokolle konnten nicht geladen werden",
  "settings.v2.orphans.title": "Übrig gebliebene Dateien",
  "settings.v2.orphans.sub": "Dateien, die zu keinem Auftrag gehören",
  "settings.v2.orphans.find": "Reste suchen",
  "settings.v2.orphans.body":
    "Ein Probelauf listet die Dateien in den Ordnern für Unvollständiges und Temporäres sowie unterbrochene Veröffentlichungsordner auf, die keinem Auftrag gehören. Nichts wird entfernt, bevor Sie es ankreuzen und bestätigen.",
} satisfies Record<keyof typeof v2Settings, string>;
