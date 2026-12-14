import type { pluginManager } from "../en/pluginManager.ts";

// Dutch. Typed against the English keys: a key missing here fails tsc.
export const nlPluginManager = {
  "settings.panes.plugins": "Plug-ins",

  "settings.pluginMgr.what": "de plug-ins",
  "settings.pluginMgr.title": "Plug-ins",
  "settings.pluginMgr.sub":
    "Kleine programma's die gonzbd op vaste momenten in het leven van een job aanroept. Een plug-in doet niets totdat u hem inschakelt, en dan alleen wat u hebt goedgekeurd.",
  "settings.pluginMgr.install": "Plug-in installeren",
  "settings.pluginMgr.keys": "Vertrouwde sleutels",
  "settings.pluginMgr.rescan": "Map opnieuw lezen",
  "settings.pluginMgr.empty":
    "Nog geen plug-ins. Installeer er een uit een bestand, een catalogus of het adres van een externe plug-in.",
  "settings.pluginMgr.col.plugin": "Plug-in",
  "settings.pluginMgr.col.kind": "Soort",
  "settings.pluginMgr.col.state": "Status",
  "settings.pluginMgr.col.source": "Bron",
  "settings.pluginMgr.col.on": "Aan",
  "settings.pluginMgr.col.actions": "Acties",
  "settings.pluginMgr.details.aria": "Details van {name}",
  "settings.pluginMgr.enable.aria": "{name} inschakelen",
  "settings.pluginMgr.failed": "{name} kon niet worden gewijzigd",

  "settings.pluginMgr.kind.js": "JavaScript",
  "settings.pluginMgr.kind.wasm": "WebAssembly",
  "settings.pluginMgr.kind.remote": "Extern",

  "settings.pluginMgr.state.enabled": "Actief",
  "settings.pluginMgr.state.disabled": "Uit",
  "settings.pluginMgr.state.unusable": "Onbruikbaar",
  "settings.pluginMgr.state.switchedOff": "Uitgeschakeld",
  "settings.pluginMgr.state.needsApproval": "Goedkeuring nodig",

  "settings.pluginMgr.source.manual": "Met de hand toegevoegd",
  "settings.pluginMgr.source.file": "Bestand",
  "settings.pluginMgr.source.catalogue": "Catalogus",
  "settings.pluginMgr.source.url": "Adres",
  "settings.pluginMgr.sig.valid": "Ondertekend door {signer}",
  "settings.pluginMgr.sig.validAnon": "Ondertekend",
  "settings.pluginMgr.sig.unsigned": "Niet ondertekend",
  "settings.pluginMgr.sig.unknown_key": "Onbekende sleutel",
  "settings.pluginMgr.sig.manual": "Niet gecontroleerd",

  "settings.pluginMgr.cap.events": "Gebeurtenissen ontvangen",
  "settings.pluginMgr.cap.events.hint":
    "Hoort het wanneer de hooks waarop hij zich abonneerde plaatsvinden.",
  "settings.pluginMgr.cap.job.read": "Jobs lezen",
  "settings.pluginMgr.cap.job.read.hint":
    "Ziet naam, categorie, status, prioriteit en grootte van een job. Nooit de NZB, het wachtwoord of het volledige bronadres: alleen de host waar de NZB vandaan kwam en de meta-tags van de NZB, zonder wachtwoorden, als hij erom vraagt.",
  "settings.pluginMgr.cap.job.write": "Jobs wijzigen",
  "settings.pluginMgr.cap.job.write.hint":
    "Kan een job hernoemen, naar een andere categorie verplaatsen, de prioriteit wijzigen, vasthouden of laten mislukken.",
  "settings.pluginMgr.cap.http": "Andere servers bereiken",
  "settings.pluginMgr.cap.http.hint":
    "Doet webverzoeken aan de hieronder genoemde hosts, en alleen aan die. Het kan de naam en categorie van een job daarheen sturen.",
  "settings.pluginMgr.cap.kv": "Eigen gegevens bewaren",
  "settings.pluginMgr.cap.kv.hint":
    "Een kleine eigen opslag: hooguit 256 sleutels en 1 MiB.",
  "settings.pluginMgr.cap.files":
    "Bestanden van de uitvoer van een job tonen en verwijderen",
  "settings.pluginMgr.cap.files.hint":
    "Ziet vlak voordat de uitvoer van een job wordt gepubliceerd de bestanden erin en kan er een deel van verwijderen. Alleen in de eigen uitvoermap van die job, nooit de gedownloade bestanden en nooit iets daarbuiten.",
  "settings.pluginMgr.cap.log": "In zijn logboek schrijven",
  "settings.pluginMgr.cap.log.hint":
    "Regels die op de pagina van de plug-in staan, hooguit 200.",

  "settings.pluginMgr.detail.about": "Over {name}",
  "settings.pluginMgr.detail.asks": "Wat hij mag",
  "settings.pluginMgr.detail.source": "Waar hij vandaan komt",
  "settings.pluginMgr.detail.usage": "Gebruik van middelen",
  "settings.pluginMgr.detail.log": "Logboek",
  "settings.pluginMgr.detail.noDescription": "Geen beschrijving.",
  "settings.pluginMgr.detail.id": "Id",
  "settings.pluginMgr.detail.version": "Versie",
  "settings.pluginMgr.detail.kind": "Soort",
  "settings.pluginMgr.detail.entry": "Gebeurtenissen gaan naar",
  "settings.pluginMgr.detail.limits": "Limieten per aanroep",
  "settings.pluginMgr.detail.limits.value": "{ms} ms, {mb} MB",
  "settings.pluginMgr.detail.lastCall": "Laatste aanroep",
  "settings.pluginMgr.detail.never": "Nooit",
  "settings.pluginMgr.detail.reason": "Waarom hij uit staat",
  "settings.pluginMgr.detail.error": "Waarom hij onbruikbaar is",
  "settings.pluginMgr.detail.lastError": "Laatste fout",
  "settings.pluginMgr.detail.key": "Inloggegevens",
  "settings.pluginMgr.detail.key.value": "Sleutel {prefix}…",
  "settings.pluginMgr.detail.noKey":
    "Nog geen: ze worden gemaakt bij het inschakelen.",
  "settings.pluginMgr.detail.installedFrom":
    "Geïnstalleerd uit {source}, versie {version}",
  "settings.pluginMgr.detail.signature": "Handtekening",
  "settings.pluginMgr.detail.checksum": "SHA-256",
  "settings.pluginMgr.detail.handPlaced":
    "Deze plug-in is met de hand in de pluginsmap gezet. gonzbd weet niet waar hij vandaan komt en heeft geen handtekening gecontroleerd.",
  "settings.pluginMgr.detail.moreAsked":
    "Zijn bestanden vragen nu om meer dan u hebt goedgekeurd: {what}. Keur het goed wanneer u de plug-in inschakelt.",
  "settings.pluginMgr.close": "Sluiten",

  "settings.pluginMgr.stats.calls": "Aanroepen",
  "settings.pluginMgr.stats.failures": "Mislukt",
  "settings.pluginMgr.stats.time": "Bestede tijd",
  "settings.pluginMgr.stats.longest": "Langste aanroep",
  "settings.pluginMgr.stats.memory": "Geheugen, hoogste",
  "settings.pluginMgr.stats.memoryRemote":
    "Niet gemeten: hij draait in een eigen proces",
  "settings.pluginMgr.stats.storage": "Opslag",
  "settings.pluginMgr.stats.storage.value":
    "{total} ({kv} in de eigen opslag, {files} aan bestanden)",
  "settings.pluginMgr.stats.ms": "{n} ms",

  "settings.pluginMgr.log.refresh": "Vernieuwen",
  "settings.pluginMgr.log.empty": "Nog niets gelogd.",
  "settings.pluginMgr.log.host": "gonzbd",
  "settings.pluginMgr.log.plugin": "plug-in",

  "settings.pluginMgr.action.enable": "Inschakelen",
  "settings.pluginMgr.action.disable": "Uitschakelen",
  "settings.pluginMgr.action.update": "Bijwerken",
  "settings.pluginMgr.action.remove": "Verwijderen",
  "settings.pluginMgr.action.newKey": "Nieuwe inloggegevens",
  "settings.pluginMgr.enabled": "{name} is actief",
  "settings.pluginMgr.disabled": "{name} staat uit",
  "settings.pluginMgr.removed": "{name} is verwijderd",
  "settings.pluginMgr.installed": "{name} {version} is geïnstalleerd",
  "settings.pluginMgr.installedNotEnabled":
    "{name} is geïnstalleerd maar kon niet worden ingeschakeld: {why}",
  "settings.pluginMgr.upToDate": "{name} is up-to-date",
  "settings.pluginMgr.updateFailed": "{name} kon niet worden bijgewerkt",

  "settings.pluginMgr.remove.title": "{name} verwijderen?",
  "settings.pluginMgr.remove.body":
    "Dit verwijdert de bestanden van de plug-in en alles wat gonzbd ervoor bewaarde: zijn gegevens, status en inloggegevens. Er is geen weg terug. Jobs blijven ongemoeid.",
  "settings.pluginMgr.remove.confirm": "Plug-in en gegevens verwijderen",

  "settings.pluginMgr.install.title": "Een plug-in installeren",
  "settings.pluginMgr.install.sub":
    "Er wordt nog niets geïnstalleerd: eerst ziet u waar de plug-in om vraagt.",
  "settings.pluginMgr.install.tab.file": "Uit een bestand",
  "settings.pluginMgr.install.tab.catalogue": "Uit een catalogus",
  "settings.pluginMgr.install.tab.url": "Externe plug-in",
  "settings.pluginMgr.install.file": "Pluginpakket",
  "settings.pluginMgr.install.file.hint":
    "Een .zip- of .tar.gz-bestand van hooguit 32 MiB.",
  "settings.pluginMgr.install.sigFile": "Handtekeningbestand (optioneel)",
  "settings.pluginMgr.install.sigFile.hint":
    "Het .sig-bestand van het pakket, als de auteur er een gaf.",
  "settings.pluginMgr.install.chooseFile": "Kies eerst een pakket.",
  "settings.pluginMgr.install.check": "Pakket controleren",
  "settings.pluginMgr.install.checking": "Bezig met controleren…",
  "settings.pluginMgr.install.catalogueUrl": "Adres van de catalogus",
  "settings.pluginMgr.install.catalogueUrl.hint":
    "Het adres van een JSON-catalogus van plug-ins.",
  "settings.pluginMgr.install.load": "Catalogus laden",
  "settings.pluginMgr.install.catalogue.empty":
    "De catalogus vermeldt geen plug-ins.",
  "settings.pluginMgr.install.catalogue.signed": "Ondertekend",
  "settings.pluginMgr.install.catalogue.unsigned": "Niet ondertekend",
  "settings.pluginMgr.install.catalogue.installed": "Geïnstalleerd: {version}",
  "settings.pluginMgr.install.catalogue.update": "Bijwerken naar {version}",
  "settings.pluginMgr.install.catalogue.pick": "{version} installeren",
  "settings.pluginMgr.install.catalogue.aria": "Plug-ins in de catalogus",
  "settings.pluginMgr.install.url": "Adres van het manifest",
  "settings.pluginMgr.install.url.hint":
    "Een externe plug-in draait op een andere machine; dit is het adres van zijn gonzbd-plugin.json. Hij kan niet worden ondertekend.",
  "settings.pluginMgr.install.fetch": "Manifest lezen",
  "settings.pluginMgr.install.needUrl": "Vul eerst een adres in.",

  "settings.pluginMgr.approve.title.install": "{name} {version} installeren?",
  "settings.pluginMgr.approve.title.update":
    "{name} bijwerken van {from} naar {version}?",
  "settings.pluginMgr.approve.title.enable": "{name} inschakelen?",
  "settings.pluginMgr.approve.asks": "Hij vraagt om",
  "settings.pluginMgr.approve.new": "Nieuw",
  "settings.pluginMgr.approve.newIntro":
    "Deze versie vraagt om meer dan u eerder goedkeurde: {what}.",
  "settings.pluginMgr.approve.nothing": "Hij vraagt om geen rechten.",
  "settings.pluginMgr.approve.hosts": "Hij mag deze hosts bereiken",
  "settings.pluginMgr.approve.hooks": "Hij hoort van",
  "settings.pluginMgr.approve.ui": "Hij voegt toe aan de interface",
  "settings.pluginMgr.approve.entry": "Gebeurtenissen gaan naar {entry}.",
  "settings.pluginMgr.approve.check":
    "Ik keur goed waar deze plug-in om vraagt.",
  "settings.pluginMgr.approve.checkMore":
    "Ik keur goed waar deze versie om vraagt, ook de nieuwe onderdelen.",
  "settings.pluginMgr.approve.enableAfter": "Na het installeren inschakelen",
  "settings.pluginMgr.approve.confirmInstall": "Installeren",
  "settings.pluginMgr.approve.confirmUpdate": "Bijwerken",
  "settings.pluginMgr.approve.confirmEnable": "Inschakelen",
  "settings.pluginMgr.approve.wasRunning":
    "Hij draait nu en houdt zijn gegevens. Start de nieuwe versie niet, dan komt de oude terug.",

  "settings.pluginMgr.sigBox.valid":
    "De handtekening klopt: dit pakket is ondertekend door {signer} (sleutel {id}) en niet gewijzigd.",
  "settings.pluginMgr.sigBox.unsigned.title": "Dit pakket is niet ondertekend",
  "settings.pluginMgr.sigBox.unsigned":
    "gonzbd kan niet nagaan wie het maakte of of het onderweg is gewijzigd. Installeer het alleen als u de herkomst vertrouwt.",
  "settings.pluginMgr.sigBox.unknown.title":
    "Ondertekend met een sleutel die u niet vertrouwt",
  "settings.pluginMgr.sigBox.unknown":
    "Het pakket draagt een handtekening van sleutel {id}, die niet de eerstepartijsleutel is en niet door u is toegevoegd. gonzbd kan haar niet controleren. Voeg de sleutel toe onder Vertrouwde sleutels om haar de volgende keer te controleren.",
  "settings.pluginMgr.sigBox.accept":
    "Ik begrijp het en wil het installeren zonder gecontroleerde handtekening.",
  "settings.pluginMgr.sigBox.remote":
    "Een externe plug-in draait op een andere machine en is niet ondertekend. Hij krijgt de gebeurtenissen waarop u hem abonneert, en de API-sleutel die hij krijgt reikt alleen zo ver als zijn rechten toestaan.",

  "settings.pluginMgr.creds.title": "Inloggegevens van {name}",
  "settings.pluginMgr.creds.body":
    "Kopieer ze nu: ze worden één keer getoond. Van de sleutel wordt alleen een hash bewaard; het ondertekeningsgeheim is nodig om de gebeurtenissen van gonzbd te controleren.",
  "settings.pluginMgr.creds.key": "API-sleutel",
  "settings.pluginMgr.creds.secret": "Ondertekeningsgeheim",

  "settings.pluginMgr.keys.title": "Vertrouwde sleutels",
  "settings.pluginMgr.keys.sub":
    "Handtekeningen van plug-ins worden gecontroleerd tegen deze publieke sleutels. De eerstepartijsleutel zit in gonzbd; voeg de sleutel van een auteur die u vertrouwt toe om ook zijn plug-ins te controleren.",
  "settings.pluginMgr.keys.firstParty": "Eerste partij",
  "settings.pluginMgr.keys.id": "Sleutel {id}",
  "settings.pluginMgr.keys.add": "Een sleutel toevoegen",
  "settings.pluginMgr.keys.public": "Publieke sleutel",
  "settings.pluginMgr.keys.public.hint":
    "De base64-tekst van de publieke sleutel van 32 bytes, zoals `gonzbd plugin keygen` hem toont.",
  "settings.pluginMgr.keys.label": "Label",
  "settings.pluginMgr.keys.label.placeholder": "Van wie hij is",
  "settings.pluginMgr.keys.added": "De sleutel is toegevoegd",
  "settings.pluginMgr.keys.removed": "De sleutel is verwijderd",
  "settings.pluginMgr.keys.remove.aria": "{label} niet meer vertrouwen",
  "settings.pluginMgr.keys.noLabel": "Naamloze sleutel",
} satisfies Record<keyof typeof pluginManager, string>;
