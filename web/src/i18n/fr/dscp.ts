import type { dscp } from "../en/dscp.ts";

// French. Typed against the English keys: a key missing here fails tsc.
export const frDscp = {
  "dscp.title": "Marquage du trafic (DSCP)",
  "dscp.description":
    "Marquez ce que gonzbd envoie avec une valeur DSCP par type de trafic, afin qu'un routeur qui met en file d'attente par classe puisse donner une faible priorité aux téléchargements sans filtrer par ports ni adresses. Seuls les paquets envoyés par gonzbd sont marqués ; marquer les données entrantes relève du routeur (voir la documentation).",
  "dscp.enable": "Marquer le trafic",
  "dscp.enable.hint":
    "Désactivé par défaut : tant qu'il l'est, gonzbd ne définit aucune option de socket. Une modification s'applique aux nouvelles connexions, sans redémarrage ; les connexions ouvertes gardent la valeur avec laquelle elles ont été créées. CS1 (faible priorité) est suggéré pour les téléchargements.",
  "dscp.class.usenet": "Téléchargements Usenet",
  "dscp.class.usenet.hint":
    "Toutes les connexions aux serveurs de news, points de terminaison alternatifs compris. Via un proxy, seule la connexion que gonzbd ouvre vers le proxy est marquée.",
  "dscp.class.download": "Autres téléchargements sortants",
  "dscp.class.download.hint":
    "Récupération de fichiers NZB par adresse, puis des autres sources de téléchargement.",
  "dscp.class.api": "Appels aux indexeurs et intégrations",
  "dscp.class.api.hint":
    "Appels aux indexeurs et aux intégrations, et webhooks.",
  "dscp.class.web": "Interface web et réponses de l'API",
  "dscp.class.web.hint":
    "Ce que gonzbd sert aux navigateurs et aux applications qui utilisent son API.",
  "dscp.value.none": "Non marqué",
  "dscp.value.number": "Nombre (0 à 63)",
  "dscp.number.aria": "{class} : numéro DSCP de 0 à 63",
  "dscp.number.invalid": "Saisissez un nombre entier de 0 à 63",
  "dscp.save": "Enregistrer le marquage du trafic",
  "dscp.saved": "Marquage du trafic enregistré",
  "dscp.footerNote":
    "Les nouvelles connexions appliquent une modification immédiatement",
  "dscp.loadFailed": "Impossible de charger le marquage du trafic",
  "dscp.status.off": "Désactivé",
  "dscp.status.pending": "En attente d'une connexion",
  "dscp.status.ok": "Marqué",
  "dscp.status.refused": "Refusé par le système",
  "dscp.refused.detail":
    "Le système a répondu : {error}. gonzbd continue de fonctionner, sans marquage.",
  "diagnostics.dscp.title": "Marquage du trafic (DSCP)",
  "diagnostics.dscp.sub":
    "Si chaque type de trafic est marqué, et si le système a accepté le marquage.",
  "diagnostics.dscp.off":
    "Le marquage est désactivé. Activez-le dans Paramètres, Réseau.",
  "diagnostics.dscp.value": "Valeur",
  "diagnostics.dscp.counts": "{marked} marqués, {refused} refusés",
  "diagnostics.dscp.settings": "Paramètres",
} satisfies Record<keyof typeof dscp, string>;
