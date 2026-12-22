import type { pluginManager } from "../en/pluginManager.ts";

// French. Typed against the English keys: a key missing here fails tsc.
export const frPluginManager = {
  "settings.panes.plugins": "Plugins",
  "settings.pluginMgr.what": "les plugins",
  "settings.pluginMgr.title": "Plugins",
  "settings.pluginMgr.sub":
    "De petits programmes que gonzbd appelle à des moments précis de la vie d’une tâche. Un plugin ne fait rien tant que vous ne l’activez pas, puis seulement ce que vous avez approuvé.",
  "settings.pluginMgr.install": "Installer un plugin",
  "settings.pluginMgr.keys": "Clés de confiance",
  "settings.pluginMgr.rescan": "Réanalyser le dossier",
  "settings.pluginMgr.empty":
    "Aucun plugin pour l’instant. Installez-en un depuis un fichier, un catalogue ou l’adresse d’un plugin distant.",
  "settings.pluginMgr.col.plugin": "Plugin",
  "settings.pluginMgr.col.kind": "Type",
  "settings.pluginMgr.col.state": "État",
  "settings.pluginMgr.col.source": "Source",
  "settings.pluginMgr.col.on": "Actif",
  "settings.pluginMgr.col.actions": "Actions",
  "settings.pluginMgr.details.aria": "Détails de {name}",
  "settings.pluginMgr.enable.aria": "Activer {name}",
  "settings.pluginMgr.failed": "{name} n’a pas pu être modifié",
  "settings.pluginMgr.kind.js": "JavaScript",
  "settings.pluginMgr.kind.wasm": "WebAssembly",
  "settings.pluginMgr.kind.remote": "Distant",
  "settings.pluginMgr.state.enabled": "En cours",
  "settings.pluginMgr.state.disabled": "Désactivé",
  "settings.pluginMgr.state.unusable": "Inutilisable",
  "settings.pluginMgr.state.switchedOff": "Éteint",
  "settings.pluginMgr.state.needsApproval": "À approuver",
  "settings.pluginMgr.source.manual": "Ajouté à la main",
  "settings.pluginMgr.source.file": "Fichier",
  "settings.pluginMgr.source.catalogue": "Catalogue",
  "settings.pluginMgr.source.url": "Adresse",
  "settings.pluginMgr.sig.valid": "Signé par {signer}",
  "settings.pluginMgr.sig.validAnon": "Signé",
  "settings.pluginMgr.sig.unsigned": "Non signé",
  "settings.pluginMgr.sig.unknown_key": "Clé inconnue",
  "settings.pluginMgr.sig.manual": "Non vérifié",
  "settings.pluginMgr.cap.events": "Recevoir des événements",
  "settings.pluginMgr.cap.events.hint":
    "Est prévenu lorsque les points d’accroche auxquels il s’est abonné se produisent.",
  "settings.pluginMgr.cap.job.read": "Lire les tâches",
  "settings.pluginMgr.cap.job.read.hint":
    "Voit le nom, la catégorie, l’état, la priorité et la taille d’une tâche. Jamais son NZB, son mot de passe ni l’adresse complète d’où elle vient : seulement l’hôte d’où elle a été récupérée et les balises meta du NZB, sans mots de passe, s’il les demande.",
  "settings.pluginMgr.cap.job.write": "Modifier les tâches",
  "settings.pluginMgr.cap.job.write.hint":
    "Peut renommer une tâche, la déplacer vers une autre catégorie, changer sa priorité, la retenir ou la faire échouer.",
  "settings.pluginMgr.cap.http": "Joindre d’autres serveurs",
  "settings.pluginMgr.cap.http.hint":
    "Envoie des requêtes web aux hôtes listés ci-dessous, et à eux seuls. Il peut leur transmettre le nom et la catégorie d’une tâche.",
  "settings.pluginMgr.cap.kv": "Conserver ses propres données",
  "settings.pluginMgr.cap.kv.hint":
    "Un petit stockage à lui : 256 clés et 1 MiB au plus.",
  "settings.pluginMgr.cap.files":
    "Lister et supprimer des fichiers de la sortie d’une tâche",
  "settings.pluginMgr.cap.files.hint":
    "Juste avant la publication de la sortie d’une tâche, voit les fichiers qu’elle contient et peut en supprimer. Uniquement dans le dossier de sortie de cette tâche, jamais les fichiers téléchargés, et jamais rien en dehors.",
  "settings.pluginMgr.cap.log": "Écrire dans son journal",
  "settings.pluginMgr.cap.log.hint":
    "Lignes affichées sur sa page, 200 au plus.",
  "settings.pluginMgr.detail.about": "À propos de {name}",
  "settings.pluginMgr.detail.asks": "Ce qu’il peut faire",
  "settings.pluginMgr.detail.source": "D’où il vient",
  "settings.pluginMgr.detail.usage": "Utilisation des ressources",
  "settings.pluginMgr.detail.log": "Journal",
  "settings.pluginMgr.detail.noDescription": "Aucune description.",
  "settings.pluginMgr.detail.id": "Id",
  "settings.pluginMgr.detail.version": "Version",
  "settings.pluginMgr.detail.kind": "Type",
  "settings.pluginMgr.detail.entry": "Les événements vont à",
  "settings.pluginMgr.detail.limits": "Limites par appel",
  "settings.pluginMgr.detail.limits.value": "{ms} ms, {mb} MB",
  "settings.pluginMgr.detail.lastCall": "Dernier appel",
  "settings.pluginMgr.detail.never": "Jamais",
  "settings.pluginMgr.detail.reason": "Pourquoi il est désactivé",
  "settings.pluginMgr.detail.error": "Pourquoi il est inutilisable",
  "settings.pluginMgr.detail.lastError": "Dernier échec",
  "settings.pluginMgr.detail.key": "Identifiants",
  "settings.pluginMgr.detail.key.value": "Clé {prefix}…",
  "settings.pluginMgr.detail.noKey":
    "Aucun pour l’instant : ils sont créés à l’activation.",
  "settings.pluginMgr.detail.installedFrom":
    "Installé depuis {source}, version {version}",
  "settings.pluginMgr.detail.signature": "Signature",
  "settings.pluginMgr.detail.checksum": "SHA-256",
  "settings.pluginMgr.detail.handPlaced":
    "Ce plugin a été placé à la main dans le dossier des plugins. gonzbd n’a aucune trace de sa provenance et n’a pas vérifié de signature.",
  "settings.pluginMgr.detail.moreAsked":
    "Ses fichiers demandent désormais plus que ce que vous avez approuvé : {what}. Approuvez-le en activant le plugin.",
  "settings.pluginMgr.close": "Fermer",
  "settings.pluginMgr.stats.calls": "Appels",
  "settings.pluginMgr.stats.failures": "Échecs",
  "settings.pluginMgr.stats.time": "Temps passé",
  "settings.pluginMgr.stats.longest": "Appel le plus long",
  "settings.pluginMgr.stats.memory": "Mémoire, maximum",
  "settings.pluginMgr.stats.memoryRemote":
    "Non mesurée : il s’exécute dans son propre processus",
  "settings.pluginMgr.stats.storage": "Stockage",
  "settings.pluginMgr.stats.storage.value":
    "{total} ({kv} dans son stockage, {files} dans des fichiers)",
  "settings.pluginMgr.stats.ms": "{n} ms",
  "settings.pluginMgr.log.refresh": "Actualiser",
  "settings.pluginMgr.log.empty": "Rien n’a encore été journalisé.",
  "settings.pluginMgr.log.host": "gonzbd",
  "settings.pluginMgr.log.plugin": "plugin",
  "settings.pluginMgr.action.enable": "Activer",
  "settings.pluginMgr.action.disable": "Désactiver",
  "settings.pluginMgr.action.update": "Mettre à jour",
  "settings.pluginMgr.action.remove": "Retirer",
  "settings.pluginMgr.action.newKey": "Nouveaux identifiants",
  "settings.pluginMgr.enabled": "{name} est en cours d’exécution",
  "settings.pluginMgr.disabled": "{name} est désactivé",
  "settings.pluginMgr.removed": "{name} a été retiré",
  "settings.pluginMgr.installed": "{name} {version} a été installé",
  "settings.pluginMgr.installedNotEnabled":
    "{name} a été installé mais n’a pas pu être activé : {why}",
  "settings.pluginMgr.upToDate": "{name} est à jour",
  "settings.pluginMgr.updateFailed": "{name} n’a pas pu être mis à jour",
  "settings.pluginMgr.remove.title": "Retirer {name} ?",
  "settings.pluginMgr.remove.body":
    "Cela supprime les fichiers du plugin et tout ce que gonzbd a conservé pour lui : ses données, son état et ses identifiants. Il n’y a pas de retour en arrière. Les tâches ne sont pas touchées.",
  "settings.pluginMgr.remove.confirm": "Retirer le plugin et ses données",
  "settings.pluginMgr.install.title": "Installer un plugin",
  "settings.pluginMgr.install.sub":
    "Rien n’est encore installé : vous voyez d’abord ce que le plugin demande.",
  "settings.pluginMgr.install.tab.file": "Depuis un fichier",
  "settings.pluginMgr.install.tab.catalogue": "Depuis un catalogue",
  "settings.pluginMgr.install.tab.url": "Plugin distant",
  "settings.pluginMgr.install.file": "Paquet du plugin",
  "settings.pluginMgr.install.file.hint":
    "Un fichier .zip ou .tar.gz de 32 MiB au plus.",
  "settings.pluginMgr.install.sigFile": "Fichier de signature (facultatif)",
  "settings.pluginMgr.install.sigFile.hint":
    "Le fichier .sig du paquet, si son auteur vous en a fourni un.",
  "settings.pluginMgr.install.chooseFile": "Choisissez d’abord un paquet.",
  "settings.pluginMgr.install.check": "Vérifier le paquet",
  "settings.pluginMgr.install.checking": "Vérification…",
  "settings.pluginMgr.install.catalogueUrl": "Adresse du catalogue",
  "settings.pluginMgr.install.catalogueUrl.hint":
    "L’adresse d’un catalogue JSON de plugins.",
  "settings.pluginMgr.install.load": "Charger le catalogue",
  "settings.pluginMgr.install.catalogue.empty":
    "Le catalogue ne liste aucun plugin.",
  "settings.pluginMgr.install.catalogue.signed": "Signé",
  "settings.pluginMgr.install.catalogue.unsigned": "Non signé",
  "settings.pluginMgr.install.catalogue.installed": "Installé : {version}",
  "settings.pluginMgr.install.catalogue.update": "Mettre à jour vers {version}",
  "settings.pluginMgr.install.catalogue.pick": "Installer {version}",
  "settings.pluginMgr.install.catalogue.aria": "Plugins du catalogue",
  "settings.pluginMgr.install.url": "Adresse du manifeste",
  "settings.pluginMgr.install.url.hint":
    "Un plugin distant s’exécute sur une autre machine ; voici l’adresse de son gonzbd-plugin.json. Il ne peut pas être signé.",
  "settings.pluginMgr.install.fetch": "Lire le manifeste",
  "settings.pluginMgr.install.needUrl": "Saisissez d’abord une adresse.",
  "settings.pluginMgr.approve.title.install": "Installer {name} {version} ?",
  "settings.pluginMgr.approve.title.update":
    "Mettre à jour {name} de {from} vers {version} ?",
  "settings.pluginMgr.approve.title.enable": "Activer {name} ?",
  "settings.pluginMgr.approve.asks": "Il demande",
  "settings.pluginMgr.approve.new": "Nouveau",
  "settings.pluginMgr.approve.newIntro":
    "Cette version demande plus que ce que vous aviez approuvé : {what}.",
  "settings.pluginMgr.approve.nothing": "Il ne demande aucune capacité.",
  "settings.pluginMgr.approve.hosts": "Il peut joindre ces hôtes",
  "settings.pluginMgr.approve.hooks": "Il est prévenu de",
  "settings.pluginMgr.approve.ui": "Il ajoute à l’interface",
  "settings.pluginMgr.approve.entry": "Les événements sont envoyés à {entry}.",
  "settings.pluginMgr.approve.check": "J’approuve ce que ce plugin demande.",
  "settings.pluginMgr.approve.checkMore":
    "J’approuve ce que cette version demande, y compris les nouveaux éléments.",
  "settings.pluginMgr.approve.enableAfter": "L’activer après l’installation",
  "settings.pluginMgr.approve.confirmInstall": "Installer",
  "settings.pluginMgr.approve.confirmUpdate": "Mettre à jour",
  "settings.pluginMgr.approve.confirmEnable": "Activer",
  "settings.pluginMgr.approve.wasRunning":
    "Il est en cours d’exécution et conserve ses données. Si la nouvelle version ne démarre pas, l’ancienne est remise en place.",
  "settings.pluginMgr.sigBox.valid":
    "La signature est valide : ce paquet a été signé par {signer} (clé {id}) et n’a pas été modifié.",
  "settings.pluginMgr.sigBox.unsigned.title": "Ce paquet n’est pas signé",
  "settings.pluginMgr.sigBox.unsigned":
    "gonzbd ne peut pas savoir qui l’a créé ni s’il a été modifié en chemin. Ne l’installez que si vous faites confiance à sa provenance.",
  "settings.pluginMgr.sigBox.unknown.title":
    "Signé avec une clé à laquelle vous ne faites pas confiance",
  "settings.pluginMgr.sigBox.unknown":
    "Le paquet porte une signature de la clé {id}, qui n’est ni la clé du développeur de gonzbd ni une clé que vous avez ajoutée. gonzbd ne peut pas la vérifier. Ajoutez la clé dans Clés de confiance pour la vérifier la prochaine fois.",
  "settings.pluginMgr.sigBox.accept":
    "Je comprends et je veux l’installer sans signature vérifiée.",
  "settings.pluginMgr.sigBox.remote":
    "Un plugin distant s’exécute sur une autre machine et n’est pas signé. Il reçoit les événements auxquels vous l’abonnez, et la clé d’API qu’il obtient n’atteint que ce que ses capacités autorisent.",
  "settings.pluginMgr.creds.title": "Identifiants de {name}",
  "settings.pluginMgr.creds.body":
    "Copiez-les maintenant : ils ne sont affichés qu’une fois. Seul un hash de la clé est conservé ; le secret de signature sert à vérifier les événements que gonzbd envoie.",
  "settings.pluginMgr.creds.key": "Clé d’API",
  "settings.pluginMgr.creds.secret": "Secret de signature",
  "settings.pluginMgr.keys.title": "Clés de confiance",
  "settings.pluginMgr.keys.sub":
    "Les signatures des plugins sont vérifiées avec ces clés publiques. La clé officielle fait partie de gonzbd ; ajoutez la clé d’un auteur de confiance pour vérifier aussi ses plugins.",
  "settings.pluginMgr.keys.firstParty": "Officielle",
  "settings.pluginMgr.keys.id": "Clé {id}",
  "settings.pluginMgr.keys.add": "Ajouter une clé",
  "settings.pluginMgr.keys.public": "Clé publique",
  "settings.pluginMgr.keys.public.hint":
    "Le texte base64 de la clé publique de 32 octets, tel qu’affiché par `gonzbd plugin keygen`.",
  "settings.pluginMgr.keys.label": "Libellé",
  "settings.pluginMgr.keys.label.placeholder": "À qui elle appartient",
  "settings.pluginMgr.keys.added": "La clé a été ajoutée",
  "settings.pluginMgr.keys.removed": "La clé a été retirée",
  "settings.pluginMgr.keys.remove.aria": "Ne plus faire confiance à {label}",
  "settings.pluginMgr.keys.noLabel": "Clé sans nom",
} satisfies Record<keyof typeof pluginManager, string>;
