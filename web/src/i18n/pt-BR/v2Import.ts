import type { v2Import } from "../en/v2Import.ts";
// de. Typed against the English keys: a key missing here fails tsc.
export const ptBRV2Import = {
  "import2.title": "Importar do {client}",
  "import2.sub":
    "Somente configurações: servidores, categorias, chaves de API, pastas e algumas configurações nomeadas. A fila, o histórico, os torrents e os scripts nunca são importados.",
  "import2.picker": "Aplicativo de origem",
  "import2.upload.title": "Configurações do {client}",
  "import2.upload.aria": "Enviar as configurações do {client}",
  "import2.fileLabel": "Arquivo de configurações do {client}",
  "import2.file.sabnzbd": "Escolha sabnzbd.ini.",
  "import2.file.nzbget":
    "Escolha nzbget.conf. Sua senha de controle nunca é lida.",
  "import2.file.qbittorrent":
    "Escolha qBittorrent.conf e categories.json juntos, ou um zip com os dois.",
  "import2.file.transmission":
    "Escolha settings.json, ou um zip da pasta de configuração do Transmission.",
  "import2.file.jdownloader":
    "Escolha os arquivos JSON da pasta cfg do JDownloader, ou um zip dela. Contas criptografadas nunca são descriptografadas.",
  "import2.chooseFiles": "Escolha um arquivo primeiro.",
  "import2.configOnly":
    "Somente configurações são importadas. A fila, downloads parciais, histórico, torrents e scripts nunca são importados.",
  "import2.step.upload": "Enviar configurações do {client}",
  "import2.counts": "Totais da prévia",
  "import2.status.supported": "Pronto",
  "import2.status.changed": "Difere aqui",
  "import2.status.unsupported": "Não importado",
  "import2.review.title": "Configurações encontradas no arquivo do {client}",
  "import2.review.sub":
    "Escolha o que importar. Itens que diferem do que está configurado aqui só são importados se você pedir.",
  "import2.none": "Nada neste arquivo pode ser importado.",
  "import2.col.import": "Importar",
  "import2.col.value": "Valor",
  "import2.col.status": "Status",
  "import2.col.notes": "Observações",
  "import2.pick": "Importar {name}",
  "import2.kind.setting": "Configuração",
  "import2.kind.schedule": "Agenda de velocidade",
  "import2.noLimit": "Sem limite",
  "import2.setting.speed_usenet": "Limite de velocidade do Usenet",
  "import2.setting.speed_http": "Limite de velocidade dos downloads da web",
  "import2.setting.active_jobs_http": "Downloads da web simultâneos",
  "import2.setting.speed_torrent": "Limite de download do BitTorrent",
  "import2.setting.speed_torrent_up": "Limite de upload do BitTorrent",
  "import2.setting.alt_speed_torrent":
    "Limite alternativo de download do BitTorrent",
  "import2.setting.alt_speed_torrent_up":
    "Limite alternativo de upload do BitTorrent",
  "import2.setting.seed_ratio": "Meta de razão de semeadura",
  "import2.setting.seed_minutes": "Meta de tempo de semeadura (minutos)",
  "import2.setting.torrent_port": "Porta de escuta do BitTorrent",
  "import2.replace": "Substituir as configurações daqui que diferem ({count})",
  "import2.rollbackNote":
    "Uma cópia para reverter é salva antes de qualquer mudança.",
  "import2.chooseOther": "Escolher outro arquivo",
  "import2.apply": "Importar os {count} selecionados",
  "import2.done": "Importação concluída",
  "import2.action.created": "Adicionado",
  "import2.action.updated": "Substituído",
  "import2.action.skipped": "Ignorado",
  "setup2.import.other": "Importar de outro aplicativo",
} satisfies Record<keyof typeof v2Import, string>;
