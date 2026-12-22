import type { setup } from "../en/setup.ts";

// Spanish. Typed against the English keys: a key missing here fails tsc.
export const esSetup = {
  "setup.pill.account": "Cuenta",
  "setup.pill.server": "Servidor",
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
    "gonzbd comprueba que puede escribir en ambas carpetas y cuánto espacio tienen. La comprobación no crea ni escribe nada.",
  "setup.storage.checkFailed": "No se pudieron comprobar las carpetas",
  "setup.storage.categories": "Categorías",
  "setup.storage.categoriesLead":
    "Una categoría guarda las descargas terminadas en su propia carpeta. La aplicación que añade sus descargas envía la suya, así que añada las que use, por ejemplo tv y movies.",
  "setup.storage.noCategory": "Aún no hay ninguna categoría.",
  "setup.storage.category": "Categoría",
  "setup.storage.category.placeholder": "tv",
  "setup.storage.folder": "Carpeta",
  "setup.apps.lead":
    "Otras herramientas acceden a gonzbd mediante su API. En la herramienta, añada un cliente de descarga con esta dirección y su clave de API completa (está en el panel Acceso a la API de Configuración). Elija SABnzbd como tipo de cliente de descarga en la otra herramienta.",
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
  "setup.main.heading": "Configure gonzbd en unos dos minutos",
  "setup.main.intro":
    "Si trae una configuración de SABnzbd, casi todo se rellena solo: servidores, claves, categorías y rutas. Las colas y el historial no se importan.",
  "setup.main.stateFolder": "Carpeta de estado",
  "setup.main.step": "Paso {step} de {total}",
  "setup.main.skipSetup": "Omitir la configuración",
  "setup.main.loading": "Cargando la configuración inicial…",
} satisfies Record<keyof typeof setup, string>;
