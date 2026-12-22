import type { dscp } from "../en/dscp.ts";

// Polish. Typed against the English keys: a key missing here fails tsc.
export const plDscp = {
  "dscp.title": "Znakowanie ruchu (DSCP)",
  "dscp.description":
    "Oznaczaj to, co wysyła gonzbd, wartością DSCP dla każdego rodzaju ruchu, aby router kolejkujący według klas mógł nadać pobieraniom niski priorytet bez dopasowywania portów ani adresów. Oznaczane są tylko pakiety wysyłane przez gonzbd; oznaczanie danych przychodzących wymaga routera (zobacz dokumentację).",
  "dscp.enable": "Oznaczaj ruch",
  "dscp.enable.hint":
    "Domyślnie wyłączone: gdy jest wyłączone, gonzbd nie ustawia opcji gniazda. Zmiana dotyczy nowych połączeń, bez restartu; otwarte połączenia zachowują wartość, z jaką zostały utworzone. Dla pobierań zalecane jest CS1 (niski priorytet).",
  "dscp.class.usenet": "Pobieranie z Usenet",
  "dscp.class.usenet.hint":
    "Każde połączenie z serwerem newsów, także z alternatywnymi punktami końcowymi. Przez proxy oznaczane jest tylko połączenie, które gonzbd otwiera do proxy.",
  "dscp.class.download": "Inne pobieranie wychodzące",
  "dscp.class.download.hint":
    "Pobieranie plików NZB według adresu, a w przyszłości także z innych źródeł.",
  "dscp.class.api": "Wywołania indeksatorów i integracji",
  "dscp.class.api.hint":
    "Wywołania do indeksatorów i integracji oraz webhooki.",
  "dscp.class.web": "Interfejs WWW i odpowiedzi API",
  "dscp.class.web.hint":
    "To, co gonzbd udostępnia przeglądarkom i aplikacjom korzystającym z jego API.",
  "dscp.value.none": "Nieoznaczane",
  "dscp.value.number": "Liczba (0 do 63)",
  "dscp.number.aria": "{class}: liczba DSCP od 0 do 63",
  "dscp.number.invalid": "Wpisz liczbę całkowitą od 0 do 63",
  "dscp.save": "Zapisz znakowanie ruchu",
  "dscp.saved": "Zapisano znakowanie ruchu",
  "dscp.footerNote": "Nowe połączenia używają zmiany od razu",
  "dscp.loadFailed": "Nie udało się załadować znakowania ruchu",
  "dscp.status.off": "Wyłączone",
  "dscp.status.pending": "Oczekiwanie na połączenie",
  "dscp.status.ok": "Oznaczone",
  "dscp.status.refused": "Odrzucone przez system",
  "dscp.refused.detail":
    "System zgłosił: {error}. gonzbd działa dalej, bez oznaczania.",
  "diagnostics.dscp.title": "Znakowanie ruchu (DSCP)",
  "diagnostics.dscp.sub":
    "Czy każdy rodzaj ruchu jest oznaczany i czy system przyjął oznaczenie.",
  "diagnostics.dscp.off":
    "Znakowanie jest wyłączone. Włącz je w Ustawieniach, w sekcji Sieć.",
  "diagnostics.dscp.value": "Wartość",
  "diagnostics.dscp.counts": "Oznaczone: {marked}, odrzucone: {refused}",
  "diagnostics.dscp.settings": "Ustawienia",
} satisfies Record<keyof typeof dscp, string>;
