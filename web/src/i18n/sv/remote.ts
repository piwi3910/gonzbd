import type { remote } from "../en/remote.ts";

// Swedish. Typed against the English keys: a key missing here fails tsc.
export const svRemote = {
  "settings.remoteSources.title": "Fjärrkällor",
  "settings.remoteSources.description":
    "Servrar som filer och mappar hämtas från via FTP, FTPS, SFTP, WebDAV eller S3. Deras inloggningsuppgifter visas maskerade här, vilket inte är kryptering, och förseglas i säkerhetskopior.",
  "settings.remoteSources.add": "Lägg till källa",
  "settings.remoteSources.empty": "Ingen fjärrkälla ännu.",
  "settings.remoteSources.what": "fjärrkällorna",
  "settings.remoteSources.col.source": "Källa",
  "settings.remoteSources.col.type": "Typ",
  "settings.remoteSources.col.actions": "Åtgärder",
  "settings.remoteSources.edit": "Redigera {name}",
  "settings.remoteSources.remove": "Ta bort {name}",
  "settings.remoteSources.removeTitle": "Ta bort {name}?",
  "settings.remoteSources.removeBody":
    "Källan glöms, tillsammans med det som dess bevakade mapp mindes. Inget på servern rörs. Hämtningar som använder den misslyckas tills den läggs till igen.",
  "settings.remoteSources.removeButton": "Ta bort källa",
  "settings.remoteSources.removed": "Fjärrkälla borttagen",
  "settings.remoteSources.couldNotRemove": "Källan kunde inte tas bort",
  "settings.remoteSources.addTitle": "Lägg till fjärrkälla",
  "settings.remoteSources.editTitle": "Redigera fjärrkälla · {name}",
  "settings.remoteSources.added": "Fjärrkälla tillagd",
  "settings.remoteSources.saved": "Fjärrkälla sparad",
  "settings.remoteSources.couldNotSave": "Fjärrkällan kunde inte sparas",
  "settings.remoteSources.err.name": "Ge källan ett namn.",
  "settings.remoteSources.root": "Startmapp",
  "settings.remoteSources.root.hint":
    "Sökvägar för hämtningar börjar här. Tomt är inloggningsmappen.",
  "settings.remoteSources.prefix.hint":
    "Sökvägar för hämtningar börjar under detta nyckelprefix.",
  "settings.remoteSources.parallel": "Parallella överföringar",
  "settings.remoteSources.parallel.hint":
    "Öppna mot den här servern samtidigt, över alla hämtningar (1 till 8).",
  "settings.remoteSources.parallel.error": "Ange ett heltal från 1 till 8.",
  "settings.remoteSources.watch.enable": "Bevaka en mapp",
  "settings.remoteSources.watch.enable.hint":
    "Varje nytt objekt i mappen blir en hämtning. Ett objekt tas när dess storlek och tid var desamma vid två kontroller i rad, så en fil som fortfarande skrivs lämnas ifred.",
  "settings.remoteSources.watch.path": "Mapp att bevaka",
  "settings.remoteSources.watch.path.hint":
    "Relativ till startmappen. Tomt är själva startmappen.",
  "settings.remoteSources.watch.category": "Kategori",
  "settings.remoteSources.watch.interval": "Kontrollera var (sekunder)",
  "settings.remoteSources.watch.interval.error":
    "Ange ett heltal från 10 till 86400.",
  "settings.remoteSources.watch.delete":
    "Ta bort fjärrkopian när hämtningen har publicerats",
  "settings.remoteSources.watch.delete.hint":
    "Av som standard. Det tar bara bort den hämtningens filer på servern, först när resultatet har publicerats och bara så länge de är oförändrade. Mappar lämnas kvar.",
  "settings.remoteSources.watch.error":
    "Den senaste kontrollen misslyckades: {error}",
  "settings.remoteSources.step.list": "Lista startmappen",
  "settings.remoteSources.step.watch": "Lista den bevakade mappen",
  "settings.remoteSources.works": "Källan går att nå.",
  "settings.remoteSources.limit.title": "Hämtning av fjärrfiler",
  "settings.remoteSources.limit.description":
    "Filer från fjärrkällor hämtas med flera överföringar samtidigt per källa. Den globala hastighetsgränsen gäller även dem.",
  "settings.remoteSources.limit.save": "Spara hastighetsgräns",
  "settings.remoteSources.limit.saved": "Hastighetsgräns för fjärrfiler sparad",
  "add.tabs.remote": "Fjärr",
  "add.remote.source": "Fjärrkälla",
  "add.remote.path": "Sökväg",
  "add.remote.path.hint":
    "En fil eller en mapp, relativ till källans startmapp. Tomt är allt.",
  "add.remote.add": "Lägg till i listan",
  "add.remote.none":
    "Ingen fjärrkälla ännu. Lägg till en i Inställningar, Nedladdningar och välj den här.",
  "add.remote.loading": "Läser in fjärrkällorna…",
  "add.remote.loadFailed": "Fjärrkällorna kunde inte läsas in",
  "add.remote.row": "{source}: {path}",
  "add.remote.all": "allt",
} satisfies Record<keyof typeof remote, string>;
