import type { dscp } from "../en/dscp.ts";

// Czech. Typed against the English keys: a key missing here fails tsc.
export const csDscp = {
  "dscp.title": "Označování provozu (DSCP)",
  "dscp.description":
    "Označte, co gonzbd odesílá, hodnotou DSCP podle druhu provozu. Router, který řadí do front podle třídy, tak může dát stahování nízkou prioritu, aniž by musel filtrovat porty nebo adresy. Označují se pouze pakety, které gonzbd odesílá; označení příchozích dat musí provést router (viz dokumentace).",
  "dscp.enable": "Označovat provoz",
  "dscp.enable.hint":
    "Ve výchozím stavu vypnuto: dokud je vypnuto, gonzbd nenastavuje žádnou volbu soketu. Změna se týká nových připojení a nevyžaduje restart; otevřená připojení si ponechají hodnotu, s jakou vznikla. Pro stahování se doporučuje CS1 (nízká priorita).",
  "dscp.class.usenet": "Stahování z Usenetu",
  "dscp.class.usenet.hint":
    "Každé připojení k news serveru včetně alternativních koncových bodů. Přes proxy se označuje pouze připojení, které gonzbd otevře k proxy.",
  "dscp.class.download": "Ostatní odchozí stahování",
  "dscp.class.download.hint":
    "Stahování souborů NZB podle adresy a později i další zdroje stahování.",
  "dscp.class.api": "Volání indexerů a integrací",
  "dscp.class.api.hint": "Volání indexerů a integrací a webhooky.",
  "dscp.class.web": "Odpovědi webového rozhraní a API",
  "dscp.class.web.hint":
    "Co gonzbd poskytuje prohlížečům a aplikacím, které používají jeho API.",
  "dscp.value.none": "Neoznačeno",
  "dscp.value.number": "Číslo (0 až 63)",
  "dscp.number.aria": "{class}: číslo DSCP od 0 do 63",
  "dscp.number.invalid": "Zadejte celé číslo od 0 do 63",
  "dscp.save": "Uložit označování provozu",
  "dscp.saved": "Označování provozu uloženo",
  "dscp.footerNote": "Nová připojení použijí změnu okamžitě",
  "dscp.loadFailed": "Označování provozu se nepodařilo načíst",
  "dscp.status.off": "Vypnuto",
  "dscp.status.pending": "Čeká na připojení",
  "dscp.status.ok": "Označeno",
  "dscp.status.refused": "Systém odmítl",
  "dscp.refused.detail":
    "Systém uvedl: {error}. gonzbd funguje dál, bez označení.",
  "diagnostics.dscp.title": "Označování provozu (DSCP)",
  "diagnostics.dscp.sub":
    "Zda je každý druh provozu označen a zda systém označení přijal.",
  "diagnostics.dscp.off": "Označování je vypnuté. Zapnete ho v Nastavení, Síť.",
  "diagnostics.dscp.value": "Hodnota",
  "diagnostics.dscp.counts": "Označeno: {marked}, odmítnuto: {refused}",
  "diagnostics.dscp.settings": "Nastavení",
} satisfies Record<keyof typeof dscp, string>;
