import type { setup } from "../en/setup.ts";

// Spanish. Typed against the English keys: a key missing here fails tsc.
export const esSetup = {
  "setup.pill.account": "Cuenta",
  "setup.pill.storage": "Almacenamiento",
  "setup.pill.apps": "Aplicaciones",
  "setup.pill.done": "Listo",
  "setup.loadFailed": "No se pudo cargar la configuración inicial",
  "setup.continue": "Continuar",
  "setup.skipForNow": "Omitir por ahora",
  "setup.server.import.title": "¿Viene de SABnzbd?",
  "setup.server.import.body":
    "Cargue sabnzbd.ini para importar todos los servidores con sus credenciales. Verá una vista previa antes de guardar nada.",
  "setup.server.import.upload": "Cargar sabnzbd.ini",
  "setup.server.host": "Host",
  "setup.server.port": "Puerto",
  "setup.server.username": "Nombre de usuario",
  "setup.server.password": "Contraseña",
  "setup.server.maxConns": "Conexiones máx.",
  "setup.server.maxConns.hint":
    "El límite de su plan; el ajuste automático encuentra el número óptimo",
  "setup.server.tls": "TLS",
  "setup.server.tls.hint": "Validar el certificado",
  "setup.server.added": "Se añadió y probó un servidor",
  "setup.server.addedHint":
    "Puede añadir más servidores, servidores de respaldo y cuentas de bloque en la pantalla Servidores.",
  "setup.server.testing": "Probando…",
  "setup.server.testContinue": "Probar y continuar",
  "setup.storage.categoryNameRequired": "Asigne un nombre a la categoría.",
  "setup.storage.incomplete": "Carpeta de descargas incompletas",
  "setup.storage.complete": "Carpeta de descargas completadas",
  "setup.storage.lead":
    "Gonzo comprueba que puede escribir en ambas carpetas y cuánto espacio tienen. La comprobación no crea ni escribe nada.",
  "setup.storage.checkFailed": "No se pudieron comprobar las carpetas",
  "setup.storage.categories": "Categorías",
  "setup.storage.categoriesLead":
    "Una categoría guarda las descargas terminadas en su propia carpeta. La aplicación que añade sus descargas envía la suya, así que añada las que use, por ejemplo tv y movies.",
  "setup.storage.noCategory": "Aún no hay ninguna categoría.",
  "setup.storage.category": "Categoría",
  "setup.storage.category.placeholder": "tv",
  "setup.storage.folder": "Carpeta",
  "setup.apps.lead":
    "Otras herramientas acceden a Gonzo mediante su API. En la herramienta, añada un cliente de descarga con los valores siguientes. Esta página detecta la primera llamada por sí sola.",
  "setup.apps.hostPort": "Host y puerto",
  "setup.apps.apiKey": "Clave de API",
  "setup.apps.showKey": "Mostrar la clave de API",
  "setup.apps.connected": "Hay un cliente conectado",
  "setup.apps.connectedBody":
    "{client} llamó a la API con la clave de API completa.",
  "setup.apps.waiting":
    "Esperando la primera llamada a la API. Esta página lo detecta sola.",
  "setup.done.ready":
    "Ya puede descargar. Todo lo de aquí se puede cambiar más tarde en Configuración.",
  "setup.done.readyNamed":
    "{username}, ya puede descargar. Todo lo de aquí se puede cambiar más tarde en Configuración.",
  "setup.done.stepDone": "Listo",
  "setup.done.stepSkipped": "Omitido",
  "setup.done.stepNotDone": "Sin hacer",
  "setup.done.open": "Abrir el panel",
  "setup.account.exists": "La cuenta de administrador existe",
  "setup.account.signedInAs": "Ha iniciado sesión como {username}.",
  "setup.account.body": "Las claves se administran en Configuración, Usuarios.",
  "setup.title.account": "Su cuenta de administrador",
  "setup.title.server": "Añada su primer servidor de Usenet",
  "setup.title.storage": "Compruebe las carpetas y añada categorías",
  "setup.title.apps": "Conecte una aplicación",
  "setup.title.done": "Todo listo",
  "setup.main.free": "{size} libres",
  "setup.main.firstRun": "Primer inicio",
  "setup.main.heading": "Configure Gonzo en unos dos minutos",
  "setup.main.intro":
    "Elija los protocolos que va a usar y Gonzo le guía por cada uno. Si trae una configuración de SABnzbd, servidores, claves, categorías y rutas se rellenan solos. Las colas y el historial no se importan.",
  "setup.main.stateFolder": "Carpeta de estado",
  "setup.main.step": "Paso {step} de {total}",
  "setup.main.skipSetup": "Omitir la configuración",
  "setup.main.loading": "Cargando la configuración inicial…",
  "setup.pill.protocols": "Protocolos",
  "setup.apps.sab.title": "API de SABnzbd",
  "setup.apps.sab.lead":
    "Para las descargas de Usenet. Elija SABnzbd como tipo de cliente de descarga y use su clave de API completa (está en el panel Acceso a la API de Configuración).",
  "setup.apps.copy": "Copiar {what}",
  "setup.apps.copied": "Copiado",
  "setup.apps.copyFailed": "No se pudo copiar",
  "setup.apps.qbit.title": "API de qBittorrent",
  "setup.apps.qbit.lead":
    "Para torrents. En la otra herramienta elija qBittorrent como tipo de cliente de descarga e introduzca estos valores.",
  "setup.apps.qbit.off": "La API compatible con qBittorrent está desactivada.",
  "setup.apps.qbit.open": "Actívela en Integraciones",
  "setup.apps.qbit.password":
    "Contraseña: una clave de API (principal o por aplicación) o la contraseña definida en Integraciones. Con una clave, el nombre de usuario se ignora.",
  "setup.title.protocols": "Elija qué va a descargar",
  "setup.title.torrent": "Configurar BitTorrent",
  "setup.title.debrid": "Añadir una cuenta debrid",
  "setup.title.remote": "Añadir una fuente remota",
  "setup.title.web": "Configurar sitios web",
  "setup.protocols.lead":
    "Elija cada protocolo que vaya a usar. Cada uno tiene su propio paso y los demás no estorban. Podrá configurar otro más adelante desde su página.",
  "setup.protocols.legend": "Protocolos",
  "setup.protocols.none": "Elija al menos un protocolo u omita este paso.",
  "setup.protocols.hint.nzb":
    "Archivos NZB, descargados de su proveedor de Usenet.",
  "setup.protocols.hint.torrent":
    "Archivos torrent y enlaces magnet, con VPN o proxy opcionales.",
  "setup.protocols.hint.debrid":
    "Un servicio debrid obtiene por usted torrents y enlaces de alojadores.",
  "setup.protocols.hint.remote":
    "Archivos en servidores FTP, SFTP, WebDAV o S3.",
  "setup.protocols.hint.http": "Enlaces a archivos de la web.",
  "setup.protocol.ready": "Este paso está hecho",
  "setup.protocol.lead.torrent":
    "Elija por dónde sale el tráfico de los torrents. Directo muestra su propia dirección a los pares; una interfaz VPN o un proxy SOCKS5 la oculta. Los indexadores y la siembra están en la página BitTorrent. Continuar conserva lo que se muestra aquí.",
  "setup.protocol.lead.debrid":
    "Añada el token de API de un servicio debrid. Se guarda como secreto y puede probarlo antes de continuar.",
  "setup.protocol.lead.remote":
    "Añada una ubicación FTP, SFTP, WebDAV o S3. Gonzo enumera sus archivos y los descarga.",
  "setup.protocol.lead.web":
    "Los archivos web se descargan sin configuración. Añada un sitio solo si necesita una cookie de inicio de sesión o una cabecera, o continúe.",
} satisfies Record<keyof typeof setup, string>;
