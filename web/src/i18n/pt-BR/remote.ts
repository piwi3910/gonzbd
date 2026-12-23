import type { remote } from "../en/remote.ts";

// Brazilian Portuguese. Typed against the English keys: a key missing here fails tsc.
export const ptBRRemote = {
  "settings.remoteSources.title": "Fontes remotas",
  "settings.remoteSources.description":
    "Servidores de onde arquivos e pastas são baixados por FTP, FTPS, SFTP, WebDAV ou S3. As credenciais aparecem aqui mascaradas, o que não é criptografia, e são seladas nos backups.",
  "settings.remoteSources.add": "Adicionar fonte",
  "settings.remoteSources.empty": "Nenhuma fonte remota ainda.",
  "settings.remoteSources.what": "as fontes remotas",
  "settings.remoteSources.col.source": "Fonte",
  "settings.remoteSources.col.type": "Tipo",
  "settings.remoteSources.col.actions": "Ações",
  "settings.remoteSources.edit": "Editar {name}",
  "settings.remoteSources.remove": "Remover {name}",
  "settings.remoteSources.removeTitle": "Remover {name}?",
  "settings.remoteSources.removeBody":
    "A fonte é esquecida, junto com o que a pasta vigiada lembrava. Nada no servidor é tocado. Os downloads que a usam falham até que ela seja adicionada de novo.",
  "settings.remoteSources.removeButton": "Remover fonte",
  "settings.remoteSources.removed": "Fonte remota removida",
  "settings.remoteSources.couldNotRemove": "Não foi possível remover a fonte",
  "settings.remoteSources.addTitle": "Adicionar fonte remota",
  "settings.remoteSources.editTitle": "Editar fonte remota · {name}",
  "settings.remoteSources.added": "Fonte remota adicionada",
  "settings.remoteSources.saved": "Fonte remota salva",
  "settings.remoteSources.couldNotSave":
    "Não foi possível salvar a fonte remota",
  "settings.remoteSources.err.name": "Dê um nome à fonte.",
  "settings.remoteSources.root": "Pasta inicial",
  "settings.remoteSources.root.hint":
    "Os caminhos dos downloads começam aqui. Vazio é a pasta de login.",
  "settings.remoteSources.prefix.hint":
    "Os caminhos dos downloads começam sob este prefixo de chave.",
  "settings.remoteSources.parallel": "Transferências em paralelo",
  "settings.remoteSources.parallel.hint":
    "Abertas ao mesmo tempo com este servidor, em todos os downloads (1 a 8).",
  "settings.remoteSources.parallel.error": "Digite um número inteiro de 1 a 8.",
  "settings.remoteSources.watch.enable": "Vigiar uma pasta",
  "settings.remoteSources.watch.enable.hint":
    "Cada novo item na pasta vira um download. Um item é pego quando o tamanho e a hora eram os mesmos em duas verificações seguidas, assim um arquivo que ainda está sendo gravado é deixado em paz.",
  "settings.remoteSources.watch.path": "Pasta a vigiar",
  "settings.remoteSources.watch.path.hint":
    "Relativa à pasta inicial. Vazio é a própria pasta inicial.",
  "settings.remoteSources.watch.category": "Categoria",
  "settings.remoteSources.watch.interval": "Verificar a cada (segundos)",
  "settings.remoteSources.watch.interval.error":
    "Digite um número inteiro de 10 a 86400.",
  "settings.remoteSources.watch.delete":
    "Excluir a cópia remota quando o download for publicado",
  "settings.remoteSources.watch.delete.hint":
    "Desativado por padrão. Exclui apenas os arquivos desse download no servidor, só depois que a saída for publicada e só enquanto estiverem inalterados. As pastas ficam no lugar.",
  "settings.remoteSources.watch.error": "A última verificação falhou: {error}",
  "settings.remoteSources.step.list": "Listar a pasta inicial",
  "settings.remoteSources.step.watch": "Listar a pasta vigiada",
  "settings.remoteSources.works": "A fonte pode ser acessada.",
  "settings.remoteSources.limit.title": "Downloads de arquivos remotos",
  "settings.remoteSources.limit.description":
    "Os arquivos de fontes remotas são baixados com várias transferências ao mesmo tempo por fonte. O limite de velocidade global também vale para eles.",
  "settings.remoteSources.limit.save": "Salvar o limite de velocidade",
  "settings.remoteSources.limit.saved": "Limite de velocidade remoto salvo",
  "add.tabs.remote": "Remoto",
  "add.remote.source": "Fonte remota",
  "add.remote.path": "Caminho",
  "add.remote.path.hint":
    "Um arquivo ou uma pasta, relativos à pasta inicial da fonte. Vazio é tudo.",
  "add.remote.add": "Adicionar à lista",
  "add.remote.none":
    "Nenhuma fonte remota ainda. Adicione uma em Configurações, Downloads e escolha-a aqui.",
  "add.remote.loading": "Carregando as fontes remotas…",
  "add.remote.loadFailed": "Não foi possível carregar as fontes remotas",
  "add.remote.row": "{source}: {path}",
  "add.remote.all": "tudo",
} satisfies Record<keyof typeof remote, string>;
