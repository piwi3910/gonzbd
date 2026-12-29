import type { settingsC } from "../en/settingsC.ts";

// Brazilian Portuguese. Typed against the English keys: a key missing here fails tsc.
export const ptBRSettingsC = {
  "settings.signInBox.idle.1d": "1 dia",
  "settings.signInBox.idle.7d": "7 dias",
  "settings.signInBox.idle.30d": "30 dias",
  "settings.signInBox.idle.never": "Nunca",
  "settings.signInBox.idleSaved": "Tempo de inatividade salvo",
  "settings.signInBox.idleFailed":
    "Não foi possível salvar o tempo de inatividade",
  "settings.signInBox.signedOut": "{device} desconectado",
  "settings.signInBox.signOutFailed":
    "Não foi possível desconectar essa sessão",
  "settings.signInBox.title": "Seu login",
  "settings.signInBox.description":
    "As chaves de acesso (passkeys) funcionam com Touch ID, Windows Hello e celulares",
  "settings.signInBox.passkeys": "Chaves de acesso (passkeys)",
  "settings.signInBox.noPasskeys": "Nenhuma chave de acesso ainda",
  "settings.signInBox.needPublicUrl":
    "Defina GONZO_PUBLIC_URL para ativar as chaves de acesso",
  "settings.signInBox.removePasskey": "Remover a chave de acesso {name}",
  "settings.signInBox.addPasskey": "Adicionar chave de acesso",
  "settings.signInBox.password": "Senha",
  "settings.signInBox.passwordHint":
    "{changed}; necessária apenas sem uma chave de acesso",
  "settings.signInBox.change": "Alterar",
  "settings.signInBox.twoFactor": "Código de dois fatores",
  "settings.signInBox.twoFactorHint":
    "Pedido após uma senha, nunca após uma chave de acesso",
  "settings.signInBox.twoFactor.aria": "Dois fatores",
  "settings.signInBox.idleLabel": "Desconectar sessões inativas após",
  "settings.signInBox.idle.aria": "Tempo de inatividade",
  "settings.signInBox.activeSessions": "Sessões ativas",
  "settings.signInBox.thisSession": "Esta sessão",
  "settings.signInBox.current": "Atual",
  "settings.signInBox.signOutAria": "Desconectar {device}",
  "settings.signInBox.signOut": "Sair",
  "settings.signInBox.passkeyAdded": "A chave de acesso {name} foi adicionada",
  "settings.signInBox.passkeyRemoved": "A chave de acesso {name} foi removida",
  "settings.signInBox.passwordChanged": "Sua senha foi alterada",
  "settings.signInBox.twoFactorOff": "Os dois fatores estão desligados",
  "settings.users.scope.full.label": "Acesso total",
  "settings.users.scope.full.can": "Total: adicionar, fila, histórico, remover",
  "settings.users.scope.addOnly.label": "Somente adicionar",
  "settings.users.scope.addOnly.can": "Somente adicionar",
  "settings.users.scope.readOnly.label": "Somente leitura",
  "settings.users.scope.readOnly.can": "Somente leitura",
  "settings.users.scope.ownJobs.label": "Adicionar e ler as próprias tarefas",
  "settings.users.scope.ownJobs.can": "Somente adicionar e ler",
  "settings.users.scope.metrics.label": "Somente métricas (Prometheus)",
  "settings.users.scope.metrics.can": "Lê somente /metrics",
  "settings.users.scope.mcp.label": "MCP (somente leitura)",
  "settings.users.scope.mcp.can": "Lê somente pelo servidor MCP",
  "settings.users.scope.stream.label": "Somente reproduzir mídia",
  "settings.users.scope.stream.can":
    "Reproduz os arquivos de mídia das tarefas, nada mais",
  "settings.users.scope.widget.label": "Widget do painel",
  "settings.users.scope.widget.can":
    "Lê o resumo do widget e as listas da fila e do histórico, nada mais",
  "settings.users.ago.never": "nunca",
  "settings.users.ago.now": "agora",
  "settings.users.ago.minutes": "há {n} min",
  "settings.users.ago.yesterday": "ontem",
  "settings.users.ago.days": "há {n} d",
  "settings.users.signIn.tokenOnly": "Somente token",
  "settings.users.signIn.passkey":
    "Chave de acesso · {count, plural, one {# dispositivo} other {# dispositivos}}",
  "settings.users.signIn.passwordTotp": "Senha + TOTP",
  "settings.users.signIn.password": "Senha",
  "settings.users.changed.never": "Nunca alterada",
  "settings.users.changed.today": "Alterada hoje",
  "settings.users.changed.days":
    "Alterada há {count, plural, one {# dia} other {# dias}}",
  "settings.signInDialogs.currentPassword": "Senha atual",
  "settings.signInDialogs.twoFactorCode": "Código de dois fatores",
  "settings.signInDialogs.addPasskey.title": "Adicionar uma chave de acesso",
  "settings.signInDialogs.addPasskey.description":
    "Seu dispositivo pede Touch ID, Windows Hello, um PIN ou uma chave de segurança.",
  "settings.signInDialogs.createPasskey": "Criar chave de acesso",
  "settings.signInDialogs.name": "Nome",
  "settings.signInDialogs.name.placeholder": "MacBook Pro",
  "settings.signInDialogs.name.hint":
    "Para você distinguir suas chaves de acesso. Opcional.",
  "settings.signInDialogs.removePasskey.title":
    "Remover a chave de acesso {name}?",
  "settings.signInDialogs.removePasskey.description":
    "Digite sua senha para confirmar. Você não poderá mais entrar com ela.",
  "settings.signInDialogs.removePasskey": "Remover chave de acesso",
  "settings.signInDialogs.password.tooShort":
    "A nova senha deve ter pelo menos 8 caracteres",
  "settings.signInDialogs.password.mismatch": "As novas senhas não coincidem",
  "settings.signInDialogs.changePassword": "Alterar senha",
  "settings.signInDialogs.newPassword": "Nova senha",
  "settings.signInDialogs.confirmPassword": "Confirmar nova senha",
  "settings.signInDialogs.codesCopied": "Códigos de recuperação copiados",
  "settings.signInDialogs.codesCopyFailed":
    "Não foi possível copiar os códigos de recuperação",
  "settings.signInDialogs.recovery.title": "Salve seus códigos de recuperação",
  "settings.signInDialogs.recovery.description":
    "Cada código permite entrar uma vez se você perder o autenticador. Eles são exibidos somente agora.",
  "settings.signInDialogs.recovery.copy": "Copiar códigos",
  "settings.signInDialogs.recovery.saved": "Eu os salvei",
  "settings.signInDialogs.recovery.aria": "Códigos de recuperação",
  "settings.signInDialogs.enrol.title": "Ativar os dois fatores",
  "settings.signInDialogs.enrol.description":
    "Adicione esta conta a um aplicativo autenticador e depois digite o código que ele mostra.",
  "settings.signInDialogs.enrol.confirm": "Confirmar código",
  "settings.signInDialogs.enrol.start": "Iniciar",
  "settings.signInDialogs.enrol.secret": "Segredo",
  "settings.signInDialogs.enrol.secret.hint":
    "Digite-o no seu aplicativo autenticador se não puder abrir o link abaixo.",
  "settings.signInDialogs.enrol.link": "Link de configuração (otpauth)",
  "settings.signInDialogs.enrol.appCode": "Código do aplicativo",
  "settings.signInDialogs.enrol.note":
    "Após uma senha, o login pede um código de 6 dígitos. Uma chave de acesso nunca pede.",
  "settings.signInDialogs.disable.title": "Desativar os dois fatores?",
  "settings.signInDialogs.disable.description":
    "Digite sua senha para confirmar. Seus códigos de recuperação deixam de funcionar.",
  "settings.signInDialogs.disable.button": "Desativar",
  "settings.signInDialogs.password": "Senha",
  "settings.usersBox.signIn.password": "Senha",
  "settings.usersBox.signIn.token":
    "Somente token: um link para um display de parede",
  "settings.usersBox.role.admin": "Administrador: altera tudo",
  "settings.usersBox.role.viewer": "Visualizador: vê, não altera",
  "settings.usersBox.enterUsername": "Digite um nome de usuário",
  "settings.usersBox.passwordTooShort":
    "A senha deve ter pelo menos 8 caracteres",
  "settings.usersBox.invite.title": "Convidar usuário",
  "settings.usersBox.invite.descriptionToken":
    "Um visualizador que entra com um link, não com uma senha: para um display de parede. Você recebe o link uma vez, depois de criá-lo.",
  "settings.usersBox.invite.descriptionPassword":
    "Ele entra com esta senha e depois pode adicionar uma chave de acesso própria.",
  "settings.usersBox.invite.createKiosk": "Criar quiosque",
  "settings.usersBox.invite.createUser": "Criar usuário",
  "settings.usersBox.username": "Nome de usuário",
  "settings.usersBox.email": "E-mail",
  "settings.usersBox.email.optional": "Opcional",
  "settings.usersBox.signInField": "Login",
  "settings.usersBox.role": "Função",
  "settings.usersBox.role.tokenHint":
    "Uma conta somente com token é sempre um visualizador",
  "settings.usersBox.initialPassword": "Senha inicial",
  "settings.usersBox.updated": "{name} foi atualizado",
  "settings.usersBox.edit.title": "Editar {name}",
  "settings.usersBox.resetPassword": "Redefinir senha",
  "settings.usersBox.resetPassword.hint":
    "Deixe vazio para manter a senha atual. Todas as sessões dele terminam.",
  "settings.usersBox.resetTotp": "Redefinir os dois fatores",
  "settings.usersBox.resetTotp.hint":
    "Remove o autenticador e os códigos de recuperação; ele pode se cadastrar de novo.",
  "settings.usersBox.deleted": "{name} foi excluído",
  "settings.usersBox.title": "Usuários",
  "settings.usersBox.sub":
    "Os visualizadores veem tudo e não alteram nada: nem pausar, adicionar ou excluir",
  "settings.usersBox.inviteButton": "Convidar usuário",
  "settings.usersBox.what": "os usuários",
  "settings.usersBox.col.user": "Usuário",
  "settings.usersBox.col.role": "Função",
  "settings.usersBox.col.signIn": "Login",
  "settings.usersBox.col.lastActive": "Última atividade",
  "settings.usersBox.col.actions": "Ações",
  "settings.usersBox.badge.admin": "Administrador",
  "settings.usersBox.badge.viewer": "Visualizador",
  "settings.usersBox.revoked": " · revogado",
  "settings.usersBox.now": "agora",
  "settings.usersBox.editAria": "Editar {name}",
  "settings.usersBox.moreAria": "Mais para {name}",
  "settings.usersBox.rotateToken": "Renovar token",
  "settings.usersBox.revokeToken": "Revogar token",
  "settings.usersBox.deleteUser": "Excluir usuário",
  "settings.usersBox.invited": "{name} foi convidado",
  "settings.usersBox.delete.title": "Excluir {name}?",
  "settings.usersBox.delete.body":
    "Ele não poderá mais entrar, e as sessões e chaves de acesso dele terminam imediatamente.",
  "settings.storageSection.check.checking": "Verificando",
  "settings.storageSection.check.missing": "Ausente",
  "settings.storageSection.check.notFolder": "Não é uma pasta",
  "settings.storageSection.check.notWritable": "Sem permissão de gravação",
  "settings.storageSection.check.writable": "Gravável",
  "settings.storageSection.hint.free": "{size} livres",
  "settings.storageSection.hint.sameAsComplete": "mesmo disco que concluídos",
  "settings.storageSection.hint.differentFromComplete":
    "disco diferente de concluídos",
  "settings.storageSection.hint.sameAsIncomplete":
    "mesmo disco que incompletos",
  "settings.storageSection.hint.differentFromIncomplete":
    "disco diferente de incompletos",
  "settings.storageSection.thresholdRule":
    "Digite uma parcela como 8% ou um tamanho como 20 GB, ou Desligado.",
  "settings.storageSection.factorRule":
    "Digite um fator de 1 a 10, por exemplo 1,1.",
  "settings.storageSection.saved": "Configurações de armazenamento salvas",
  "settings.storageSection.savedWithNote": "Salvo, com uma observação",
  "settings.storageSection.what": "as configurações de armazenamento",
  "settings.storageSection.sameDisk":
    "Mesmo disco: as tarefas concluídas são movidas para o lugar",
  "settings.storageSection.differentDisk":
    "Disco diferente: as tarefas concluídas são copiadas, conferidas e depois publicadas",
  "settings.storageSection.runningKeep":
    "As tarefas em andamento mantêm {dirs} até terminarem",
  "settings.storageSection.belowMinimum":
    "Abaixo do mínimo: os downloads em andamento esperam por espaço.",
  "settings.storageSection.lastScanFound":
    " A última varredura encontrou {count, plural, one {# item} other {# itens}}, {size}.",
  "settings.storageSection.lastScanNothing":
    " A última varredura não encontrou nada.",
  "settings.storageSection.title": "Armazenamento",
  "settings.storageSection.description":
    "Cada pasta é verificada quanto a permissões e espaço livre quando você salva",
  "settings.storageSection.save.aria": "Salvar armazenamento",
  "settings.storageSection.incomplete": "Pasta de incompletos",
  "settings.storageSection.incomplete.hint":
    "Downloads parciais e trabalho de reparo",
  "settings.storageSection.complete": "Pasta de concluídos",
  "settings.storageSection.complete.hint": "Downloads concluídos",
  "settings.storageSection.pause": "Pausar a entrada abaixo de",
  "settings.storageSection.pause.hint":
    "Na pasta de incompletos; as tarefas esperam em vez de falhar",
  "settings.storageSection.pause.aria": "Limite de pausa",
  "settings.storageSection.reserve": "Reserva para extração",
  "settings.storageSection.reserve.hint":
    "Estimada pelos tamanhos dos arquivos compactados; tamanhos desconhecidos contam {factor}×",
  "settings.storageSection.reserve.aria": "Reserva de extração",
  "settings.storageSection.orphans": "Limpar arquivos órfãos",
  "settings.storageSection.orphans.hint":
    "Arquivos que nenhuma tarefa possui, verificados toda semana; mostrados antes de remover",
  "settings.storageSection.orphans.auto":
    "Remover o que a varredura encontrar sem perguntar",
  "settings.storageSection.unimported":
    "Avisar sobre saída que ninguém importou",
  "settings.storageSection.unimported.hint":
    "Minutos que um download concluído pode ficar na pasta dele antes de ser marcado como Não importado e você ser notificado; 0 é desligado. Só contam os downloads que outro app adicionou.",
  "settings.storageSection.unimported.aria":
    "Minutos antes de a saída contar como não importada",
  "settings.storageSection.unimported.rule":
    "Use um número inteiro de minutos de 0 a 43200",
  "settings.storageSection.unimported.total":
    "{count, plural, one {# download} other {# downloads}} ({size}) não importados.",
  "settings.storageSection.unimported.show": "Mostrar no Histórico",
  "settings.storageSection.owner": "Propriedade dos arquivos",
  "settings.storageSection.owner.hint":
    "Proprietário e modo dos arquivos publicados",
  "settings.storageSection.owner.cannotChange":
    "O proprietário não pode ser alterado por este processo; só o modo é aplicado.",
  "settings.storageSection.owner.aria": "Proprietário dos arquivos",
  "settings.storageSection.mode.aria": "Modo dos arquivos",
  "settings.storageSettings.off": "Desligado",
  "settings.storageSettings.offWord": "desligado",
  "settings.watchSection.lastScan.never": "Ainda não varrida",
  "settings.watchSection.lastScan.added":
    "{added, plural, one {# arquivo adicionado} other {# arquivos adicionados}} às {time}",
  "settings.watchSection.lastScan.addedRejected":
    "{added, plural, one {# arquivo adicionado} other {# arquivos adicionados}} às {time}, {failed, plural, one {# arquivo rejeitado} other {# arquivos rejeitados}}",
  "settings.watchSection.what": "a pasta monitorada",
  "settings.watchSection.intervalRule": "Digite segundos inteiros de 1 a 3600.",
  "settings.watchSection.saved": "Pasta monitorada salva",
  "settings.watchSection.turnedOff": "Pasta monitorada desligada",
  "settings.watchSection.scan.added":
    "{count, plural, one {# arquivo adicionado} other {# arquivos adicionados}}",
  "settings.watchSection.scan.failed":
    "{count, plural, one {# arquivo não pôde ser adicionado} other {# arquivos não puderam ser adicionados}}.",
  "settings.watchSection.scan.error": "A varredura falhou",
  "settings.watchSection.title": "Pasta monitorada",
  "settings.watchSection.description":
    "Desta pasta são aceitos arquivos NZB (inclusive compactados), arquivos torrent, arquivos .magnet, Metalinks e arquivos de links (.url ou .txt, um endereço por linha): eles são adicionados e depois movidos para processed/. Um arquivo que não pode ser adicionado é movido para failed/ com o motivo. Os outros arquivos ficam onde estão",
  "settings.watchSection.save.aria": "Salvar pasta monitorada",
  "settings.watchSection.fromConfig":
    "A pasta vem da configuração do contêiner até você salvar uma aqui",
  "settings.watchSection.folder": "Pasta",
  "settings.watchSection.folder.hint":
    "Varrida a cada {seconds} s. Deixe vazio para desligar o monitoramento",
  "settings.watchSection.folder.aria": "Pasta monitorada",
  "settings.watchSection.interval": "Intervalo de varredura",
  "settings.watchSection.interval.hint":
    "Segundos entre varreduras, de 1 a 3600",
  "settings.watchSection.interval.aria": "Intervalo de varredura em segundos",
  "settings.watchSection.sub": "Categoria pela subpasta",
  "settings.watchSection.sub.hint":
    "/watch/tv/x.torrent vai para a categoria tv",
  "settings.watchSection.lastScan": "Última varredura",
  "settings.watchSection.scanNow": "Varrer agora",
  "settings.timeZoneField.currentTime": "Hora atual",
  "settings.timeZoneField.label": "Fuso horário",
  "settings.timeZoneField.choices": "Opções de {label}",
  "settings.timeZoneField.none": "Nenhum fuso corresponde",
  "settings.tokens.scope.stream.label": "Reproduzir mídia",
  "settings.tokens.scope.stream.can":
    "Reproduz os arquivos de mídia das tarefas, nada mais",
  "settings.tokens.scope.read.label": "Leitura",
  "settings.tokens.scope.read.can": "Somente leitura",
  "settings.tokens.scope.write.label": "Ler e operar",
  "settings.tokens.scope.write.can": "Ler, adicionar e controlar tarefas",
  "settings.tokens.scope.admin.label": "Tudo o que eu posso fazer",
  "settings.tokens.scope.admin.can": "Tudo o que você pode fazer",
  "settings.tokens.expiry.never": "Nunca",
  "settings.tokens.expiry.30": "Em 30 dias",
  "settings.tokens.expiry.90": "Em 90 dias",
  "settings.tokens.expiry.365": "Em um ano",
  "settings.unpackingPolicy.enc.fail": "Fazer a tarefa falhar",
  "settings.unpackingPolicy.enc.pause": "Pausar e perguntar",
  "settings.unpackingPolicy.enc.continue":
    "Continuar, publicar o arquivo compactado como está",
  "settings.unpackingPolicy.dup.refuse":
    "Recusar uma cópia exata, adicionar um lançamento parecido",
  "settings.unpackingPolicy.dup.allow": "Adicionar com uma nota",
  "settings.unpackingPolicy.dup.pause": "Adicionar pausado e perguntar",
  "settings.unpackingPolicy.dup.fail": "Adicionar como com falha",
  "settings.unpackingPolicy.dup.backup": "Manter como reserva",
  "settings.unpackingPolicy.mode.off": "Desligado",
  "settings.unpackingPolicy.mode.block": "Bloquear as extensões listadas",
  "settings.unpackingPolicy.mode.allow":
    "Permitir somente as extensões listadas",
  "settings.unpackingPolicy.what": "as configurações de extração",
  "settings.unpackingPolicy.revealFailed": "Não foi possível mostrar a lista",
  "settings.unpackingPolicy.attemptsRule": "Digite um número de 1 a 100.",
  "settings.unpackingPolicy.saved.passwords": "Configurações de senhas salvas",
  "settings.unpackingPolicy.saved.duplicates": "Tratamento de duplicados salvo",
  "settings.unpackingPolicy.saved.unwanted":
    "Configurações de arquivos indesejados salvas",
  "settings.unpackingPolicy.save.aria": "Salvar {what}",
  "settings.unpackingPolicy.section.passwords":
    "as configurações de arquivos compactados criptografados",
  "settings.unpackingPolicy.section.unwanted":
    "as configurações de arquivos indesejados",
  "settings.unpackingPolicy.section.duplicates": "o tratamento de duplicados",
  "settings.unpackingPolicy.enc.title": "Arquivos compactados criptografados",
  "settings.unpackingPolicy.enc.description":
    "As senhas da tarefa, depois as da sua lista, são tentadas em ordem; a que funciona é mantida na tarefa",
  "settings.unpackingPolicy.list": "Lista de senhas",
  "settings.unpackingPolicy.list.none":
    "Nenhuma senha guardada. Uma por linha; guardadas como segredo e protegidas nos backups",
  "settings.unpackingPolicy.list.count":
    "{count, plural, one {# senha guardada} other {# senhas guardadas}} como segredo e protegidas nos backups; mostrar a lista é registrado no log de auditoria",
  "settings.unpackingPolicy.list.show": "Mostrar e editar",
  "settings.unpackingPolicy.list.label": "Senhas, uma por linha",
  "settings.unpackingPolicy.list.aria": "Senhas",
  "settings.unpackingPolicy.tries": "Senhas tentadas por arquivo compactado",
  "settings.unpackingPolicy.tries.hint":
    "Para depois desse número entre a sua lista e as listas assinadas juntas, que contam para ele; a senha da própria tarefa não é contada",
  "settings.passwordSources.what": "as fontes de listas de senhas",
  "settings.passwordSources.title": "Fontes de listas de senhas",
  "settings.passwordSources.sub":
    "Listas de senhas de arquivos compactados que o Gonzo busca para você e tenta depois da sua própria lista. Texto simples, uma senha por linha, # para comentários, até {entries} senhas. Elas contam para as senhas tentadas por arquivo compactado",
  "settings.passwordSources.viewer":
    "Somente administradores podem ver ou alterar as fontes de listas de senhas.",
  "settings.passwordSources.empty":
    "Nenhuma fonte. O Gonzo não vem com nenhuma lista; adicione um endereço https ou um arquivo na pasta de configuração",
  "settings.passwordSources.add": "Adicionar fonte",
  "settings.passwordSources.refreshAll": "Atualizar todas",
  "settings.passwordSources.refreshedAll": "Listas de senhas atualizadas",
  "settings.passwordSources.refreshedAll.body":
    "{refreshed, plural, one {# fonte atualizada} other {# fontes atualizadas}}, {failed} com falha, {added, plural, one {# senha nova} other {# senhas novas}}",
  "settings.passwordSources.refreshAllFailed":
    "Não foi possível atualizar as listas de senhas",
  "settings.passwordSources.col.source": "Fonte",
  "settings.passwordSources.col.interval": "Atualização",
  "settings.passwordSources.col.passwords": "Senhas",
  "settings.passwordSources.col.lastFetch": "Última busca",
  "settings.passwordSources.col.on": "Ativa",
  "settings.passwordSources.col.actions": "Ações",
  "settings.passwordSources.kind": "Tipo de fonte",
  "settings.passwordSources.kind.url": "Endereço web",
  "settings.passwordSources.kind.file": "Arquivo na pasta de configuração",
  "settings.passwordSources.kind.urlShort": "https",
  "settings.passwordSources.kind.fileShort": "arquivo",
  "settings.passwordSources.interval": "Atualização",
  "settings.passwordSources.interval.hourly": "A cada hora",
  "settings.passwordSources.interval.6h": "A cada 6 horas",
  "settings.passwordSources.interval.daily": "Diária",
  "settings.passwordSources.interval.weekly": "Semanal",
  "settings.passwordSources.entries":
    "{count, plural, one {# senha} other {# senhas}}",
  "settings.passwordSources.never": "Ainda não buscada",
  "settings.passwordSources.failed": "Falhou",
  "settings.passwordSources.enable.aria": "Usar {name}",
  "settings.passwordSources.refreshNow.aria": "Atualizar {name} agora",
  "settings.passwordSources.edit.aria": "Editar {name}",
  "settings.passwordSources.refreshed": "{name} atualizada",
  "settings.passwordSources.refreshFailed": "{name} não foi atualizada",
  "settings.passwordSources.changeFailed": "Não foi possível alterar {name}",
  "settings.passwordSources.retry":
    "Tentar novamente as tarefas com falha quando uma atualização adicionar senhas",
  "settings.passwordSources.retry.hint":
    "Desligado por padrão. Após uma atualização que adicionou senhas, as tarefas que falharam nos últimos 7 dias porque um arquivo compactado precisava de senha, e que ainda têm os arquivos, são tentadas novamente uma vez",
  "settings.passwordSources.addTitle": "Adicionar uma fonte de lista de senhas",
  "settings.passwordSources.editTitle": "Editar {name}",
  "settings.passwordSources.name.placeholder": "Minha lista de senhas",
  "settings.passwordSources.address": "Endereço",
  "settings.passwordSources.address.hint":
    "Somente https. A query string é guardada como segredo e nunca registrada em log",
  "settings.passwordSources.address.hintStored":
    "O endereço guardado está oculto. Digite o endereço completo, com a query string, para alterá-lo",
  "settings.passwordSources.headerName": "Nome do cabeçalho",
  "settings.passwordSources.headerName.hint":
    "Opcional, por exemplo Authorization ou X-Token",
  "settings.passwordSources.headerValue": "Valor do cabeçalho",
  "settings.passwordSources.headerValue.hint":
    "Guardado como segredo e protegido nos backups. Ocultar aqui não é criptografar",
  "settings.passwordSources.headerValue.hintStored":
    "Há um valor guardado. Digite um novo para substituí-lo",
  "settings.passwordSources.file": "Arquivo",
  "settings.passwordSources.file.hint":
    "Relativo à pasta de configuração ({dir}), ou um caminho absoluto dentro dela. Procurar escolhe uma pasta; acrescente o nome do arquivo",
  "settings.passwordSources.added": "Fonte adicionada",
  "settings.passwordSources.saved": "Fonte salva",
  "settings.passwordSources.deleted": "{name} removida",
  "settings.passwordSources.deleteConfirm": "Remover e esquecer as senhas dela",
  "settings.passwordSources.saveFailed": "Não foi possível salvar a fonte",
  "settings.unpackingPolicy.enc.when":
    "Quando nenhuma senha abre um arquivo compactado",
  "settings.unpackingPolicy.enc.when.hint":
    "As categorias podem escolher a própria no painel Armazenamento e categorias. As tarefas com falha recebem o motivo encrypted_no_password",
  "settings.unpackingPolicy.enc.aria":
    "Ação para arquivo compactado criptografado",
  "settings.unpackingPolicy.unw.title": "Arquivos indesejados",
  "settings.unpackingPolicy.unw.description":
    "Verificados com os nomes de arquivo de um NZB quando a tarefa é adicionada, e de novo com tudo o que for extraído dos arquivos compactados",
  "settings.unpackingPolicy.unw.list": "Lista de extensões",
  "settings.unpackingPolicy.unw.list.hint":
    "Bloquear recusa arquivos com uma extensão listada; permitir recusa todo arquivo sem uma",
  "settings.unpackingPolicy.unw.mode.aria": "Modo de extensões indesejadas",
  "settings.unpackingPolicy.unw.extensions": "Extensões",
  "settings.unpackingPolicy.unw.extensions.hint":
    "Sem o ponto, qualquer caixa; * e ? são curingas, como exe, scr ou r??. Os arquivos de recuperação nunca são verificados",
  "settings.unpackingPolicy.unw.extensions.placeholder": "exe, *.scr, r??",
  "settings.unpackingPolicy.unw.when": "Quando um arquivo é indesejado",
  "settings.unpackingPolicy.unw.when.off":
    "Não tem efeito enquanto a lista está desligada",
  "settings.unpackingPolicy.unw.when.on":
    "O motivo aparece na tarefa. Retomar uma tarefa pausada aceita o arquivo",
  "settings.unpackingPolicy.unw.action.aria": "Ação para arquivo indesejado",
  "settings.unpackingPolicy.dup.title": "Duplicados",
  "settings.unpackingPolicy.dup.description":
    "Um trabalho é duplicado de outro que não falhou nem foi cancelado quando é o mesmo download (o mesmo NZB, o mesmo torrent pelo info hash ou o mesmo endereço web ou remoto) ou o mesmo nome e tamanho e, a menos que seja recusado, quando é o mesmo filme (título e ano) ou episódio (série, temporada e episódio, ou data de exibição). Um PROPER ou REPACK passa uma vez",
  "settings.unpackingPolicy.dup.when": "Quando uma tarefa é duplicada",
  "settings.unpackingPolicy.dup.when.hint":
    "As categorias podem escolher a própria no painel Armazenamento e categorias. O motivo e o original aparecem na tarefa. Uma reserva começa quando o original falha. Os apps que adicionam tarefas pela API do SABnzbd recebem o mesmo tratamento",
  "settings.unpackingPolicy.dup.aria": "Ação para duplicado",
  "settings.qr.tooLong":
    "O texto é longo demais para um QR code ({max} bytes).",
  "settings.webhooks.event.jobAdded": "Tarefa adicionada",
  "settings.webhooks.event.jobCompleted": "Tarefa concluída",
  "settings.webhooks.event.jobFailed": "Tarefa com falha",
  "settings.webhooks.event.jobNotImported": "Saída não importada",
  "settings.webhooks.event.jobHeld": "Tarefa retida",
  "settings.webhooks.event.diskLow": "Pouco espaço em disco",
  "settings.webhooks.event.serverDown": "Servidor fora do ar",
  "settings.webhooks.event.quotaLow": "Cota do servidor",
  "settings.webhooks.event.queueFinished": "Fila concluída",
  "settings.webhooks.event.queuePaused": "Fila pausada",
  "settings.webhooks.event.queueResumed": "Fila retomada",
  "settings.webhooks.event.updateAvailable": "Atualização disponível",
  "settings.webhooks.event.backupUploadFailed": "Falha no envio do backup",
  "settings.webhooks.noEvents": "Nenhum evento",
  "settings.webhooks.notAHeader":
    '"{line}" não é um cabeçalho; escreva-o como Nome: valor.',
  "settings.webhooks.quietRule": "Use horários de 24 horas, como 23:00–07:00.",
  "settings.webhooks.device.browser": "Navegador",
  "settings.webhooks.device.on": "{browser} em {os}",
  "settings.thirdParty.group.mediaServers": "Servidores de mídia",
  "settings.thirdParty.group.arr": "Apps *arr",
  "settings.thirdParty.group.homeAutomation": "Automação residencial",
  "settings.thirdParty.group.custom": "Personalizado",
  "settings.thirdParty.trigger.test": "Teste",
  "settings.thirdParty.noTriggers": "Nenhum gatilho",
  "settings.mqtt.summary":
    "Publica o estado em um broker MQTT, com descoberta do Home Assistant, e aceita comandos de pausar, retomar e limite de velocidade",
  "settings.mqtt.does": "Publica o estado, aceita comandos",
  "settings.mqtt.connectedAt": "Conectado {at}",
  "settings.mqtt.lostAt": "Não conectado {at}",
  "settings.mqtt.editor.hint":
    "O Gonzo mantém uma conexão com o broker e publica o estado no intervalo definido, e imediatamente quando alterna entre baixando, pausado e ocioso. Os comandos chegam nos tópicos de comando do tópico base; o histórico lista cada um.",
  "settings.mqtt.test.hint":
    "Conecta ao broker com um ID de cliente próprio e não publica nada.",
  "settings.mqtt.trigger.connection": "Conexão",
  "settings.mqtt.trigger.command": "Comando",
  "settings.mqtt.action.connected": "Conectado",
  "settings.mqtt.action.disconnected": "Não conectado",
  "settings.mqtt.action.pause": "Pausar (botão)",
  "settings.mqtt.action.resume": "Retomar (botão)",
  "settings.mqtt.action.downloads": "Chave dos downloads",
  "settings.mqtt.action.limit": "Limite de velocidade (KiB/s)",
  "settings.mqtt.action.limitPercent":
    "Limite de velocidade (parcela da linha)",
  "settings.mqtt.field.url.label": "Endereço do broker",
  "settings.mqtt.field.url.help":
    "O esquema é mqtt, mqtts (TLS), ws ou wss. A porta padrão é 1883 para mqtt, 8883 para mqtts, 80 para ws e 443 para wss.",
  "settings.mqtt.field.username.label": "Nome de usuário",
  "settings.mqtt.field.password.label": "Senha",
  "settings.mqtt.field.password.help":
    "Guardada protegida; nunca é exibida novamente.",
  "settings.mqtt.field.clientId.label": "ID do cliente",
  "settings.mqtt.field.clientId.help": "Deve ser único no broker.",
  "settings.mqtt.field.baseTopic.label": "Tópico base",
  "settings.mqtt.field.baseTopic.help":
    "O estado vai para <base>/state, os comandos para <base>/command/..., a disponibilidade para <base>/availability.",
  "settings.mqtt.field.discovery.label": "Mensagens de descoberta",
  "settings.mqtt.field.discovery.help":
    "Publica configurações de entidades retidas no formato de descoberta MQTT, para que um sistema de automação residencial encontre sozinho os sensores, a chave e o limite de velocidade.",
  "settings.mqtt.field.discoveryPrefix.label": "Prefixo de descoberta",
  "settings.mqtt.field.discoveryPrefix.help":
    "O prefixo de descoberta do seu sistema de automação residencial.",
  "settings.mqtt.field.qos.label": "QoS",
  "settings.mqtt.field.retain.label": "Reter as mensagens de estado",
  "settings.mqtt.field.retain.help":
    "Mantém o último estado no broker para que um novo assinante o veja imediatamente.",
  "settings.mqtt.field.interval.label": "Publicar a cada",
  "settings.mqtt.field.interval.help":
    "O estado também é publicado imediatamente quando alterna entre baixando, pausado e ocioso.",
  "settings.mqtt.field.tlsVerify.label": "Verificação do certificado TLS",
  "settings.mqtt.field.tlsVerify.help": "Vale para mqtts:// e wss://.",
  "settings.mqtt.field.tlsCaFile.label": "Arquivo do certificado da CA",
  "settings.mqtt.field.tlsCaFile.help":
    "Somente para um broker cujo certificado foi assinado por uma autoridade privada: um arquivo PEM com o certificado dessa autoridade.",
  "settings.mqtt.option.yes": "Sim",
  "settings.mqtt.option.no": "Não",
  "settings.mqtt.option.qos0": "0, no máximo uma vez",
  "settings.mqtt.option.qos1": "1, pelo menos uma vez",
  "settings.mqtt.option.qos2": "2, exatamente uma vez",
  "settings.mqtt.option.interval5": "5 segundos",
  "settings.mqtt.option.interval10": "10 segundos",
  "settings.mqtt.option.interval30": "30 segundos",
  "settings.mqtt.option.interval60": "60 segundos",
  "settings.mqtt.option.verify": "Verificar o certificado e o nome do host",
  "settings.mqtt.option.insecure": "Não verificar (não recomendado)",
  "settings.thirdParty.rule": "{action} quando {trigger}",
  "settings.thirdPartyCard.never": "Nunca",
  "settings.thirdPartyCard.error": "erro",
  "settings.thirdPartyCard.retrying": "{code} · tentando novamente {at}",
  "settings.thirdPartyCard.failed": "{code} · falhou {at}",
  "settings.thirdPartyCard.add.title": "Adicionar uma integração",
  "settings.thirdPartyCard.add.description":
    "Escolha o app com o qual o Gonzo deve conversar.",
  "settings.thirdPartyCard.toggleFailed": "Não foi possível alterar {name}",
  "settings.thirdPartyCard.test.reachable": "{name} está acessível",
  "settings.thirdPartyCard.test.reachableInfo": "{name} está acessível: {info}",
  "settings.thirdPartyCard.test.sent": "Evento de teste enviado para {name}",
  "settings.thirdPartyCard.test.body":
    "{ms} ms. Está no histórico de execuções.",
  "settings.thirdPartyCard.test.failed": "O teste de {name} falhou",
  "settings.thirdPartyCard.test.noAnswer": "Sem resposta.",
  "settings.thirdPartyCard.test.error": "Não foi possível testar {name}",
  "settings.thirdPartyCard.what": "as integrações",
  "settings.thirdPartyCard.title": "Integrações de terceiros",
  "settings.thirdPartyCard.sub":
    "Conecte os apps ao redor do Gonzo: ele os avisa quando um download está pronto ou chama qualquer URL. O Gonzo chama a API deles; nunca executa código.",
  "settings.thirdPartyCard.add": "Adicionar integração",
  "settings.thirdPartyCard.empty":
    "Nenhuma integração ainda. Adicione Sonarr, Plex, Jellyfin, Home Assistant ou um webhook personalizado para que um app aja quando uma tarefa terminar.",
  "settings.thirdPartyCard.caption": "Integrações",
  "settings.thirdPartyCard.col.name": "Nome",
  "settings.thirdPartyCard.col.does": "O que faz",
  "settings.thirdPartyCard.col.last": "Última execução",
  "settings.thirdPartyCard.col.on": "Ativa",
  "settings.thirdPartyCard.col.actions": "Ações",
  "settings.thirdPartyCard.enableAria": "Ativar {name}",
  "settings.thirdPartyCard.testAria": "Testar {name}",
  "settings.thirdPartyCard.editAria": "Editar {name}",
  "settings.thirdPartyRuns.queued": "Na fila para executar de novo.",
  "settings.thirdPartyRuns.connectionTest": "Teste de conexão",
  "settings.thirdPartyRuns.title": "Histórico de entregas",
  "settings.thirdPartyRuns.description":
    "Cada execução de uma ação, uma linha por tentativa, as mais recentes primeiro",
  "settings.thirdPartyRuns.footerNote":
    "Os endereços mostram apenas o host e o caminho; tokens, parâmetros de consulta e segredos nunca são guardados.",
  "settings.thirdPartyRuns.filter.integration": "Integração",
  "settings.thirdPartyRuns.filter.allIntegrations": "Todas as integrações",
  "settings.thirdPartyRuns.filter.trigger": "Gatilho",
  "settings.thirdPartyRuns.filter.allTriggers": "Todos os gatilhos",
  "settings.thirdPartyRuns.filter.result": "Resultado",
  "settings.thirdPartyRuns.filter.allResults": "Todos os resultados",
  "settings.thirdPartyRuns.empty.filtered":
    "Nenhuma execução corresponde a estes filtros.",
  "settings.thirdPartyRuns.empty.none":
    "Nenhuma integração foi executada ainda.",
  "settings.thirdPartyRuns.caption": "Execuções de integrações",
  "settings.thirdPartyRuns.col.when": "Quando",
  "settings.thirdPartyRuns.col.app": "App",
  "settings.thirdPartyRuns.col.trigger": "Gatilho",
  "settings.thirdPartyRuns.col.action": "Ação",
  "settings.thirdPartyRuns.col.request": "Requisição",
  "settings.thirdPartyRuns.col.result": "Resultado",
  "settings.thirdPartyRuns.col.took": "Duração",
  "settings.thirdPartyRuns.col.attempt": "Tentativa",
  "settings.thirdPartyRuns.col.actions": "Ações",
  "settings.thirdPartyRuns.signed": "assinada",
  "settings.thirdPartyRuns.detailsAria": "Detalhes da execução de {time}",
  "settings.thirdPartyRuns.details": "Detalhes",
  "settings.thirdPartyRuns.rerunAria": "Executar de novo para {name}",
  "settings.thirdPartyRuns.rerun": "Executar de novo",
  "settings.thirdPartyRuns.requestBody": "Corpo da requisição",
  "settings.thirdPartyRuns.response": "Resposta",
  "settings.thirdPartyRuns.none": "(nenhum)",
  "settings.thirdPartyRuns.loadMore": "Carregar mais",
  "settings.keys.main.label": "Chave de API completa",
  "settings.keys.main.what":
    "Acesso total: fila, histórico, adicionar, remover",
  "settings.keys.main.aria": "Chave de API",
  "settings.keys.nzb.label": "Chave NZB",
  "settings.keys.nzb.what":
    "Somente adicionar; segura para indexadores e extensões de navegador",
  "settings.keys.nzb.aria": "Chave NZB",
  "settings.keys.showFailed": "Não foi possível mostrar a chave {scope}",
  "settings.keys.copied": "Chave copiada",
  "settings.keys.copyFailed": "Não foi possível copiar",
  "settings.keys.copyFailed.body": "Mostre a chave e copie-a manualmente.",
  "settings.keys.regenerated": "A {label} foi regenerada",
  "settings.keys.regenerated.body":
    "Atualize todas as ferramentas que usavam a antiga.",
  "settings.keys.regenerateFailed": "Não foi possível regenerar a chave",
  "settings.keys.regenerate.title": "Regenerar a {label}?",
  "settings.keys.regenerate.button": "Regenerar chave",
  "settings.keys.regenerate.body":
    "A chave atual deixa de funcionar imediatamente. Toda ferramenta que a usa precisa receber a nova chave.",
  "settings.keys.unknownLabel": "Chave {scope}",
  "settings.keys.reveal": "Revelar {name}",
  "settings.keys.hide": "Ocultar {name}",
  "settings.keys.copy": "Copiar {name}",
  "settings.keys.regenerate": "Regenerar {name}",
  "settings.thirdPartyEditor.secret.stored": "Segredo {name} guardado",
  "settings.thirdPartyEditor.secret.stored.body":
    "Refira-se a ele em um cabeçalho como {ref}.",
  "settings.thirdPartyEditor.secret.deleteFailed":
    "Não foi possível excluir {name}",
  "settings.thirdPartyEditor.secret.legend": "Segredos para cabeçalhos",
  "settings.thirdPartyEditor.secret.hint":
    "Refira-se a um em um cabeçalho como {ref}. Os valores são guardados e nunca exibidos novamente.",
  "settings.thirdPartyEditor.secret.usedHere": "usado por este webhook",
  "settings.thirdPartyEditor.secret.usedBy":
    "usado por {count, plural, one {# webhook} other {# webhooks}}",
  "settings.thirdPartyEditor.secret.unused": "não usado",
  "settings.thirdPartyEditor.secret.deleteAria": "Excluir o segredo {name}",
  "settings.thirdPartyEditor.secret.name": "Nome do segredo",
  "settings.thirdPartyEditor.secret.value": "Valor do segredo",
  "settings.thirdPartyEditor.secret.store": "Guardar segredo",
  "settings.thirdPartyEditor.field.stored":
    "Guardado. Digite um novo valor para substituí-lo.",
  "settings.thirdPartyEditor.field.optional": "Opcional.",
  "settings.thirdPartyEditor.title.add": "Adicionar {app}",
  "settings.thirdPartyEditor.title.edit": "Editar {app} · {name}",
  "settings.thirdPartyEditor.added": "Integração adicionada",
  "settings.thirdPartyEditor.saved": "Integração salva",
  "settings.thirdPartyEditor.deleted": "{name} excluída",
  "settings.thirdPartyEditor.saveFailed":
    "Não foi possível salvar a integração",
  "settings.thirdPartyEditor.name": "Nome",
  "settings.thirdPartyEditor.method": "Método",
  "settings.thirdPartyEditor.method.get":
    "Envia os campos do payload como parâmetros de consulta",
  "settings.thirdPartyEditor.signing": "Segredo de assinatura (HMAC-SHA256)",
  "settings.thirdPartyEditor.signing.hint":
    "Enviado como X-Gonzo-Signature: sha256=…",
  "settings.thirdPartyEditor.categories": "Somente estas categorias",
  "settings.thirdPartyEditor.categories.hint":
    "Deixe vazio para todas as categorias.",
  "settings.thirdPartyEditor.triggers": "Gatilhos",
  "settings.thirdPartyEditor.rules.legend": "Quando isto acontecer, faça isto",
  "settings.thirdPartyEditor.rules.none":
    "Nenhum gatilho. Adicione um para fazer {app} agir.",
  "settings.thirdPartyEditor.rules.action": "Ação {n}",
  "settings.thirdPartyEditor.rules.trigger": "Gatilho {n}",
  "settings.thirdPartyEditor.rules.remove": "Remover a regra {n}",
  "settings.thirdPartyEditor.rules.calls": "Chama",
  "settings.thirdPartyEditor.rules.add": "Adicionar um gatilho",
  "settings.thirdPartyEditor.headers": "Cabeçalhos",
  "settings.thirdPartyEditor.headers.hint":
    "Um por linha, Nome: valor. Um valor pode ser {ref}.",
  "settings.thirdPartyEditor.payload": "Modelo de payload (opcional)",
  "settings.thirdPartyEditor.payload.hint":
    "Deixe vazio para enviar o JSON padrão mostrado abaixo.",
  "settings.thirdPartyEditor.payload.title": "payload · {event}",
  "settings.thirdPartyEditor.testConnection": "Testar conexão",
  "settings.thirdPartyEditor.test.custom": "Envia um evento de exemplo.",
  "settings.thirdPartyEditor.test.reads": "Lê {call}; não altera nada.",
  "settings.thirdPartyEditor.docs": "Documentação da API do {app}",
  "settings.thirdPartyEditor.result.connected": "Conectado",
  "settings.thirdPartyEditor.result.connectedInfo": "Conectado · {info}",
  "settings.thirdPartyEditor.result.sent": "Enviado",
  "settings.thirdPartyEditor.result.failed": "O teste falhou",
  "settings.thirdPartyEditor.result.works":
    "O endereço e as credenciais funcionam.",
  "settings.thirdPartyEditor.result.eventSent":
    "Um evento de teste foi enviado.",
  "settings.usersBox.role.user":
    "Usuário: adiciona e gerencia os próprios downloads",
  "settings.usersBox.badge.user": "Usuário",
  "settings.usersBox.categories": "Categorias que ele pode usar",
  "settings.usersBox.categories.hint":
    "Os downloads vão para a pasta da categoria dele, então você decide onde terminam os arquivos de um usuário.",
  "settings.usersBox.categories.default": "Sem categoria (o padrão)",
  "settings.usersBox.categories.none":
    "Sem nenhuma marcada, este usuário não pode adicionar um download.",
  "settings.usersBox.categoriesCount":
    "{count, plural, =0 {Nenhuma categoria} one {# categoria} other {# categorias}}",
  "settings.quota.title": "Franquia de download",
  "settings.quota.sub":
    "Bytes que um usuário pode baixar em um dia, semana ou mês, contados em {zone}. Uma tarefa que não caberia fica na fila e é retida com o motivo; ela começa quando a franquia renova ou quando você libera a retenção. O peso define a parcela de turnos de um usuário quando a ordem da fila é por usuário.",
  "settings.quota.what": "as franquias de download",
  "settings.quota.mine": "Sua franquia de download",
  "settings.quota.mineSub":
    "O que você baixou neste período. Suas tarefas são retidas quando ela se esgota.",
  "settings.quota.mineFigures":
    "Peso de prioridade {weight}, tarefas ao mesmo tempo: {jobs}.",
  "settings.quota.daysAria": "Bytes baixados em cada um dos últimos 30 dias",
  "settings.quota.period": "Renova a cada",
  "settings.quota.period.day": "Dia",
  "settings.quota.period.week": "Semana",
  "settings.quota.period.month": "Mês",
  "settings.quota.per.day": "por dia",
  "settings.quota.per.week": "por semana",
  "settings.quota.per.month": "por mês",
  "settings.quota.allowanceGb": "Franquia (GB)",
  "settings.quota.jobsAtOnce": "Tarefas ao mesmo tempo",
  "settings.quota.weight": "Peso de prioridade (1 a 100)",
  "settings.quota.none": "Nenhuma",
  "settings.quota.noLimit": "Sem limite",
  "settings.quota.noAllowance": "Sem franquia: os downloads não são limitados.",
  "settings.quota.usedOf": "{used} de {total} {per}",
  "settings.quota.renews": "Renova {when}.",
  "settings.quota.held": "Retida",
  "settings.quota.lifted": "Retenção liberada",
  "settings.quota.badAllowance":
    "Digite a franquia como um número de gigabytes, ou deixe vazio para nenhuma.",
  "settings.quota.badJobs": "Digite um número de tarefas de 0 a 1000.",
  "settings.quota.badWeight": "Digite um peso de 1 a 100.",
  "settings.quota.saved": "Franquia de {name} salva",
  "settings.quota.liftedToast": "Retenção de {name} liberada neste período",
  "settings.quota.restoredToast": "Retenção de {name} restaurada",
  "settings.quota.groupFor": "Franquia de download de {name}",
  "settings.quota.save": "Salvar {name}",
  "settings.quota.lift": "Liberar a retenção de {name}",
  "settings.quota.restore": "Restaurar a retenção de {name}",
  "settings.quota.remove": "Remover os limites de {name}",
  "settings.webhooks.event.debridPremium": "Premium do debrid terminando",
  "settings.webhooks.event.seedingGoal": "Meta de semeadura atingida",
  "settings.webhooks.event.killSwitch": "Kill switch de torrents",
  "settings.webhooks.event.sourceDown": "Fonte fora do ar ou recuperada",
} satisfies Record<keyof typeof settingsC, string>;
