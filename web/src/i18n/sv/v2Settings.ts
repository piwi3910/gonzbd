import type { v2Settings } from "../en/v2Settings.ts";

// sv. Typed against the English keys: a key missing here fails tsc.
export const svV2Settings = {
  "settings.v2.sub.general":
    "Språk, utseende, dubblettkontroll och vad nya nedladdningar gör",
  "settings.v2.sub.protocols":
    "Slå på eller av varje protokoll och ställ in hastighetsgräns och seedingmål",
  "settings.v2.sub.storage":
    "Mappar, kategorier, sorteringsregler, bevakad mapp och vad som städas",
  "settings.v2.sub.pp":
    "Vad som händer med en nedladdning när den är klar: reparation, uppackning och lösenord",
  "settings.v2.sub.arr":
    "Anslut dina mediaappar via API:erna för SABnzbd och qBittorrent",
  "settings.v2.sub.notify":
    "Där Gonzo berättar vad som hänt: kanaler, händelser, kvotvarningar, webhooks och push",
  "settings.v2.sub.plugins":
    "Installera tillägg, granska vad varje får göra och bestäm vilka som är betrodda",
  "settings.v2.sub.rss": "Flöden som lägger till nedladdningar av sig själva",
  "settings.v2.sub.users": "Konton, kvoter, API-nycklar och token",
  "settings.v2.sub.network":
    "DNS, proxyservrar, certifikat, portar och mätvärdesändpunkter",
  "settings.v2.sub.backup":
    "Säkerhetskopiera och återställ konfigurationen, eller hämta den från en annan klient",
  "settings.v2.sub.about": "Versionen du kör och om en nyare finns",
  "settings.v2.sub.plugin": "Inställningar för det här tillägget",
  "settings.v2.unsaved.title": "Osparade ändringar",
  "settings.v2.unsaved.save": "Spara ändringar",
  "settings.v2.unsaved.discard": "Släng ändringar",
  "settings.v2.unsaved.section": "Det här avsnittet",
  "settings.v2.leave.title": "Lämna utan att spara?",
  "settings.v2.leave.body": "De här har osparade ändringar: {names}.",
  "settings.v2.leave.stay": "Stanna kvar",
  "settings.v2.leave.leave": "Lämna utan att spara",
  "settings.v2.protocols.title": "Protokoll",
  "settings.v2.protocols.sub":
    "Ett avstängt protokoll tar inga nya jobb och dess köade jobb väntar",
  "settings.v2.protocols.col.protocol": "Protokoll",
  "settings.v2.protocols.col.limit": "Aktuell hastighetsgräns",
  "settings.v2.protocols.col.state": "Status",
  "settings.v2.protocols.use": "Använd {name}",
  "settings.v2.protocols.switchedOn": "{name} påslaget",
  "settings.v2.protocols.switchedOff":
    "{name} avstängt, dess köade jobb är pausade",
  "settings.v2.protocols.loadError": "Protokollen kunde inte läsas in",
  "settings.v2.orphans.title": "Kvarlämnade filer",
  "settings.v2.orphans.sub": "Filer som inget jobb äger",
  "settings.v2.orphans.find": "Hitta kvarlämnat",
  "settings.v2.orphans.body":
    "En torrkörning listar filerna i mapparna för ofullständigt och tillfälligt och i avbrutna publiceringsmappar som inget jobb äger. Inget tas bort förrän du bockar för det och bekräftar.",
} satisfies Record<keyof typeof v2Settings, string>;
