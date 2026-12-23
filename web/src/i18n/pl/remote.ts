import type { remote } from "../en/remote.ts";

// Polish. Typed against the English keys: a key missing here fails tsc.
export const plRemote = {
  "settings.remoteSources.title": "Źródła zdalne",
  "settings.remoteSources.description":
    "Serwery, z których pliki i foldery są pobierane przez FTP, FTPS, SFTP, WebDAV lub S3. Ich dane logowania są tu pokazane zamaskowane, co nie jest szyfrowaniem, i są zapieczętowane w kopiach zapasowych.",
  "settings.remoteSources.add": "Dodaj źródło",
  "settings.remoteSources.empty": "Nie ma jeszcze żadnego źródła zdalnego.",
  "settings.remoteSources.what": "źródła zdalne",
  "settings.remoteSources.col.source": "Źródło",
  "settings.remoteSources.col.type": "Typ",
  "settings.remoteSources.col.actions": "Działania",
  "settings.remoteSources.edit": "Edytuj {name}",
  "settings.remoteSources.remove": "Usuń {name}",
  "settings.remoteSources.removeTitle": "Usunąć {name}?",
  "settings.remoteSources.removeBody":
    "Źródło zostanie zapomniane razem z tym, co zapamiętał jego obserwowany folder. Na serwerze nic nie jest ruszane. Pobierania, które go używają, kończą się błędem, dopóki nie zostanie dodane ponownie.",
  "settings.remoteSources.removeButton": "Usuń źródło",
  "settings.remoteSources.removed": "Usunięto źródło zdalne",
  "settings.remoteSources.couldNotRemove": "Nie udało się usunąć źródła",
  "settings.remoteSources.addTitle": "Dodaj źródło zdalne",
  "settings.remoteSources.editTitle": "Edytuj źródło zdalne · {name}",
  "settings.remoteSources.added": "Dodano źródło zdalne",
  "settings.remoteSources.saved": "Zapisano źródło zdalne",
  "settings.remoteSources.couldNotSave":
    "Nie udało się zapisać źródła zdalnego",
  "settings.remoteSources.err.name": "Nadaj źródłu nazwę.",
  "settings.remoteSources.root": "Folder początkowy",
  "settings.remoteSources.root.hint":
    "Ścieżki pobrań zaczynają się tutaj. Puste oznacza folder logowania.",
  "settings.remoteSources.prefix.hint":
    "Ścieżki pobrań zaczynają się pod tym prefiksem klucza.",
  "settings.remoteSources.parallel": "Transfery równoległe",
  "settings.remoteSources.parallel.hint":
    "Otwarte do tego serwera naraz, dla wszystkich pobrań (od 1 do 8).",
  "settings.remoteSources.parallel.error": "Wpisz liczbę całkowitą od 1 do 8.",
  "settings.remoteSources.watch.enable": "Obserwuj folder",
  "settings.remoteSources.watch.enable.hint":
    "Każdy nowy element w folderze staje się pobraniem. Element jest brany, gdy jego rozmiar i czas były takie same przy dwóch kolejnych sprawdzeniach, więc plik, który jest jeszcze zapisywany, zostaje w spokoju.",
  "settings.remoteSources.watch.path": "Folder do obserwowania",
  "settings.remoteSources.watch.path.hint":
    "Względem folderu początkowego. Puste oznacza sam folder początkowy.",
  "settings.remoteSources.watch.category": "Kategoria",
  "settings.remoteSources.watch.interval": "Sprawdzaj co (sekundy)",
  "settings.remoteSources.watch.interval.error":
    "Wpisz liczbę całkowitą od 10 do 86400.",
  "settings.remoteSources.watch.delete":
    "Usuń zdalną kopię po opublikowaniu pobrania",
  "settings.remoteSources.watch.delete.hint":
    "Domyślnie wyłączone. Usuwa tylko pliki tego pobrania na serwerze, dopiero po opublikowaniu wyniku i tylko dopóki są niezmienione. Foldery zostają na miejscu.",
  "settings.remoteSources.watch.error":
    "Ostatnie sprawdzenie nie powiodło się: {error}",
  "settings.remoteSources.step.list": "Wyświetl folder początkowy",
  "settings.remoteSources.step.watch": "Wyświetl obserwowany folder",
  "settings.remoteSources.works": "Źródło jest osiągalne.",
  "settings.remoteSources.limit.title": "Pobieranie plików zdalnych",
  "settings.remoteSources.limit.description":
    "Pliki ze źródeł zdalnych są pobierane kilkoma transferami naraz na źródło. Obowiązuje je także globalny limit prędkości.",
  "settings.remoteSources.limit.save": "Zapisz limit prędkości",
  "settings.remoteSources.limit.saved":
    "Zapisano limit prędkości plików zdalnych",
  "add.tabs.remote": "Zdalne",
  "add.remote.source": "Źródło zdalne",
  "add.remote.path": "Ścieżka",
  "add.remote.path.hint":
    "Plik lub folder, względem folderu początkowego źródła. Puste oznacza wszystko.",
  "add.remote.add": "Dodaj do listy",
  "add.remote.none":
    "Nie ma jeszcze żadnego źródła zdalnego. Dodaj je w Ustawieniach, Pobieranie, a potem wybierz tutaj.",
  "add.remote.loading": "Wczytywanie źródeł zdalnych…",
  "add.remote.loadFailed": "Nie udało się wczytać źródeł zdalnych",
  "add.remote.row": "{source}: {path}",
  "add.remote.all": "wszystko",
} satisfies Record<keyof typeof remote, string>;
