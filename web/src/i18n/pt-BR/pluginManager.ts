import type { pluginManager } from "../en/pluginManager.ts";

// Brazilian Portuguese. Typed against the English keys: a key missing here fails tsc.
export const ptBRPluginManager = {
  "settings.panes.plugins": "Plugins",
  "settings.pluginMgr.what": "os plugins",
  "settings.pluginMgr.title": "Plugins",
  "settings.pluginMgr.sub":
    "Pequenos programas que o gonzbd chama em pontos fixos da vida de uma tarefa. Um plugin não faz nada até você ativá-lo, e então apenas o que você aprovou.",
  "settings.pluginMgr.install": "Instalar plugin",
  "settings.pluginMgr.keys": "Chaves confiáveis",
  "settings.pluginMgr.rescan": "Reanalisar pasta",
  "settings.pluginMgr.empty":
    "Nenhum plugin ainda. Instale um a partir de um arquivo, de um catálogo ou do endereço de um plugin remoto.",
  "settings.pluginMgr.col.plugin": "Plugin",
  "settings.pluginMgr.col.kind": "Tipo",
  "settings.pluginMgr.col.state": "Estado",
  "settings.pluginMgr.col.source": "Origem",
  "settings.pluginMgr.col.on": "Ativo",
  "settings.pluginMgr.col.actions": "Ações",
  "settings.pluginMgr.details.aria": "Detalhes de {name}",
  "settings.pluginMgr.enable.aria": "Ativar {name}",
  "settings.pluginMgr.failed": "Não foi possível alterar {name}",
  "settings.pluginMgr.kind.js": "JavaScript",
  "settings.pluginMgr.kind.wasm": "WebAssembly",
  "settings.pluginMgr.kind.remote": "Remoto",
  "settings.pluginMgr.state.enabled": "Em execução",
  "settings.pluginMgr.state.disabled": "Desligado",
  "settings.pluginMgr.state.unusable": "Inutilizável",
  "settings.pluginMgr.state.switchedOff": "Desativado",
  "settings.pluginMgr.state.needsApproval": "Precisa de aprovação",
  "settings.pluginMgr.source.manual": "Adicionado manualmente",
  "settings.pluginMgr.source.file": "Arquivo",
  "settings.pluginMgr.source.catalogue": "Catálogo",
  "settings.pluginMgr.source.url": "Endereço",
  "settings.pluginMgr.sig.valid": "Assinado por {signer}",
  "settings.pluginMgr.sig.validAnon": "Assinado",
  "settings.pluginMgr.sig.unsigned": "Sem assinatura",
  "settings.pluginMgr.sig.unknown_key": "Chave desconhecida",
  "settings.pluginMgr.sig.manual": "Não verificado",
  "settings.pluginMgr.cap.events": "Receber eventos",
  "settings.pluginMgr.cap.events.hint":
    "É avisado quando acontecem os hooks nos quais se inscreveu.",
  "settings.pluginMgr.cap.job.read": "Ler tarefas",
  "settings.pluginMgr.cap.job.read.hint":
    "Vê o nome, a categoria, o estado, a prioridade e o tamanho de uma tarefa. Nunca o NZB, a senha ou o endereço completo de onde veio: apenas o host de onde foi buscado e as meta tags do NZB, sem senhas, quando ele pede.",
  "settings.pluginMgr.cap.job.write": "Alterar tarefas",
  "settings.pluginMgr.cap.job.write.hint":
    "Pode renomear uma tarefa, movê-la para outra categoria, mudar a prioridade, retê-la ou fazê-la falhar.",
  "settings.pluginMgr.cap.http": "Acessar outros servidores",
  "settings.pluginMgr.cap.http.hint":
    "Faz requisições web aos hosts listados abaixo, e somente a eles. Pode enviar a eles o nome e a categoria de uma tarefa.",
  "settings.pluginMgr.cap.kv": "Guardar os próprios dados",
  "settings.pluginMgr.cap.kv.hint":
    "Um pequeno armazenamento próprio: no máximo 256 chaves e 1 MiB.",
  "settings.pluginMgr.cap.files":
    "Listar e remover arquivos da saída de uma tarefa",
  "settings.pluginMgr.cap.files.hint":
    "Pouco antes de a saída de uma tarefa ser publicada, vê os arquivos nela e pode remover alguns. Somente na pasta de saída da própria tarefa, nunca os arquivos baixados, e nunca nada fora dela.",
  "settings.pluginMgr.cap.log": "Escrever no próprio log",
  "settings.pluginMgr.cap.log.hint":
    "Linhas exibidas na página dele, no máximo 200.",
  "settings.pluginMgr.detail.about": "Sobre {name}",
  "settings.pluginMgr.detail.asks": "O que ele pode fazer",
  "settings.pluginMgr.detail.source": "De onde veio",
  "settings.pluginMgr.detail.usage": "Uso de recursos",
  "settings.pluginMgr.detail.log": "Log",
  "settings.pluginMgr.detail.noDescription": "Sem descrição.",
  "settings.pluginMgr.detail.id": "ID",
  "settings.pluginMgr.detail.version": "Versão",
  "settings.pluginMgr.detail.kind": "Tipo",
  "settings.pluginMgr.detail.entry": "Os eventos vão para",
  "settings.pluginMgr.detail.limits": "Limites por chamada",
  "settings.pluginMgr.detail.limits.value": "{ms} ms, {mb} MB",
  "settings.pluginMgr.detail.lastCall": "Última chamada",
  "settings.pluginMgr.detail.never": "Nunca",
  "settings.pluginMgr.detail.reason": "Por que está desligado",
  "settings.pluginMgr.detail.error": "Por que não pode ser usado",
  "settings.pluginMgr.detail.lastError": "Última falha",
  "settings.pluginMgr.detail.key": "Credenciais",
  "settings.pluginMgr.detail.key.value": "Chave {prefix}…",
  "settings.pluginMgr.detail.noKey":
    "Nenhuma ainda: elas são criadas quando ele é ativado.",
  "settings.pluginMgr.detail.installedFrom":
    "Instalado de {source}, versão {version}",
  "settings.pluginMgr.detail.signature": "Assinatura",
  "settings.pluginMgr.detail.checksum": "SHA-256",
  "settings.pluginMgr.detail.handPlaced":
    "Este plugin foi colocado na pasta de plugins manualmente. O gonzbd não tem registro de onde ele veio e não verificou nenhuma assinatura.",
  "settings.pluginMgr.detail.moreAsked":
    "Os arquivos dele agora pedem mais do que você aprovou: {what}. Aprove ao ativar o plugin.",
  "settings.pluginMgr.close": "Fechar",
  "settings.pluginMgr.stats.calls": "Chamadas",
  "settings.pluginMgr.stats.failures": "Com falha",
  "settings.pluginMgr.stats.time": "Tempo gasto",
  "settings.pluginMgr.stats.longest": "Chamada mais longa",
  "settings.pluginMgr.stats.memory": "Memória, pico",
  "settings.pluginMgr.stats.memoryRemote":
    "Não medida: ele roda em um processo próprio",
  "settings.pluginMgr.stats.storage": "Armazenamento",
  "settings.pluginMgr.stats.storage.value":
    "{total} ({kv} no armazenamento dele, {files} em arquivos)",
  "settings.pluginMgr.stats.ms": "{n} ms",
  "settings.pluginMgr.log.refresh": "Atualizar",
  "settings.pluginMgr.log.empty": "Nada registrado ainda.",
  "settings.pluginMgr.log.host": "gonzbd",
  "settings.pluginMgr.log.plugin": "plugin",
  "settings.pluginMgr.action.enable": "Ativar",
  "settings.pluginMgr.action.disable": "Desativar",
  "settings.pluginMgr.action.update": "Atualizar",
  "settings.pluginMgr.action.remove": "Remover",
  "settings.pluginMgr.action.newKey": "Novas credenciais",
  "settings.pluginMgr.enabled": "{name} está em execução",
  "settings.pluginMgr.disabled": "{name} está desligado",
  "settings.pluginMgr.removed": "{name} foi removido",
  "settings.pluginMgr.installed": "{name} {version} foi instalado",
  "settings.pluginMgr.installedNotEnabled":
    "{name} foi instalado, mas não pôde ser ativado: {why}",
  "settings.pluginMgr.upToDate": "{name} está atualizado",
  "settings.pluginMgr.updateFailed": "Não foi possível atualizar {name}",
  "settings.pluginMgr.remove.title": "Remover {name}?",
  "settings.pluginMgr.remove.body":
    "Isso exclui os arquivos do plugin e tudo o que o gonzbd guardou para ele: os dados, o estado e as credenciais. Não há como voltar atrás. As tarefas não são afetadas.",
  "settings.pluginMgr.remove.confirm": "Remover plugin e dados",
  "settings.pluginMgr.install.title": "Instalar um plugin",
  "settings.pluginMgr.install.sub":
    "Nada é instalado ainda: você vê primeiro o que o plugin pede.",
  "settings.pluginMgr.install.tab.file": "De um arquivo",
  "settings.pluginMgr.install.tab.catalogue": "De um catálogo",
  "settings.pluginMgr.install.tab.url": "Plugin remoto",
  "settings.pluginMgr.install.file": "Pacote do plugin",
  "settings.pluginMgr.install.file.hint":
    "Um arquivo .zip ou .tar.gz de no máximo 32 MiB.",
  "settings.pluginMgr.install.sigFile": "Arquivo de assinatura (opcional)",
  "settings.pluginMgr.install.sigFile.hint":
    "O arquivo .sig do pacote, se o autor lhe deu um.",
  "settings.pluginMgr.install.chooseFile": "Escolha um pacote primeiro.",
  "settings.pluginMgr.install.check": "Verificar pacote",
  "settings.pluginMgr.install.checking": "Verificando…",
  "settings.pluginMgr.install.catalogueUrl": "Endereço do catálogo",
  "settings.pluginMgr.install.catalogueUrl.hint":
    "O endereço de um catálogo de plugins em JSON.",
  "settings.pluginMgr.install.load": "Carregar catálogo",
  "settings.pluginMgr.install.catalogue.empty":
    "O catálogo não lista nenhum plugin.",
  "settings.pluginMgr.install.catalogue.signed": "Assinado",
  "settings.pluginMgr.install.catalogue.unsigned": "Sem assinatura",
  "settings.pluginMgr.install.catalogue.installed": "Instalado: {version}",
  "settings.pluginMgr.install.catalogue.update": "Atualizar para {version}",
  "settings.pluginMgr.install.catalogue.pick": "Instalar {version}",
  "settings.pluginMgr.install.catalogue.aria": "Plugins do catálogo",
  "settings.pluginMgr.install.url": "Endereço do manifesto",
  "settings.pluginMgr.install.url.hint":
    "Um plugin remoto roda em outra máquina; este é o endereço do gonzbd-plugin.json dele. Ele não pode ser assinado.",
  "settings.pluginMgr.install.fetch": "Ler manifesto",
  "settings.pluginMgr.install.needUrl": "Digite um endereço primeiro.",
  "settings.pluginMgr.approve.title.install": "Instalar {name} {version}?",
  "settings.pluginMgr.approve.title.update":
    "Atualizar {name} de {from} para {version}?",
  "settings.pluginMgr.approve.title.enable": "Ativar {name}?",
  "settings.pluginMgr.approve.asks": "Ele pede",
  "settings.pluginMgr.approve.new": "Novo",
  "settings.pluginMgr.approve.newIntro":
    "Esta versão pede mais do que você aprovou antes: {what}.",
  "settings.pluginMgr.approve.nothing": "Ele não pede nenhuma capacidade.",
  "settings.pluginMgr.approve.hosts": "Ele pode acessar estes hosts",
  "settings.pluginMgr.approve.hooks": "Ele é avisado sobre",
  "settings.pluginMgr.approve.ui": "Ele acrescenta à interface",
  "settings.pluginMgr.approve.entry": "Os eventos são enviados para {entry}.",
  "settings.pluginMgr.approve.check": "Aprovo o que este plugin pede.",
  "settings.pluginMgr.approve.checkMore":
    "Aprovo o que esta versão pede, inclusive os novos itens.",
  "settings.pluginMgr.approve.enableAfter": "Ativar depois de instalar",
  "settings.pluginMgr.approve.confirmInstall": "Instalar",
  "settings.pluginMgr.approve.confirmUpdate": "Atualizar",
  "settings.pluginMgr.approve.confirmEnable": "Ativar",
  "settings.pluginMgr.approve.wasRunning":
    "Ele está em execução agora e mantém os dados. Se a nova versão não iniciar, a antiga é restaurada.",
  "settings.pluginMgr.sigBox.valid":
    "A assinatura é válida: este pacote foi assinado por {signer} (chave {id}) e não foi alterado.",
  "settings.pluginMgr.sigBox.unsigned.title": "Este pacote não está assinado",
  "settings.pluginMgr.sigBox.unsigned":
    "O gonzbd não consegue saber quem o criou nem se foi alterado no caminho. Instale-o apenas se confiar na origem.",
  "settings.pluginMgr.sigBox.unknown.title":
    "Assinado com uma chave em que você não confia",
  "settings.pluginMgr.sigBox.unknown":
    "O pacote traz uma assinatura da chave {id}, que não é a chave do fabricante nem uma que você adicionou. O gonzbd não consegue verificá-la. Adicione a chave em Chaves confiáveis para verificá-la na próxima vez.",
  "settings.pluginMgr.sigBox.accept":
    "Entendo e quero instalá-lo sem uma assinatura verificada.",
  "settings.pluginMgr.sigBox.remote":
    "Um plugin remoto roda em outra máquina e não é assinado. Ele recebe os eventos nos quais você o inscreve, e a chave de API que ele recebe alcança apenas o que as capacidades dele permitem.",
  "settings.pluginMgr.creds.title": "Credenciais de {name}",
  "settings.pluginMgr.creds.body":
    "Copie-as agora: elas são exibidas uma vez. Apenas um hash da chave é guardado; o segredo de assinatura é necessário para verificar os eventos que o gonzbd envia.",
  "settings.pluginMgr.creds.key": "Chave de API",
  "settings.pluginMgr.creds.secret": "Segredo de assinatura",
  "settings.pluginMgr.keys.title": "Chaves confiáveis",
  "settings.pluginMgr.keys.sub":
    "As assinaturas dos plugins são verificadas com estas chaves públicas. A chave do fabricante faz parte do gonzbd; adicione a chave de um autor em quem você confia para verificar os plugins dele também.",
  "settings.pluginMgr.keys.firstParty": "Do fabricante",
  "settings.pluginMgr.keys.id": "Chave {id}",
  "settings.pluginMgr.keys.add": "Adicionar uma chave",
  "settings.pluginMgr.keys.public": "Chave pública",
  "settings.pluginMgr.keys.public.hint":
    "O texto em base64 da chave pública de 32 bytes, como impresso por `gonzbd plugin keygen`.",
  "settings.pluginMgr.keys.label": "Rótulo",
  "settings.pluginMgr.keys.label.placeholder": "A quem pertence",
  "settings.pluginMgr.keys.added": "A chave foi adicionada",
  "settings.pluginMgr.keys.removed": "A chave foi removida",
  "settings.pluginMgr.keys.remove.aria": "Deixar de confiar em {label}",
  "settings.pluginMgr.keys.noLabel": "Chave sem nome",
} satisfies Record<keyof typeof pluginManager, string>;
