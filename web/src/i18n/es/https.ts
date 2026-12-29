import type { https } from "../en/https.ts";

// Spanish. Typed against the English keys: a key missing here fails tsc.
export const esHttps = {
  "https.title": "Certificado HTTPS",
  "https.description":
    "Gonzo puede servir HTTPS por sí mismo con un certificado gratuito de Let's Encrypt, para una instalación sin proxy inverso. Un proxy inverso sigue siendo la instalación habitual: déjelo desactivado si ya usa uno.",
  "https.enable": "Servir HTTPS con un certificado",
  "https.enable.hint":
    "Desactivado por defecto. Mientras esté desactivado, Gonzo no abre ningún puerto adicional ni contacta nunca con una autoridad de certificación.",
  "https.status": "Certificado",
  "https.state.off": "Desactivado",
  "https.state.pending": "Esperando el certificado",
  "https.state.issuing": "Solicitando el certificado",
  "https.state.ready": "Certificado instalado",
  "https.state.failed": "El último intento falló",
  "https.nextAttempt": "Próximo intento: {when}",
  "https.cert.names": "Nombres del certificado",
  "https.cert.issuer": "Emitido por",
  "https.cert.expires": "Caduca el",
  "https.domains": "Nombres de dominio",
  "https.domains.hint":
    "Uno por línea. Un nombre como *.example.com (un comodín) requiere la prueba por DNS.",
  "https.email": "Correo electrónico (opcional)",
  "https.email.hint":
    "Adónde envía la autoridad de certificación los avisos de caducidad.",
  "https.directory": "Autoridad de certificación",
  "https.directory.hint":
    "Pruebe primero con staging: tiene límites mucho más holgados, pero los navegadores no confían en sus certificados.",
  "https.directory.production": "Let's Encrypt",
  "https.directory.staging": "Let's Encrypt staging (certificados de prueba)",
  "https.directory.custom": "Otra autoridad: {url}",
  "https.listen": "Dirección HTTPS",
  "https.listen.hint":
    "Dónde sirve Gonzo HTTPS, por ejemplo :8443. Redirija el puerto público 443 a ella.",
  "https.challenge": "Prueba del dominio",
  "https.challenge.hint":
    "HTTP requiere que el puerto público 80 llegue a Gonzo. DNS no necesita ningún puerto de entrada y también permite nombres con comodín.",
  "https.challenge.http": "HTTP (puerto 80)",
  "https.challenge.dns": "DNS (sin puerto de entrada)",
  "https.challengeListen": "Dirección adicional para la prueba HTTP",
  "https.challengeListen.hint":
    "Opcional, por ejemplo :80. Vacía, solo responde la dirección principal de Gonzo.",
  "https.dnsProvider": "Proveedor de DNS",
  "https.provider.none": "Elija un proveedor",
  "https.provider.cloudflare": "Cloudflare",
  "https.provider.rfc2136": "Servidor de nombres RFC 2136",
  "https.dnsZone": "Zona DNS",
  "https.dnsZone.hint":
    "La zona que contiene los nombres, como example.com. Cloudflare la encuentra si está vacía; RFC 2136 la necesita.",
  "https.dnsServer": "Servidor de nombres",
  "https.dnsServer.hint":
    "Host o host:puerto que acepta actualizaciones; puerto 53 por defecto.",
  "https.dnsKeyName": "Nombre de la clave TSIG",
  "https.dnsKeyAlgorithm": "Algoritmo TSIG",
  "https.dnsSecret.cloudflare": "Token de API de Cloudflare",
  "https.dnsSecret.rfc2136": "Secreto TSIG (base64)",
  "https.dnsSecret.hint":
    "Un secreto: se guarda aparte, no se vuelve a mostrar y se oculta en los registros. Deje los puntos tal cual para conservar el guardado.",
  "https.save": "Guardar la configuración HTTPS",
  "https.saved": "Configuración HTTPS guardada",
  "https.footerNote": "Un cambio se aplica sin reiniciar",
  "https.loadFailed": "No se pudo cargar la configuración HTTPS",
  "https.confirm.title": "¿Activar HTTPS?",
  "https.confirm.body":
    "Gonzo pedirá a la autoridad de certificación un certificado para los nombres de arriba y lo renovará antes de que caduque. Se aplican las condiciones de servicio de la autoridad.",
  "https.confirm.termsLink": "Leer las condiciones de servicio",
  "https.confirm.customTerms":
    "Las condiciones de servicio las publica la autoridad que hay detrás de {url}.",
  "https.confirm.terms": "Acepto las condiciones de servicio",
  "https.confirm.staging":
    "Primer intento sugerido: Let's Encrypt limita los intentos fallidos en la autoridad real. Use staging hasta que se emita un certificado y luego cambie a la real.",
  "https.confirm.useStaging": "Activar con staging",
  "https.confirm.turnOn": "Activar HTTPS",
  "https.problem.directory_unreachable":
    "No se pudo contactar con la autoridad de certificación.",
  "https.problem.account_failed":
    "No se pudo registrar la cuenta en la autoridad de certificación.",
  "https.problem.order_failed":
    "La autoridad de certificación rechazó la solicitud de certificado.",
  "https.problem.challenge_failed":
    "La autoridad de certificación no pudo verificar el dominio.",
  "https.problem.finalize_failed": "No se emitió el certificado.",
  "https.problem.store_failed":
    "No se pudo guardar el certificado en la carpeta de estado.",
  "https.problem.rate_limited":
    "La autoridad de certificación pidió volver a intentarlo más tarde.",
  "https.problem.no_solver": "Este tipo de prueba no está disponible.",
  "https.problem.dns_provider_failed":
    "El proveedor de DNS {provider} rechazó la actualización (estado {status}): {detail}",
  "https.problem.listen_failed": "No se puede escuchar en {address}: {detail}",
  "https.problem.unknown": "El intento falló ({code}).",
  "https.err.terms_not_accepted":
    "Acepte primero las condiciones de servicio de la autoridad de certificación.",
  "https.err.no_domain": "Indique al menos un dominio.",
  "https.err.too_many_domains":
    "Un certificado contiene como máximo 100 nombres.",
  "https.err.invalid_domain":
    "Use nombres de host como gonzo.example.com, o *.example.com con la prueba por DNS.",
  "https.err.invalid_email":
    "Use una dirección sencilla como admin@example.com.",
  "https.err.invalid_directory":
    "Use production, staging o la dirección https de un directorio ACME.",
  "https.err.invalid_address": "Use host:puerto o :puerto.",
  "https.err.invalid_challenge": "Elija HTTP o DNS.",
  "https.err.dns_provider_missing": "Elija el proveedor de DNS.",
  "https.err.invalid_dns_provider": "Elija Cloudflare o RFC 2136.",
  "https.err.invalid_dns_zone": "Use un nombre de zona como example.com.",
  "https.err.invalid_dns_server":
    "Use un nombre de host o una dirección, con un puerto opcional.",
  "https.err.invalid_dns_key_name": "Use un nombre DNS válido para la clave.",
  "https.err.invalid_dns_key_algorithm":
    "Elija uno de los algoritmos indicados.",
  "https.err.invalid_dns_secret": "Un secreto TSIG es texto en base64.",
  "https.err.dns_secret_missing":
    "Introduzca las credenciales del proveedor de DNS.",
  "https.err.dns_server_missing": "Introduzca el servidor de nombres.",
  "https.err.dns_key_name_missing": "Introduzca el nombre de la clave TSIG.",
  "https.err.dns_zone_missing": "Introduzca la zona DNS.",
} satisfies Record<keyof typeof https, string>;
