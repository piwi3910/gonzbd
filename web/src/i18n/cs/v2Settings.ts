import type { v2Settings } from "../en/v2Settings.ts";

// cs. Typed against the English keys: a key missing here fails tsc.
export const csV2Settings = {
  "settings.v2.sub.general":
    "Jazyk, vzhled, kontrola duplicit a chování nových stahování",
  "settings.v2.sub.protocols":
    "Zapněte nebo vypněte každý protokol a nastavte jeho limit rychlosti a cíle sdílení",
  "settings.v2.sub.storage":
    "Složky, kategorie, pravidla řazení, sledovaná složka a co se uklízí",
  "settings.v2.sub.pp":
    "Co se stane se stahováním po dokončení: oprava, rozbalení a hesla",
  "settings.v2.sub.arr":
    "Propojte své mediální aplikace přes API SABnzbd a qBittorrent",
  "settings.v2.sub.notify":
    "Kde vám Gonzo dává vědět, co se stalo: kanály, události, upozornění na kvótu, webhooky a push",
  "settings.v2.sub.plugins":
    "Instalujte doplňky, prohlédněte si, co který smí, a rozhodněte, komu věřit",
  "settings.v2.sub.rss": "Kanály, které samy přidávají stahování",
  "settings.v2.sub.users": "Účty, kvóty, klíče API a tokeny",
  "settings.v2.sub.network":
    "DNS, proxy, certifikáty, porty a koncové body metrik",
  "settings.v2.sub.backup":
    "Zálohujte a obnovte konfiguraci, nebo ji převezměte z jiného klienta",
  "settings.v2.sub.about": "Používaná verze a zda existuje novější",
  "settings.v2.sub.plugin": "Nastavení tohoto doplňku",
  "settings.v2.unsaved.title": "Neuložené změny",
  "settings.v2.unsaved.save": "Uložit změny",
  "settings.v2.unsaved.discard": "Zahodit změny",
  "settings.v2.unsaved.section": "Tato sekce",
  "settings.v2.leave.title": "Odejít bez uložení?",
  "settings.v2.leave.body": "Tyto části mají neuložené změny: {names}.",
  "settings.v2.leave.stay": "Zůstat zde",
  "settings.v2.leave.leave": "Odejít bez uložení",
  "settings.v2.protocols.title": "Protokoly",
  "settings.v2.protocols.sub":
    "Vypnutý protokol nepřijímá nové úlohy a jeho úlohy ve frontě čekají",
  "settings.v2.protocols.col.protocol": "Protokol",
  "settings.v2.protocols.col.limit": "Aktuální limit rychlosti",
  "settings.v2.protocols.col.state": "Stav",
  "settings.v2.protocols.use": "Používat: {name}",
  "settings.v2.protocols.switchedOn": "{name} zapnuto",
  "settings.v2.protocols.switchedOff":
    "{name} vypnuto, jeho úlohy ve frontě jsou pozastaveny",
  "settings.v2.protocols.loadError": "Protokoly se nepodařilo načíst",
  "settings.v2.orphans.title": "Zbylé soubory",
  "settings.v2.orphans.sub": "Soubory, které nepatří žádné úloze",
  "settings.v2.orphans.find": "Najít zbytky",
  "settings.v2.orphans.body":
    "Zkušební běh vypíše soubory ve složkách nedokončeného a dočasného obsahu a v přerušených složkách publikace, které nepatří žádné úloze. Nic se neodstraní, dokud to nezaškrtnete a nepotvrdíte.",
} satisfies Record<keyof typeof v2Settings, string>;
