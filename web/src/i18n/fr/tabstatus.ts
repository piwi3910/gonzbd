import type { tabstatus } from "../en/tabstatus.ts";

// French. Typed against the English keys: a key missing here fails tsc.
export const frTabstatus = {
  "tabstatus.queued": "{count} en attente",
  "tabstatus.paused": "En pause",
  "tabstatus.section.title": "Onglet du navigateur et icône de l'application",
  "tabstatus.section.description":
    "Ce que gonzbd affiche lorsque cette page est en arrière-plan",
  "tabstatus.pref":
    "Afficher l'état des téléchargements dans l'onglet du navigateur et l'icône de l'application",
  "tabstatus.pref.hint":
    "La vitesse, le nombre de tâches et la progression dans le titre de l'onglet, un anneau de progression sur l'icône de l'onglet et, pour l'application installée, le nombre de tâches sur son icône de la barre des tâches ou du Dock. Conservé dans ce navigateur pour votre compte",
} satisfies Record<keyof typeof tabstatus, string>;
