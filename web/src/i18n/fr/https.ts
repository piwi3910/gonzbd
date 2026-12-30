import type { https } from "../en/https.ts";

// French. Typed against the English keys: a key missing here fails tsc.
export const frHttps = {
  "https.title": "Certificat HTTPS",
  "https.description":
    "Gonzo peut servir HTTPS lui-même avec un certificat gratuit de Let's Encrypt, pour une installation sans reverse proxy. Un reverse proxy reste l'installation habituelle : laissez cette option désactivée si vous en utilisez déjà un.",
  "https.enable": "Servir HTTPS avec un certificat",
  "https.enable.hint":
    "Désactivé par défaut. Tant qu'il est désactivé, Gonzo n'ouvre aucun port supplémentaire et ne contacte jamais d'autorité de certification.",
  "https.status": "Certificat",
  "https.state.off": "Désactivé",
  "https.state.pending": "En attente du certificat",
  "https.state.issuing": "Demande du certificat en cours",
  "https.state.ready": "Certificat en place",
  "https.state.failed": "Dernière tentative échouée",
  "https.nextAttempt": "Prochaine tentative : {when}",
  "https.cert.names": "Noms du certificat",
  "https.cert.issuer": "Émis par",
  "https.cert.expires": "Expire le",
  "https.domains": "Noms de domaine",
  "https.domains.hint":
    "Un par ligne. Un nom comme *.example.com (un joker) nécessite la preuve par DNS.",
  "https.email": "Adresse e-mail (facultatif)",
  "https.email.hint":
    "Où l'autorité de certification envoie les avis d'expiration.",
  "https.directory": "Autorité de certification",
  "https.directory.hint":
    "Essayez d'abord le staging : ses limites sont bien plus larges, mais les navigateurs ne font pas confiance à ses certificats.",
  "https.directory.production": "Let's Encrypt",
  "https.directory.staging": "Let's Encrypt staging (certificats de test)",
  "https.directory.custom": "Autre autorité : {url}",
  "https.listen": "Adresse HTTPS",
  "https.listen.hint":
    "Où Gonzo sert HTTPS, par exemple :8443. Redirigez le port public 443 vers cette adresse.",
  "https.challenge": "Preuve du domaine",
  "https.challenge.hint":
    "HTTP exige que le port public 80 atteigne Gonzo. DNS n'exige aucun port entrant et permet aussi les noms avec joker.",
  "https.challenge.http": "HTTP (port 80)",
  "https.challenge.dns": "DNS (aucun port entrant)",
  "https.challengeListen": "Adresse supplémentaire pour la preuve HTTP",
  "https.challengeListen.hint":
    "Facultatif, par exemple :80. Vide, seule l'adresse principale de Gonzo répond.",
  "https.dnsProvider": "Fournisseur DNS",
  "https.provider.none": "Choisir un fournisseur",
  "https.provider.cloudflare": "Cloudflare",
  "https.provider.rfc2136": "Serveur de noms RFC 2136",
  "https.dnsZone": "Zone DNS",
  "https.dnsZone.hint":
    "La zone qui contient les noms, comme example.com. Cloudflare la trouve si le champ est vide ; RFC 2136 en a besoin.",
  "https.dnsServer": "Serveur de noms",
  "https.dnsServer.hint":
    "Hôte ou hôte:port qui accepte les mises à jour ; port 53 par défaut.",
  "https.dnsKeyName": "Nom de la clé TSIG",
  "https.dnsKeyAlgorithm": "Algorithme TSIG",
  "https.dnsSecret.cloudflare": "Jeton d'API Cloudflare",
  "https.dnsSecret.rfc2136": "Secret TSIG (base64)",
  "https.dnsSecret.hint":
    "Un secret : il est stocké à part, jamais réaffiché et masqué dans les journaux. Laissez les points tels quels pour conserver celui qui est enregistré.",
  "https.save": "Enregistrer les paramètres HTTPS",
  "https.saved": "Paramètres HTTPS enregistrés",
  "https.footerNote": "Une modification s'applique sans redémarrage",
  "https.loadFailed": "Impossible de charger les paramètres HTTPS",
  "https.confirm.title": "Activer HTTPS ?",
  "https.confirm.body":
    "Gonzo demandera à l'autorité de certification un certificat pour les noms ci-dessus et le renouvellera avant son expiration. Les conditions d'utilisation de l'autorité s'appliquent.",
  "https.confirm.termsLink": "Lire les conditions d'utilisation",
  "https.confirm.customTerms":
    "Les conditions d'utilisation sont publiées par l'autorité derrière {url}.",
  "https.confirm.terms": "J'accepte les conditions d'utilisation",
  "https.confirm.staging":
    "Premier essai conseillé : Let's Encrypt limite les tentatives échouées auprès de l'autorité réelle. Utilisez le staging jusqu'à l'émission d'un certificat, puis passez à l'autorité réelle.",
  "https.confirm.useStaging": "Activer avec le staging",
  "https.confirm.turnOn": "Activer HTTPS",
  "https.problem.directory_unreachable":
    "L'autorité de certification est injoignable.",
  "https.problem.account_failed":
    "Le compte auprès de l'autorité de certification n'a pas pu être enregistré.",
  "https.problem.order_failed":
    "L'autorité de certification a refusé la demande de certificat.",
  "https.problem.challenge_failed":
    "L'autorité de certification n'a pas pu vérifier le domaine.",
  "https.problem.finalize_failed": "Le certificat n'a pas été émis.",
  "https.problem.store_failed":
    "Le certificat n'a pas pu être enregistré dans le dossier d'état.",
  "https.problem.rate_limited":
    "L'autorité de certification a demandé de réessayer plus tard.",
  "https.problem.no_solver": "Ce type de preuve n'est pas disponible.",
  "https.problem.dns_provider_failed":
    "Le fournisseur DNS {provider} a refusé la mise à jour (statut {status}) : {detail}",
  "https.problem.listen_failed":
    "Impossible d'écouter sur {address} : {detail}",
  "https.problem.unknown": "La tentative a échoué ({code}).",
  "https.err.terms_not_accepted":
    "Acceptez d'abord les conditions d'utilisation de l'autorité de certification.",
  "https.err.no_domain": "Indiquez au moins un domaine.",
  "https.err.too_many_domains": "Un certificat contient au plus 100 noms.",
  "https.err.invalid_domain":
    "Utilisez des noms d'hôte comme gonzo.example.com, ou *.example.com avec la preuve par DNS.",
  "https.err.invalid_email":
    "Utilisez une adresse simple comme admin@example.com.",
  "https.err.invalid_directory":
    "Utilisez production, staging ou l'adresse https d'un répertoire ACME.",
  "https.err.invalid_address": "Utilisez hôte:port ou :port.",
  "https.err.invalid_challenge": "Choisissez HTTP ou DNS.",
  "https.err.dns_provider_missing": "Choisissez le fournisseur DNS.",
  "https.err.invalid_dns_provider": "Choisissez Cloudflare ou RFC 2136.",
  "https.err.invalid_dns_zone": "Utilisez un nom de zone comme example.com.",
  "https.err.invalid_dns_server":
    "Utilisez un nom d'hôte ou une adresse, avec un port facultatif.",
  "https.err.invalid_dns_key_name": "Utilisez un nom DNS valide pour la clé.",
  "https.err.invalid_dns_key_algorithm":
    "Choisissez l'un des algorithmes proposés.",
  "https.err.invalid_dns_secret": "Un secret TSIG est du texte en base64.",
  "https.err.dns_secret_missing":
    "Saisissez les identifiants du fournisseur DNS.",
  "https.err.dns_server_missing": "Saisissez le serveur de noms.",
  "https.err.dns_key_name_missing": "Saisissez le nom de la clé TSIG.",
  "https.err.dns_zone_missing": "Saisissez la zone DNS.",
} satisfies Record<keyof typeof https, string>;
