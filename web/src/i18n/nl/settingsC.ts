import type { settingsC } from "../en/settingsC.ts";

// Dutch. Typed against the English keys: a key missing here fails tsc.
export const nlSettingsC = {
  "settings.signInBox.idle.1d": "1 dag",
  "settings.signInBox.idle.7d": "7 dagen",
  "settings.signInBox.idle.30d": "30 dagen",
  "settings.signInBox.idle.never": "Nooit",
  "settings.signInBox.idleSaved": "Time-out bij inactiviteit opgeslagen",
  "settings.signInBox.idleFailed":
    "De time-out bij inactiviteit kon niet worden opgeslagen",
  "settings.signInBox.signedOut": "{device} is uitgelogd",
  "settings.signInBox.signOutFailed": "Die sessie kon niet worden uitgelogd",
  "settings.signInBox.title": "Jouw inlog",
  "settings.signInBox.description":
    "Passkeys werken met Touch ID, Windows Hello en telefoons",
  "settings.signInBox.passkeys": "Passkeys",
  "settings.signInBox.noPasskeys": "Nog geen passkeys",
  "settings.signInBox.needPublicUrl":
    "Stel GONZO_PUBLIC_URL in om passkeys te gebruiken",
  "settings.signInBox.removePasskey": "Passkey {name} verwijderen",
  "settings.signInBox.addPasskey": "Passkey toevoegen",
  "settings.signInBox.password": "Wachtwoord",
  "settings.signInBox.passwordHint": "{changed}; alleen nodig zonder passkey",
  "settings.signInBox.change": "Wijzigen",
  "settings.signInBox.twoFactor": "Tweestapscode",
  "settings.signInBox.twoFactorHint":
    "Wordt gevraagd na een wachtwoord, nooit na een passkey",
  "settings.signInBox.twoFactor.aria": "Tweestapsverificatie",
  "settings.signInBox.idleLabel": "Inactieve sessies uitloggen na",
  "settings.signInBox.idle.aria": "Time-out bij inactiviteit",
  "settings.signInBox.activeSessions": "Actieve sessies",
  "settings.signInBox.thisSession": "Deze sessie",
  "settings.signInBox.current": "Huidig",
  "settings.signInBox.signOutAria": "{device} uitloggen",
  "settings.signInBox.signOut": "Uitloggen",
  "settings.signInBox.passkeyAdded": "De passkey {name} is toegevoegd",
  "settings.signInBox.passkeyRemoved": "De passkey {name} is verwijderd",
  "settings.signInBox.passwordChanged": "Je wachtwoord is gewijzigd",
  "settings.signInBox.twoFactorOff": "Tweestapsverificatie staat uit",
  "settings.users.scope.full.label": "Volledige toegang",
  "settings.users.scope.full.can":
    "Volledig: toevoegen, wachtrij, geschiedenis, verwijderen",
  "settings.users.scope.addOnly.label": "Alleen toevoegen",
  "settings.users.scope.addOnly.can": "Alleen toevoegen",
  "settings.users.scope.readOnly.label": "Alleen lezen",
  "settings.users.scope.readOnly.can": "Alleen lezen",
  "settings.users.scope.ownJobs.label": "Eigen taken toevoegen en lezen",
  "settings.users.scope.ownJobs.can": "Alleen toevoegen en lezen",
  "settings.users.scope.metrics.label": "Alleen metrics (Prometheus)",
  "settings.users.scope.metrics.can": "Leest alleen /metrics",
  "settings.users.scope.mcp.label": "MCP (alleen lezen)",
  "settings.users.scope.mcp.can": "Leest alleen via de MCP-server",
  "settings.users.scope.stream.label": "Alleen media afspelen",
  "settings.users.scope.stream.can":
    "Speelt de mediabestanden van taken af, niets anders",
  "settings.users.scope.widget.label": "Dashboardwidget",
  "settings.users.scope.widget.can":
    "Leest het widgetoverzicht en de wachtrij- en geschiedenislijsten, niets anders",
  "settings.users.ago.never": "nooit",
  "settings.users.ago.now": "zojuist",
  "settings.users.ago.minutes": "{n} min geleden",
  "settings.users.ago.yesterday": "gisteren",
  "settings.users.ago.days": "{n} d geleden",
  "settings.users.signIn.tokenOnly": "Alleen token",
  "settings.users.signIn.passkey":
    "Passkey · {count, plural, one {# apparaat} other {# apparaten}}",
  "settings.users.signIn.passwordTotp": "Wachtwoord + TOTP",
  "settings.users.signIn.password": "Wachtwoord",
  "settings.users.changed.never": "Nooit gewijzigd",
  "settings.users.changed.today": "Vandaag gewijzigd",
  "settings.users.changed.days":
    "{count, plural, one {# dag} other {# dagen}} geleden gewijzigd",
  "settings.signInDialogs.currentPassword": "Huidig wachtwoord",
  "settings.signInDialogs.twoFactorCode": "Tweestapscode",
  "settings.signInDialogs.addPasskey.title": "Een passkey toevoegen",
  "settings.signInDialogs.addPasskey.description":
    "Je apparaat vraagt om Touch ID, Windows Hello, een pincode of een beveiligingssleutel.",
  "settings.signInDialogs.createPasskey": "Passkey aanmaken",
  "settings.signInDialogs.name": "Naam",
  "settings.signInDialogs.name.placeholder": "MacBook Pro",
  "settings.signInDialogs.name.hint":
    "Zodat je je passkeys uit elkaar kunt houden. Optioneel.",
  "settings.signInDialogs.removePasskey.title":
    "De passkey {name} verwijderen?",
  "settings.signInDialogs.removePasskey.description":
    "Voer je wachtwoord in ter bevestiging. Je kunt er daarna niet meer mee inloggen.",
  "settings.signInDialogs.removePasskey": "Passkey verwijderen",
  "settings.signInDialogs.password.tooShort":
    "Het nieuwe wachtwoord moet minstens 8 tekens lang zijn",
  "settings.signInDialogs.password.mismatch":
    "De nieuwe wachtwoorden komen niet overeen",
  "settings.signInDialogs.changePassword": "Wachtwoord wijzigen",
  "settings.signInDialogs.newPassword": "Nieuw wachtwoord",
  "settings.signInDialogs.confirmPassword": "Nieuw wachtwoord bevestigen",
  "settings.signInDialogs.codesCopied": "Herstelcodes gekopieerd",
  "settings.signInDialogs.codesCopyFailed":
    "De herstelcodes konden niet worden gekopieerd",
  "settings.signInDialogs.recovery.title": "Bewaar je herstelcodes",
  "settings.signInDialogs.recovery.description":
    "Met elke code kun je één keer inloggen als je je authenticator kwijtraakt. Ze worden alleen nu getoond.",
  "settings.signInDialogs.recovery.copy": "Codes kopiëren",
  "settings.signInDialogs.recovery.saved": "Ik heb ze bewaard",
  "settings.signInDialogs.recovery.aria": "Herstelcodes",
  "settings.signInDialogs.enrol.title": "Tweestapsverificatie inschakelen",
  "settings.signInDialogs.enrol.description":
    "Voeg dit account toe aan een authenticator-app en voer dan de code in die de app toont.",
  "settings.signInDialogs.enrol.confirm": "Code bevestigen",
  "settings.signInDialogs.enrol.start": "Starten",
  "settings.signInDialogs.enrol.secret": "Geheime sleutel",
  "settings.signInDialogs.enrol.secret.hint":
    "Typ hem over in je authenticator-app als je de link hieronder niet kunt openen.",
  "settings.signInDialogs.enrol.link": "Instellink (otpauth)",
  "settings.signInDialogs.enrol.appCode": "Code uit de app",
  "settings.signInDialogs.enrol.note":
    "Na een wachtwoord vraagt het inloggen om een code van 6 cijfers. Bij een passkey nooit.",
  "settings.signInDialogs.disable.title": "Tweestapsverificatie uitschakelen?",
  "settings.signInDialogs.disable.description":
    "Voer je wachtwoord in ter bevestiging. Je herstelcodes werken dan niet meer.",
  "settings.signInDialogs.disable.button": "Uitschakelen",
  "settings.signInDialogs.password": "Wachtwoord",
  "settings.usersBox.signIn.password": "Wachtwoord",
  "settings.usersBox.signIn.token":
    "Alleen token: een link voor een wanddisplay",
  "settings.usersBox.role.admin": "Beheerder: mag alles wijzigen",
  "settings.usersBox.role.viewer": "Kijker: mag alleen bekijken",
  "settings.usersBox.enterUsername": "Voer een gebruikersnaam in",
  "settings.usersBox.passwordTooShort":
    "Het wachtwoord moet minstens 8 tekens lang zijn",
  "settings.usersBox.invite.title": "Gebruiker uitnodigen",
  "settings.usersBox.invite.descriptionToken":
    "Een kijker die inlogt met een link in plaats van een wachtwoord: bedoeld voor een wanddisplay. Je krijgt de link één keer te zien, nadat je hem hebt aangemaakt.",
  "settings.usersBox.invite.descriptionPassword":
    "Ze loggen in met dit wachtwoord en kunnen daarna een eigen passkey toevoegen.",
  "settings.usersBox.invite.createKiosk": "Kiosk aanmaken",
  "settings.usersBox.invite.createUser": "Gebruiker aanmaken",
  "settings.usersBox.username": "Gebruikersnaam",
  "settings.usersBox.email": "E-mailadres",
  "settings.usersBox.email.optional": "Optioneel",
  "settings.usersBox.signInField": "Inloggen",
  "settings.usersBox.role": "Rol",
  "settings.usersBox.role.tokenHint":
    "Een account met alleen een token is altijd een kijker",
  "settings.usersBox.initialPassword": "Startwachtwoord",
  "settings.usersBox.updated": "{name} is bijgewerkt",
  "settings.usersBox.edit.title": "{name} bewerken",
  "settings.usersBox.resetPassword": "Wachtwoord opnieuw instellen",
  "settings.usersBox.resetPassword.hint":
    "Laat leeg om het huidige wachtwoord te houden. Al hun sessies worden beëindigd.",
  "settings.usersBox.resetTotp": "Tweestapsverificatie resetten",
  "settings.usersBox.resetTotp.hint":
    "Verwijdert de authenticator en de herstelcodes; ze kunnen zich opnieuw aanmelden.",
  "settings.usersBox.deleted": "{name} is verwijderd",
  "settings.usersBox.title": "Gebruikers",
  "settings.usersBox.sub":
    "Kijkers zien alles en wijzigen niets: niet pauzeren, toevoegen of verwijderen",
  "settings.usersBox.inviteButton": "Gebruiker uitnodigen",
  "settings.usersBox.what": "de gebruikers",
  "settings.usersBox.col.user": "Gebruiker",
  "settings.usersBox.col.role": "Rol",
  "settings.usersBox.col.signIn": "Inloggen",
  "settings.usersBox.col.lastActive": "Laatst actief",
  "settings.usersBox.col.actions": "Acties",
  "settings.usersBox.badge.admin": "Beheerder",
  "settings.usersBox.badge.viewer": "Kijker",
  "settings.usersBox.revoked": " · ingetrokken",
  "settings.usersBox.now": "zojuist",
  "settings.usersBox.editAria": "{name} bewerken",
  "settings.usersBox.moreAria": "Meer voor {name}",
  "settings.usersBox.rotateToken": "Token vernieuwen",
  "settings.usersBox.revokeToken": "Token intrekken",
  "settings.usersBox.deleteUser": "Gebruiker verwijderen",
  "settings.usersBox.invited": "{name} is uitgenodigd",
  "settings.usersBox.delete.title": "{name} verwijderen?",
  "settings.usersBox.delete.body":
    "Ze kunnen niet meer inloggen en hun sessies en passkeys stoppen meteen.",
  "settings.storageSection.check.checking": "Controleren",
  "settings.storageSection.check.missing": "Ontbreekt",
  "settings.storageSection.check.notFolder": "Geen map",
  "settings.storageSection.check.notWritable": "Niet schrijfbaar",
  "settings.storageSection.check.writable": "Schrijfbaar",
  "settings.storageSection.hint.free": "{size} vrij",
  "settings.storageSection.hint.sameAsComplete": "dezelfde schijf als voltooid",
  "settings.storageSection.hint.differentFromComplete":
    "andere schijf dan voltooid",
  "settings.storageSection.hint.sameAsIncomplete":
    "dezelfde schijf als onvolledig",
  "settings.storageSection.hint.differentFromIncomplete":
    "andere schijf dan onvolledig",
  "settings.storageSection.thresholdRule":
    "Voer een percentage in zoals 8% of een grootte zoals 20 GB, of Uit.",
  "settings.storageSection.factorRule":
    "Voer een factor van 1 tot 10 in, bijvoorbeeld 1,1.",
  "settings.storageSection.saved": "Opslaginstellingen opgeslagen",
  "settings.storageSection.savedWithNote": "Opgeslagen, met een opmerking",
  "settings.storageSection.what": "de opslaginstellingen",
  "settings.storageSection.sameDisk":
    "Zelfde schijf: voltooide taken worden op hun plaats gezet",
  "settings.storageSection.differentDisk":
    "Andere schijf: voltooide taken worden gekopieerd, gecontroleerd en daarna gepubliceerd",
  "settings.storageSection.runningKeep":
    "Lopende taken houden {dirs} tot ze klaar zijn",
  "settings.storageSection.belowMinimum":
    "Onder het minimum: lopende downloads wachten op ruimte.",
  "settings.storageSection.lastScanFound":
    " De laatste scan vond {count, plural, one {# item} other {# items}}, {size}.",
  "settings.storageSection.lastScanNothing": " De laatste scan vond niets.",
  "settings.storageSection.title": "Opslag",
  "settings.storageSection.description":
    "Elke map wordt bij het opslaan gecontroleerd op rechten en vrije ruimte",
  "settings.storageSection.save.aria": "Opslag opslaan",
  "settings.storageSection.incomplete": "Map voor onvolledige downloads",
  "settings.storageSection.incomplete.hint":
    "Gedeeltelijke downloads en herstelwerk",
  "settings.storageSection.complete": "Map voor voltooide downloads",
  "settings.storageSection.complete.hint": "Voltooide downloads",
  "settings.storageSection.pause": "Toevoer pauzeren onder",
  "settings.storageSection.pause.hint":
    "Voor de map met onvolledige downloads; taken wachten in plaats van te mislukken",
  "settings.storageSection.pause.aria": "Pauzedrempel",
  "settings.storageSection.reserve": "Reserve voor uitpakken",
  "settings.storageSection.reserve.hint":
    "Geschat op basis van archiefgroottes; onbekende groottes tellen als {factor}×",
  "settings.storageSection.reserve.aria": "Reserve voor uitpakken",
  "settings.storageSection.orphans": "Verweesde bestanden opruimen",
  "settings.storageSection.orphans.hint":
    "Bestanden die bij geen enkele taak horen, wekelijks gecontroleerd; getoond vóór verwijdering",
  "settings.storageSection.orphans.auto":
    "Verwijder wat de scan vindt zonder te vragen",
  "settings.storageSection.unimported":
    "Waarschuw voor uitvoer die niemand importeert",
  "settings.storageSection.unimported.hint":
    "Minuten dat een voltooide download in zijn map mag blijven voordat hij als Niet geïmporteerd wordt gemarkeerd en je een melding krijgt; 0 is uit. Alleen downloads die een andere app heeft toegevoegd tellen mee.",
  "settings.storageSection.unimported.aria":
    "Minuten voordat uitvoer als niet geïmporteerd telt",
  "settings.storageSection.unimported.rule":
    "Gebruik een geheel aantal minuten van 0 tot 43200",
  "settings.storageSection.unimported.total":
    "{count, plural, one {# download} other {# downloads}} ({size}) niet geïmporteerd.",
  "settings.storageSection.unimported.show": "Toon in Geschiedenis",
  "settings.storageSection.owner": "Bestandseigendom",
  "settings.storageSection.owner.hint":
    "Eigenaar en modus van gepubliceerde bestanden",
  "settings.storageSection.owner.cannotChange":
    "De eigenaar kan niet door dit proces worden gewijzigd; alleen de modus wordt toegepast.",
  "settings.storageSection.owner.aria": "Bestandseigenaar",
  "settings.storageSection.mode.aria": "Bestandsmodus",
  "settings.storageSettings.off": "Uit",
  "settings.storageSettings.offWord": "uit",
  "settings.watchSection.lastScan.never": "Nog niet gescand",
  "settings.watchSection.lastScan.added":
    "{added, plural, one {# bestand} other {# bestanden}} toegevoegd om {time}",
  "settings.watchSection.lastScan.addedRejected":
    "{added, plural, one {# bestand} other {# bestanden}} toegevoegd om {time}, {failed, plural, one {# bestand} other {# bestanden}} geweigerd",
  "settings.watchSection.what": "de bewaakte map",
  "settings.watchSection.intervalRule": "Voer hele seconden in van 1 tot 3600.",
  "settings.watchSection.saved": "Bewaakte map opgeslagen",
  "settings.watchSection.turnedOff": "Bewaakte map uitgezet",
  "settings.watchSection.scan.added":
    "{count, plural, one {# bestand} other {# bestanden}} toegevoegd",
  "settings.watchSection.scan.failed":
    "{count, plural, one {# bestand kon} other {# bestanden konden}} niet worden toegevoegd.",
  "settings.watchSection.scan.error": "Het scannen is mislukt",
  "settings.watchSection.title": "Bewaakte map",
  "settings.watchSection.description":
    "Uit deze map worden NZB-bestanden (ook gezipte of gecomprimeerde), torrentbestanden, .magnet-bestanden, Metalinks en linkbestanden (.url of .txt, één adres per regel) gehaald: ze worden toegevoegd en daarna naar processed/ verplaatst. Een bestand dat niet kan worden toegevoegd, gaat met de reden naar failed/. Andere bestanden blijven staan",
  "settings.watchSection.save.aria": "Bewaakte map opslaan",
  "settings.watchSection.fromConfig":
    "De map komt uit de containerconfiguratie totdat je hier een map opslaat",
  "settings.watchSection.folder": "Map",
  "settings.watchSection.folder.hint":
    "Wordt elke {seconds} s gescand. Laat leeg om bewaken uit te zetten",
  "settings.watchSection.folder.aria": "Bewaakte map",
  "settings.watchSection.interval": "Scaninterval",
  "settings.watchSection.interval.hint": "Seconden tussen scans, 1 tot 3600",
  "settings.watchSection.interval.aria": "Scaninterval in seconden",
  "settings.watchSection.sub": "Categorie uit submap",
  "settings.watchSection.sub.hint":
    "/watch/tv/x.torrent komt in de categorie tv",
  "settings.watchSection.lastScan": "Laatste scan",
  "settings.watchSection.scanNow": "Nu scannen",
  "settings.timeZoneField.currentTime": "Actuele tijd",
  "settings.timeZoneField.label": "Tijdzone",
  "settings.timeZoneField.choices": "Keuzes voor {label}",
  "settings.timeZoneField.none": "Geen tijdzone gevonden",
  "settings.tokens.scope.read.label": "Lezen",
  "settings.tokens.scope.read.can": "Alleen lezen",
  "settings.tokens.scope.write.label": "Lezen en bedienen",
  "settings.tokens.scope.write.can": "Taken lezen, toevoegen en beheren",
  "settings.tokens.scope.admin.label": "Alles wat ik kan",
  "settings.tokens.scope.admin.can": "Alles wat jij kunt",
  "settings.tokens.scope.stream.label": "Media afspelen",
  "settings.tokens.scope.stream.can":
    "Speelt de mediabestanden van taken af, niets anders",
  "settings.tokens.expiry.never": "Nooit",
  "settings.tokens.expiry.30": "Over 30 dagen",
  "settings.tokens.expiry.90": "Over 90 dagen",
  "settings.tokens.expiry.365": "Over een jaar",
  "settings.unpackingPolicy.enc.fail": "De taak laten mislukken",
  "settings.unpackingPolicy.enc.pause": "Pauzeren en mij vragen",
  "settings.unpackingPolicy.enc.continue":
    "Doorgaan, het archief ongewijzigd publiceren",
  "settings.unpackingPolicy.dup.refuse":
    "Een exacte kopie weigeren, een vergelijkbare release toevoegen",
  "settings.unpackingPolicy.dup.allow": "Toevoegen met een notitie",
  "settings.unpackingPolicy.dup.pause": "Gepauzeerd toevoegen en mij vragen",
  "settings.unpackingPolicy.dup.fail": "Toevoegen als mislukt",
  "settings.unpackingPolicy.dup.backup": "Bewaren als reserve",
  "settings.unpackingPolicy.mode.off": "Uit",
  "settings.unpackingPolicy.mode.block": "De genoemde extensies blokkeren",
  "settings.unpackingPolicy.mode.allow":
    "Alleen de genoemde extensies toestaan",
  "settings.unpackingPolicy.what": "de uitpakinstellingen",
  "settings.unpackingPolicy.revealFailed": "De lijst kon niet worden getoond",
  "settings.unpackingPolicy.attemptsRule": "Voer een getal van 1 tot 100 in.",
  "settings.unpackingPolicy.saved.passwords":
    "Wachtwoordinstellingen opgeslagen",
  "settings.unpackingPolicy.saved.duplicates":
    "Afhandeling van duplicaten opgeslagen",
  "settings.unpackingPolicy.saved.unwanted":
    "Instellingen voor ongewenste bestanden opgeslagen",
  "settings.unpackingPolicy.save.aria": "{what} opslaan",
  "settings.unpackingPolicy.section.passwords":
    "instellingen voor versleutelde archieven",
  "settings.unpackingPolicy.section.unwanted":
    "instellingen voor ongewenste bestanden",
  "settings.unpackingPolicy.section.duplicates": "afhandeling van duplicaten",
  "settings.unpackingPolicy.enc.title": "Versleutelde archieven",
  "settings.unpackingPolicy.enc.description":
    "Wachtwoorden van de taak en daarna uit je lijst worden in volgorde geprobeerd; het wachtwoord dat werkt, wordt bij de taak bewaard",
  "settings.unpackingPolicy.list": "Wachtwoordenlijst",
  "settings.unpackingPolicy.list.none":
    "Geen wachtwoorden opgeslagen. Eén per regel; opgeslagen als geheim en versleuteld in back-ups",
  "settings.unpackingPolicy.list.count":
    "{count, plural, one {# wachtwoord} other {# wachtwoorden}} opgeslagen als geheim en versleuteld in back-ups; het tonen van de lijst wordt vastgelegd in het auditlogboek",
  "settings.unpackingPolicy.list.show": "Tonen en bewerken",
  "settings.unpackingPolicy.list.label": "Wachtwoorden, één per regel",
  "settings.unpackingPolicy.list.aria": "Wachtwoorden",
  "settings.unpackingPolicy.tries": "Geprobeerde wachtwoorden per archief",
  "settings.unpackingPolicy.tries.hint":
    "Stopt na dit aantal uit je lijst en de geabonneerde lijsten samen, die er allemaal aan meetellen; het eigen wachtwoord van de taak telt niet mee",
  "settings.passwordSources.what": "de bronnen voor wachtwoordenlijsten",
  "settings.passwordSources.title": "Bronnen voor wachtwoordenlijsten",
  "settings.passwordSources.sub":
    "Lijsten met archiefwachtwoorden die Gonzo voor je ophaalt en na je eigen lijst probeert. Platte tekst, één wachtwoord per regel, # voor opmerkingen, tot {entries} wachtwoorden. Ze tellen mee voor de geprobeerde wachtwoorden per archief",
  "settings.passwordSources.viewer":
    "Alleen beheerders kunnen de bronnen voor wachtwoordenlijsten zien of wijzigen.",
  "settings.passwordSources.empty":
    "Geen bronnen. Gonzo levert geen lijst mee; voeg een https-adres of een bestand in de configuratiemap toe",
  "settings.passwordSources.add": "Bron toevoegen",
  "settings.passwordSources.refreshAll": "Alles vernieuwen",
  "settings.passwordSources.refreshedAll": "Wachtwoordenlijsten vernieuwd",
  "settings.passwordSources.refreshedAll.body":
    "{refreshed, plural, one {# bron} other {# bronnen}} vernieuwd, {failed} mislukt, {added, plural, one {# nieuw wachtwoord} other {# nieuwe wachtwoorden}}",
  "settings.passwordSources.refreshAllFailed":
    "De wachtwoordenlijsten konden niet worden vernieuwd",
  "settings.passwordSources.col.source": "Bron",
  "settings.passwordSources.col.interval": "Vernieuwen",
  "settings.passwordSources.col.passwords": "Wachtwoorden",
  "settings.passwordSources.col.lastFetch": "Laatst opgehaald",
  "settings.passwordSources.col.on": "Aan",
  "settings.passwordSources.col.actions": "Acties",
  "settings.passwordSources.kind": "Soort bron",
  "settings.passwordSources.kind.url": "Webadres",
  "settings.passwordSources.kind.file": "Bestand in de configuratiemap",
  "settings.passwordSources.kind.urlShort": "https",
  "settings.passwordSources.kind.fileShort": "bestand",
  "settings.passwordSources.interval": "Vernieuwen",
  "settings.passwordSources.interval.hourly": "Elk uur",
  "settings.passwordSources.interval.6h": "Elke 6 uur",
  "settings.passwordSources.interval.daily": "Dagelijks",
  "settings.passwordSources.interval.weekly": "Wekelijks",
  "settings.passwordSources.entries":
    "{count, plural, one {# wachtwoord} other {# wachtwoorden}}",
  "settings.passwordSources.never": "Nog niet opgehaald",
  "settings.passwordSources.failed": "Mislukt",
  "settings.passwordSources.enable.aria": "{name} gebruiken",
  "settings.passwordSources.refreshNow.aria": "{name} nu vernieuwen",
  "settings.passwordSources.edit.aria": "{name} bewerken",
  "settings.passwordSources.refreshed": "{name} vernieuwd",
  "settings.passwordSources.refreshFailed": "{name} is niet vernieuwd",
  "settings.passwordSources.changeFailed": "{name} kon niet worden gewijzigd",
  "settings.passwordSources.retry":
    "Mislukte taken opnieuw proberen als een vernieuwing wachtwoorden toevoegt",
  "settings.passwordSources.retry.hint":
    "Standaard uit. Na een vernieuwing die wachtwoorden toevoegde, worden taken die de afgelopen 7 dagen mislukten omdat een archief een wachtwoord nodig had en die hun bestanden nog hebben, één keer opnieuw geprobeerd",
  "settings.passwordSources.addTitle":
    "Een bron voor wachtwoordenlijsten toevoegen",
  "settings.passwordSources.editTitle": "{name} bewerken",
  "settings.passwordSources.name.placeholder": "Mijn wachtwoordenlijst",
  "settings.passwordSources.address": "Adres",
  "settings.passwordSources.address.hint":
    "Alleen https. De query-string wordt als geheim bewaard en nooit gelogd",
  "settings.passwordSources.address.hintStored":
    "Het opgeslagen adres is verborgen. Voer het volledige adres met query-string in om het te wijzigen",
  "settings.passwordSources.headerName": "Naam van de header",
  "settings.passwordSources.headerName.hint":
    "Optioneel, bijvoorbeeld Authorization of X-Token",
  "settings.passwordSources.headerValue": "Waarde van de header",
  "settings.passwordSources.headerValue.hint":
    "Opgeslagen als geheim en versleuteld in back-ups. Maskeren hier is geen versleuteling",
  "settings.passwordSources.headerValue.hintStored":
    "Er is een waarde opgeslagen. Typ een nieuwe om die te vervangen",
  "settings.passwordSources.file": "Bestand",
  "settings.passwordSources.file.hint":
    "Relatief aan de configuratiemap ({dir}), of een absoluut pad erbinnen. Bladeren kiest een map; voeg de bestandsnaam toe",
  "settings.passwordSources.added": "Bron toegevoegd",
  "settings.passwordSources.saved": "Bron opgeslagen",
  "settings.passwordSources.deleted": "{name} verwijderd",
  "settings.passwordSources.deleteConfirm":
    "Verwijderen en de wachtwoorden vergeten",
  "settings.passwordSources.saveFailed": "De bron kon niet worden opgeslagen",
  "settings.unpackingPolicy.enc.when":
    "Als geen enkel wachtwoord een archief opent",
  "settings.unpackingPolicy.enc.when.hint":
    "Categorieën kunnen een eigen keuze maken in het deel Opslag en categorieën. Mislukte taken krijgen de reden encrypted_no_password",
  "settings.unpackingPolicy.enc.aria": "Actie bij versleuteld archief",
  "settings.unpackingPolicy.unw.title": "Ongewenste bestanden",
  "settings.unpackingPolicy.unw.description":
    "Gecontroleerd op de bestandsnamen van een NZB wanneer de taak wordt toegevoegd, en nogmaals op alles wat uit de archieven wordt uitgepakt",
  "settings.unpackingPolicy.unw.list": "Extensielijst",
  "settings.unpackingPolicy.unw.list.hint":
    "Blokkeren weigert bestanden met een genoemde extensie; toestaan weigert elk bestand zonder",
  "settings.unpackingPolicy.unw.mode.aria": "Modus voor ongewenste extensies",
  "settings.unpackingPolicy.unw.extensions": "Extensies",
  "settings.unpackingPolicy.unw.extensions.hint":
    "Zonder punt, hoofdletters maken niet uit; * en ? zijn jokertekens, zoals exe, scr of r??. Herstelbestanden worden nooit gecontroleerd",
  "settings.unpackingPolicy.unw.extensions.placeholder": "exe, *.scr, r??",
  "settings.unpackingPolicy.unw.when": "Als een bestand ongewenst is",
  "settings.unpackingPolicy.unw.when.off":
    "Heeft geen effect zolang de lijst uit staat",
  "settings.unpackingPolicy.unw.when.on":
    "De reden staat bij de taak. Een gepauzeerde taak hervatten accepteert het bestand",
  "settings.unpackingPolicy.unw.action.aria": "Actie bij ongewenst bestand",
  "settings.unpackingPolicy.dup.title": "Duplicaten",
  "settings.unpackingPolicy.dup.description":
    "Een taak is een duplicaat van een niet-mislukte of niet-geannuleerde taak als het dezelfde download is (dezelfde NZB, dezelfde torrent op info-hash of hetzelfde web- of extern adres) of dezelfde naam en grootte heeft en, tenzij geweigerd, als het dezelfde film (titel en jaar) of aflevering (serie, seizoen en aflevering, of uitzenddatum) is. Een PROPER of REPACK komt één keer door",
  "settings.unpackingPolicy.dup.when": "Als een taak een duplicaat is",
  "settings.unpackingPolicy.dup.when.hint":
    "Categorieën kunnen een eigen keuze maken in het deel Opslag en categorieën. De reden en het origineel staan bij de taak. Een reserve start wanneer het origineel mislukt. Apps die taken toevoegen via de SABnzbd API krijgen dezelfde behandeling",
  "settings.unpackingPolicy.dup.aria": "Actie bij duplicaat",
  "settings.qr.tooLong": "De tekst is te lang voor een QR-code ({max} bytes).",
  "settings.webhooks.event.jobAdded": "Taak toegevoegd",
  "settings.webhooks.event.jobCompleted": "Taak voltooid",
  "settings.webhooks.event.jobFailed": "Taak mislukt",
  "settings.webhooks.event.jobNotImported": "Uitvoer niet geïmporteerd",
  "settings.webhooks.event.jobHeld": "Taak vastgehouden",
  "settings.webhooks.event.diskLow": "Schijfruimte laag",
  "settings.webhooks.event.serverDown": "Server onbereikbaar",
  "settings.webhooks.event.quotaLow": "Serverquotum",
  "settings.webhooks.event.queueFinished": "Wachtrij klaar",
  "settings.webhooks.event.queuePaused": "Wachtrij gepauzeerd",
  "settings.webhooks.event.queueResumed": "Wachtrij hervat",
  "settings.webhooks.event.updateAvailable": "Update beschikbaar",
  "settings.webhooks.event.backupUploadFailed": "Uploaden van back-up mislukt",
  "settings.webhooks.noEvents": "Geen gebeurtenissen",
  "settings.webhooks.notAHeader":
    '"{line}" is geen header; schrijf het als Naam: waarde.',
  "settings.webhooks.quietRule": "Gebruik 24-uurstijden, zoals 23:00–07:00.",
  "settings.webhooks.device.browser": "Browser",
  "settings.webhooks.device.on": "{browser} op {os}",
  "settings.thirdParty.group.mediaServers": "Mediaservers",
  "settings.thirdParty.group.arr": "*arr-apps",
  "settings.thirdParty.group.homeAutomation": "Domotica",
  "settings.thirdParty.group.custom": "Aangepast",
  "settings.thirdParty.trigger.test": "Test",
  "settings.mqtt.summary":
    "Publiceert de status naar een MQTT-broker, met Home Assistant-discovery, en neemt commando's voor pauzeren, hervatten en de snelheidslimiet aan",
  "settings.mqtt.does": "Publiceert de status, neemt commando's aan",
  "settings.mqtt.connectedAt": "Verbonden {at}",
  "settings.mqtt.lostAt": "Niet verbonden {at}",
  "settings.mqtt.editor.hint":
    "Gonzo houdt één verbinding met de broker open en publiceert de status op het ingestelde interval, en direct bij een wissel tussen downloaden, gepauzeerd en inactief. Commando's komen binnen op de commandotopics onder het basistopic; de geschiedenis toont elk commando.",
  "settings.mqtt.test.hint":
    "Verbindt met de broker onder een eigen client-ID en publiceert niets.",
  "settings.mqtt.trigger.connection": "Verbinding",
  "settings.mqtt.trigger.command": "Commando",
  "settings.mqtt.action.connected": "Verbonden",
  "settings.mqtt.action.disconnected": "Niet verbonden",
  "settings.mqtt.action.pause": "Pauzeren (knop)",
  "settings.mqtt.action.resume": "Hervatten (knop)",
  "settings.mqtt.action.downloads": "Downloadschakelaar",
  "settings.mqtt.action.limit": "Snelheidslimiet (KiB/s)",
  "settings.mqtt.action.limitPercent": "Snelheidslimiet (aandeel van de lijn)",
  "settings.mqtt.field.url.label": "Brokeradres",
  "settings.mqtt.field.url.help":
    "Het schema is mqtt, mqtts (TLS), ws of wss. De poort is standaard 1883 voor mqtt, 8883 voor mqtts, 80 voor ws en 443 voor wss.",
  "settings.mqtt.field.username.label": "Gebruikersnaam",
  "settings.mqtt.field.password.label": "Wachtwoord",
  "settings.mqtt.field.password.help":
    "Verzegeld opgeslagen; het wordt nooit meer getoond.",
  "settings.mqtt.field.clientId.label": "Client-ID",
  "settings.mqtt.field.clientId.help": "Moet uniek zijn op de broker.",
  "settings.mqtt.field.baseTopic.label": "Basistopic",
  "settings.mqtt.field.baseTopic.help":
    "De status gaat naar <base>/state, commando's naar <base>/command/..., beschikbaarheid naar <base>/availability.",
  "settings.mqtt.field.discovery.label": "Discovery-berichten",
  "settings.mqtt.field.discovery.help":
    "Publiceert bewaarde entiteitsconfiguraties, in het MQTT-discoveryformaat, zodat een domoticasysteem de sensoren, de schakelaar en de snelheidslimiet zelf vindt.",
  "settings.mqtt.field.discoveryPrefix.label": "Discovery-prefix",
  "settings.mqtt.field.discoveryPrefix.help":
    "De discovery-prefix van je domoticasysteem.",
  "settings.mqtt.field.qos.label": "QoS",
  "settings.mqtt.field.retain.label": "Statusberichten bewaren",
  "settings.mqtt.field.retain.help":
    "Houdt de laatste status op de broker, zodat een nieuwe abonnee die direct ziet.",
  "settings.mqtt.field.interval.label": "Publiceer elke",
  "settings.mqtt.field.interval.help":
    "De status wordt ook direct gepubliceerd bij een wissel tussen downloaden, gepauzeerd en inactief.",
  "settings.mqtt.field.tlsVerify.label": "TLS-certificaatcontrole",
  "settings.mqtt.field.tlsVerify.help": "Geldt voor mqtts:// en wss://.",
  "settings.mqtt.field.tlsCaFile.label": "CA-certificaatbestand",
  "settings.mqtt.field.tlsCaFile.help":
    "Alleen voor een broker waarvan een eigen autoriteit het certificaat tekende: een PEM-bestand met het certificaat van die autoriteit.",
  "settings.mqtt.option.yes": "Ja",
  "settings.mqtt.option.no": "Nee",
  "settings.mqtt.option.qos0": "0, hooguit één keer",
  "settings.mqtt.option.qos1": "1, minstens één keer",
  "settings.mqtt.option.qos2": "2, precies één keer",
  "settings.mqtt.option.interval5": "5 seconden",
  "settings.mqtt.option.interval10": "10 seconden",
  "settings.mqtt.option.interval30": "30 seconden",
  "settings.mqtt.option.interval60": "60 seconden",
  "settings.mqtt.option.verify": "Controleer het certificaat en de hostnaam",
  "settings.mqtt.option.insecure": "Niet controleren (niet aanbevolen)",
  "settings.thirdParty.noTriggers": "Geen triggers",
  "settings.thirdParty.rule": "{action} bij {trigger}",
  "settings.thirdPartyCard.never": "Nooit",
  "settings.thirdPartyCard.error": "fout",
  "settings.thirdPartyCard.retrying": "{code} · opnieuw proberen {at}",
  "settings.thirdPartyCard.failed": "{code} · mislukt {at}",
  "settings.thirdPartyCard.add.title": "Een integratie toevoegen",
  "settings.thirdPartyCard.add.description":
    "Kies de app waarmee Gonzo moet praten.",
  "settings.thirdPartyCard.toggleFailed": "{name} kon niet worden gewijzigd",
  "settings.thirdPartyCard.test.reachable": "{name} is bereikbaar",
  "settings.thirdPartyCard.test.reachableInfo": "{name} is bereikbaar: {info}",
  "settings.thirdPartyCard.test.sent": "Testgebeurtenis naar {name} gestuurd",
  "settings.thirdPartyCard.test.body":
    "{ms} ms. Je vindt het in de uitvoergeschiedenis.",
  "settings.thirdPartyCard.test.failed": "Test van {name} mislukt",
  "settings.thirdPartyCard.test.noAnswer": "Geen antwoord.",
  "settings.thirdPartyCard.test.error": "{name} kon niet worden getest",
  "settings.thirdPartyCard.what": "de integraties",
  "settings.thirdPartyCard.title": "Integraties van derden",
  "settings.thirdPartyCard.sub":
    "Koppel de apps rond Gonzo: Gonzo laat ze weten wanneer een download klaar is, of roept een willekeurige URL aan. Gonzo roept hun API aan; het voert nooit code uit.",
  "settings.thirdPartyCard.add": "Integratie toevoegen",
  "settings.thirdPartyCard.empty":
    "Nog geen integraties. Voeg Sonarr, Plex, Jellyfin, Home Assistant of een eigen webhook toe zodat een app reageert wanneer een taak klaar is.",
  "settings.thirdPartyCard.caption": "Integraties",
  "settings.thirdPartyCard.col.name": "Naam",
  "settings.thirdPartyCard.col.does": "Wat het doet",
  "settings.thirdPartyCard.col.last": "Laatste uitvoering",
  "settings.thirdPartyCard.col.on": "Aan",
  "settings.thirdPartyCard.col.actions": "Acties",
  "settings.thirdPartyCard.enableAria": "{name} inschakelen",
  "settings.thirdPartyCard.testAria": "{name} testen",
  "settings.thirdPartyCard.editAria": "{name} bewerken",
  "settings.thirdPartyRuns.queued":
    "In de wachtrij gezet om opnieuw uit te voeren.",
  "settings.thirdPartyRuns.connectionTest": "Verbindingstest",
  "settings.thirdPartyRuns.title": "Bezorggeschiedenis",
  "settings.thirdPartyRuns.description":
    "Elke uitvoering van een actie, één regel per poging, nieuwste eerst",
  "settings.thirdPartyRuns.footerNote":
    "Adressen tonen alleen de host en het pad; tokens, queryparameters en geheimen worden nooit bewaard.",
  "settings.thirdPartyRuns.filter.integration": "Integratie",
  "settings.thirdPartyRuns.filter.allIntegrations": "Alle integraties",
  "settings.thirdPartyRuns.filter.trigger": "Trigger",
  "settings.thirdPartyRuns.filter.allTriggers": "Alle triggers",
  "settings.thirdPartyRuns.filter.result": "Resultaat",
  "settings.thirdPartyRuns.filter.allResults": "Alle resultaten",
  "settings.thirdPartyRuns.empty.filtered":
    "Geen uitvoering komt overeen met deze filters.",
  "settings.thirdPartyRuns.empty.none": "Er is nog geen integratie uitgevoerd.",
  "settings.thirdPartyRuns.caption": "Uitvoeringen van integraties",
  "settings.thirdPartyRuns.col.when": "Wanneer",
  "settings.thirdPartyRuns.col.app": "App",
  "settings.thirdPartyRuns.col.trigger": "Trigger",
  "settings.thirdPartyRuns.col.action": "Actie",
  "settings.thirdPartyRuns.col.request": "Verzoek",
  "settings.thirdPartyRuns.col.result": "Resultaat",
  "settings.thirdPartyRuns.col.took": "Duur",
  "settings.thirdPartyRuns.col.attempt": "Poging",
  "settings.thirdPartyRuns.col.actions": "Acties",
  "settings.thirdPartyRuns.signed": "ondertekend",
  "settings.thirdPartyRuns.detailsAria": "Details van de uitvoering van {time}",
  "settings.thirdPartyRuns.details": "Details",
  "settings.thirdPartyRuns.rerunAria": "Opnieuw uitvoeren voor {name}",
  "settings.thirdPartyRuns.rerun": "Opnieuw uitvoeren",
  "settings.thirdPartyRuns.requestBody": "Inhoud van het verzoek",
  "settings.thirdPartyRuns.response": "Antwoord",
  "settings.thirdPartyRuns.none": "(geen)",
  "settings.thirdPartyRuns.loadMore": "Meer laden",
  "settings.keys.main.label": "Volledige API-sleutel",
  "settings.keys.main.what":
    "Volledige toegang: wachtrij, geschiedenis, toevoegen, verwijderen",
  "settings.keys.main.aria": "API-sleutel",
  "settings.keys.nzb.label": "NZB-sleutel",
  "settings.keys.nzb.what":
    "Alleen toevoegen; veilig voor indexers en browserextensies",
  "settings.keys.nzb.aria": "NZB-sleutel",
  "settings.keys.showFailed": "De sleutel {scope} kon niet worden getoond",
  "settings.keys.copied": "Sleutel gekopieerd",
  "settings.keys.copyFailed": "Kopiëren is niet gelukt",
  "settings.keys.copyFailed.body":
    "Toon de sleutel en kopieer hem met de hand.",
  "settings.keys.regenerated": "{label} is opnieuw aangemaakt",
  "settings.keys.regenerated.body":
    "Werk elke tool bij die de oude sleutel gebruikte.",
  "settings.keys.regenerateFailed":
    "De sleutel kon niet opnieuw worden aangemaakt",
  "settings.keys.regenerate.title": "{label} opnieuw aanmaken?",
  "settings.keys.regenerate.button": "Sleutel opnieuw aanmaken",
  "settings.keys.regenerate.body":
    "De huidige sleutel werkt meteen niet meer. Elke tool die hem gebruikt, moet de nieuwe sleutel krijgen.",
  "settings.keys.unknownLabel": "Sleutel {scope}",
  "settings.keys.reveal": "{name} tonen",
  "settings.keys.hide": "{name} verbergen",
  "settings.keys.copy": "{name} kopiëren",
  "settings.keys.regenerate": "{name} opnieuw aanmaken",
  "settings.thirdPartyEditor.secret.stored": "Geheim {name} opgeslagen",
  "settings.thirdPartyEditor.secret.stored.body":
    "Verwijs ernaar in een header als {ref}.",
  "settings.thirdPartyEditor.secret.deleteFailed":
    "{name} kon niet worden verwijderd",
  "settings.thirdPartyEditor.secret.legend": "Geheimen voor headers",
  "settings.thirdPartyEditor.secret.hint":
    "Verwijs in een header naar een geheim als {ref}. Waarden worden opgeslagen en nooit meer getoond.",
  "settings.thirdPartyEditor.secret.usedHere": "gebruikt door deze webhook",
  "settings.thirdPartyEditor.secret.usedBy":
    "gebruikt door {count, plural, one {# webhook} other {# webhooks}}",
  "settings.thirdPartyEditor.secret.unused": "niet gebruikt",
  "settings.thirdPartyEditor.secret.deleteAria": "Geheim {name} verwijderen",
  "settings.thirdPartyEditor.secret.name": "Naam van het geheim",
  "settings.thirdPartyEditor.secret.value": "Waarde van het geheim",
  "settings.thirdPartyEditor.secret.store": "Geheim opslaan",
  "settings.thirdPartyEditor.field.stored":
    "Opgeslagen. Typ een nieuwe waarde om hem te vervangen.",
  "settings.thirdPartyEditor.field.optional": "Optioneel.",
  "settings.thirdPartyEditor.title.add": "{app} toevoegen",
  "settings.thirdPartyEditor.title.edit": "{app} bewerken · {name}",
  "settings.thirdPartyEditor.added": "Integratie toegevoegd",
  "settings.thirdPartyEditor.saved": "Integratie opgeslagen",
  "settings.thirdPartyEditor.deleted": "{name} verwijderd",
  "settings.thirdPartyEditor.saveFailed":
    "De integratie kon niet worden opgeslagen",
  "settings.thirdPartyEditor.name": "Naam",
  "settings.thirdPartyEditor.method": "Methode",
  "settings.thirdPartyEditor.method.get":
    "Stuurt de velden van de inhoud als queryparameters mee",
  "settings.thirdPartyEditor.signing": "Ondertekeningsgeheim (HMAC-SHA256)",
  "settings.thirdPartyEditor.signing.hint":
    "Verstuurd als X-Gonzo-Signature: sha256=…",
  "settings.thirdPartyEditor.categories": "Alleen deze categorieën",
  "settings.thirdPartyEditor.categories.hint":
    "Laat leeg voor alle categorieën.",
  "settings.thirdPartyEditor.triggers": "Triggers",
  "settings.thirdPartyEditor.rules.legend": "Als dit gebeurt, doe dan dit",
  "settings.thirdPartyEditor.rules.none":
    "Geen triggers. Voeg er een toe zodat {app} iets doet.",
  "settings.thirdPartyEditor.rules.action": "Actie {n}",
  "settings.thirdPartyEditor.rules.trigger": "Trigger {n}",
  "settings.thirdPartyEditor.rules.remove": "Regel {n} verwijderen",
  "settings.thirdPartyEditor.rules.calls": "Roept aan",
  "settings.thirdPartyEditor.rules.add": "Een trigger toevoegen",
  "settings.thirdPartyEditor.headers": "Headers",
  "settings.thirdPartyEditor.headers.hint":
    "Eén per regel, Naam: waarde. Een waarde mag {ref} zijn.",
  "settings.thirdPartyEditor.payload": "Sjabloon voor de inhoud (optioneel)",
  "settings.thirdPartyEditor.payload.hint":
    "Laat leeg om de standaard-JSON hieronder te versturen.",
  "settings.thirdPartyEditor.payload.title": "inhoud · {event}",
  "settings.thirdPartyEditor.testConnection": "Verbinding testen",
  "settings.thirdPartyEditor.test.custom":
    "Verstuurt een voorbeeldgebeurtenis.",
  "settings.thirdPartyEditor.test.reads": "Leest {call}; wijzigt niets.",
  "settings.thirdPartyEditor.docs": "API-documentatie van {app}",
  "settings.thirdPartyEditor.result.connected": "Verbonden",
  "settings.thirdPartyEditor.result.connectedInfo": "Verbonden · {info}",
  "settings.thirdPartyEditor.result.sent": "Verstuurd",
  "settings.thirdPartyEditor.result.failed": "De test is mislukt",
  "settings.thirdPartyEditor.result.works":
    "Het adres en de inloggegevens werken.",
  "settings.thirdPartyEditor.result.eventSent":
    "Er is een testgebeurtenis verstuurd.",
  "settings.usersBox.role.user":
    "Gebruiker: voegt eigen downloads toe en beheert ze",
  "settings.usersBox.badge.user": "Gebruiker",
  "settings.usersBox.categories": "Categorieën die ze mogen gebruiken",
  "settings.usersBox.categories.hint":
    "Downloads gaan naar de map van hun categorie, dus jij bepaalt waar de bestanden van een gebruiker terechtkomen.",
  "settings.usersBox.categories.default": "Geen categorie (de standaard)",
  "settings.usersBox.categories.none":
    "Zonder vinkje kan deze gebruiker geen download toevoegen.",
  "settings.usersBox.categoriesCount":
    "{count, plural, =0 {Geen categorieën} one {# categorie} other {# categorieën}}",
  "settings.quota.title": "Downloadruimte",
  "settings.quota.sub":
    "Bytes die een gebruiker per dag, week of maand mag downloaden, geteld in {zone}. Een download die niet meer past blijft in de wachtrij en wordt vastgehouden met de reden; hij start als de ruimte vernieuwt of als je het vasthouden opheft. Het gewicht bepaalt het aandeel van een gebruiker in de beurten als de wachtrij per gebruiker gaat.",
  "settings.quota.what": "de downloadruimtes",
  "settings.quota.mine": "Jouw downloadruimte",
  "settings.quota.mineSub":
    "Wat je in deze periode hebt gedownload. Je downloads worden vastgehouden als de ruimte op is.",
  "settings.quota.mineFigures":
    "Prioriteitsgewicht {weight}, downloads tegelijk: {jobs}.",
  "settings.quota.daysAria":
    "Gedownloade bytes per dag over de laatste 30 dagen",
  "settings.quota.period": "Vernieuwt elke",
  "settings.quota.period.day": "Dag",
  "settings.quota.period.week": "Week",
  "settings.quota.period.month": "Maand",
  "settings.quota.per.day": "per dag",
  "settings.quota.per.week": "per week",
  "settings.quota.per.month": "per maand",
  "settings.quota.allowanceGb": "Ruimte (GB)",
  "settings.quota.jobsAtOnce": "Downloads tegelijk",
  "settings.quota.weight": "Prioriteitsgewicht (1 tot 100)",
  "settings.quota.none": "Geen",
  "settings.quota.noLimit": "Geen limiet",
  "settings.quota.noAllowance":
    "Geen ruimte ingesteld: downloaden is niet beperkt.",
  "settings.quota.usedOf": "{used} van {total} {per}",
  "settings.quota.renews": "Vernieuwt {when}.",
  "settings.quota.held": "Vastgehouden",
  "settings.quota.lifted": "Opgeheven",
  "settings.quota.badAllowance":
    "Vul de ruimte in als aantal gigabyte, of laat leeg voor geen.",
  "settings.quota.badJobs": "Vul een aantal downloads in van 0 tot 1000.",
  "settings.quota.badWeight": "Vul een gewicht in van 1 tot 100.",
  "settings.quota.saved": "Downloadruimte van {name} opgeslagen",
  "settings.quota.liftedToast":
    "Vasthouden van {name} opgeheven voor deze periode",
  "settings.quota.restoredToast": "Vasthouden van {name} hersteld",
  "settings.quota.groupFor": "Downloadruimte van {name}",
  "settings.quota.save": "{name} opslaan",
  "settings.quota.lift": "Vasthouden van {name} opheffen",
  "settings.quota.restore": "Vasthouden van {name} herstellen",
  "settings.quota.remove": "Limieten van {name} verwijderen",
  "settings.webhooks.event.debridPremium": "Debrid-premium loopt af",
  "settings.webhooks.event.seedingGoal": "Seeddoel bereikt",
  "settings.webhooks.event.killSwitch": "Torrent-killswitch",
  "settings.webhooks.event.sourceDown": "Bron uitgevallen of hersteld",
} satisfies Record<keyof typeof settingsC, string>;
