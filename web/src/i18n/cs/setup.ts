import type { setup } from "../en/setup.ts";

// Czech. Typed against the English keys: a key missing here fails tsc.
export const csSetup = {
  "setup.pill.account": "Účet",
  "setup.pill.server": "Server",
  "setup.pill.storage": "Úložiště",
  "setup.pill.apps": "Aplikace",
  "setup.pill.done": "Hotovo",
  "setup.loadFailed": "Průvodce nastavením se nepodařilo načíst",
  "setup.continue": "Pokračovat",
  "setup.skipForNow": "Zatím přeskočit",
  "setup.server.import.title": "Přecházíte ze SABnzbd?",
  "setup.server.import.body":
    "Nahrajte sabnzbd.ini a naimportujte všechny servery včetně přihlašovacích údajů. Před uložením uvidíte náhled.",
  "setup.server.import.upload": "Nahrát sabnzbd.ini",
  "setup.server.host": "Hostitel",
  "setup.server.port": "Port",
  "setup.server.username": "Uživatelské jméno",
  "setup.server.password": "Heslo",
  "setup.server.maxConns": "Max. připojení",
  "setup.server.maxConns.hint":
    "Limit vašeho tarifu; optimální počet najde ladění",
  "setup.server.tls": "TLS",
  "setup.server.tls.hint": "Ověřovat certifikát",
  "setup.server.added": "Server je přidán a otestován",
  "setup.server.addedHint":
    "Další servery, záložní servery a blokové účty můžete přidat na obrazovce Servery.",
  "setup.server.testing": "Testování…",
  "setup.server.testContinue": "Otestovat a pokračovat",
  "setup.storage.categoryNameRequired": "Zadejte název kategorie.",
  "setup.storage.incomplete": "Složka nedokončených",
  "setup.storage.complete": "Složka dokončených",
  "setup.storage.lead":
    "gonzbd zkontroluje, zda do obou složek může zapisovat a kolik mají místa. Kontrola nic nevytváří ani nezapisuje.",
  "setup.storage.checkFailed": "Složky se nepodařilo zkontrolovat",
  "setup.storage.categories": "Kategorie",
  "setup.storage.categoriesLead":
    "Kategorie ukládá dokončená stahování do vlastní složky. Aplikace, která přidává vaše stahování, posílá vlastní kategorii, proto přidejte ty, které používáte, například tv a filmy.",
  "setup.storage.noCategory": "Zatím žádná kategorie.",
  "setup.storage.category": "Kategorie",
  "setup.storage.category.placeholder": "tv",
  "setup.storage.folder": "Složka",
  "setup.apps.lead":
    "Ostatní nástroje se k gonzbd připojují přes jeho API. V nástroji přidejte klienta pro stahování s touto adresou a svým plným klíčem API (najdete ho v části Přístup k API v Nastavení). Jako typ klienta pro stahování zvolte v druhém nástroji SABnzbd.",
  "setup.apps.hostPort": "Hostitel a port",
  "setup.apps.apiKey": "Klíč API",
  "setup.apps.showKey": "Zobrazit klíč API",
  "setup.apps.connected": "Klient je připojen",
  "setup.apps.connectedBody": "{client} zavolal API s plným klíčem API.",
  "setup.apps.waiting":
    "Čeká se na první volání API. Tato stránka si ho všimne sama.",
  "setup.done.ready":
    "Můžete začít stahovat. Vše zde lze později změnit v Nastavení.",
  "setup.done.readyNamed":
    "{username}, můžete začít stahovat. Vše zde lze později změnit v Nastavení.",
  "setup.done.stepDone": "Hotovo",
  "setup.done.stepSkipped": "Přeskočeno",
  "setup.done.stepNotDone": "Nehotovo",
  "setup.done.open": "Otevřít přehled",
  "setup.account.exists": "Účet správce existuje",
  "setup.account.signedInAs": "Jste přihlášeni jako {username}.",
  "setup.account.body": "Klíče se spravují v Nastavení, Uživatelé.",
  "setup.title.account": "Váš účet správce",
  "setup.title.server": "Přidejte první server Usenetu",
  "setup.title.storage": "Zkontrolujte složky a přidejte kategorie",
  "setup.title.apps": "Připojte aplikaci",
  "setup.title.done": "Vše je připraveno",
  "setup.main.free": "{size} volných",
  "setup.main.firstRun": "První spuštění",
  "setup.main.heading": "Nastavte gonzbd zhruba za dvě minuty",
  "setup.main.intro":
    "Přineste konfiguraci SABnzbd a většina se vyplní sama: servery, klíče, kategorie a cesty. Fronty a historie se neimportují.",
  "setup.main.stateFolder": "Složka stavu",
  "setup.main.step": "Krok {step} z {total}",
  "setup.main.skipSetup": "Přeskočit nastavení",
  "setup.main.loading": "Načítání průvodce nastavením…",
} satisfies Record<keyof typeof setup, string>;
