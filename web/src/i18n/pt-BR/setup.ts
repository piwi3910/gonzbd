import type { setup } from "../en/setup.ts";

// Brazilian Portuguese. Typed against the English keys: a key missing here fails tsc.
export const ptBRSetup = {
  "setup.pill.account": "Conta",
  "setup.pill.server": "Servidor",
  "setup.pill.storage": "Armazenamento",
  "setup.pill.apps": "Apps",
  "setup.pill.done": "Concluído",
  "setup.loadFailed": "Não foi possível carregar a configuração inicial",
  "setup.continue": "Continuar",
  "setup.skipForNow": "Pular por enquanto",
  "setup.server.import.title": "Vindo do SABnzbd?",
  "setup.server.import.body":
    "Envie o sabnzbd.ini para importar todos os servidores com suas credenciais. Você verá uma prévia antes de qualquer coisa ser salva.",
  "setup.server.import.upload": "Enviar sabnzbd.ini",
  "setup.server.host": "Host",
  "setup.server.port": "Porta",
  "setup.server.username": "Nome de usuário",
  "setup.server.password": "Senha",
  "setup.server.maxConns": "Máx. de conexões",
  "setup.server.maxConns.hint":
    "O limite do seu plano; o ajuste automático encontra o melhor número",
  "setup.server.tls": "TLS",
  "setup.server.tls.hint": "Validar o certificado",
  "setup.server.added": "Um servidor foi adicionado e testado",
  "setup.server.addedHint":
    "Você pode adicionar mais servidores, servidores de reserva e contas de bloco na tela Servidores.",
  "setup.server.testing": "Testando…",
  "setup.server.testContinue": "Testar e continuar",
  "setup.storage.categoryNameRequired": "Dê um nome à categoria.",
  "setup.storage.incomplete": "Pasta de incompletos",
  "setup.storage.complete": "Pasta de concluídos",
  "setup.storage.lead":
    "O gonzbd verifica se consegue gravar nas duas pastas e quanto espaço elas têm. A verificação não cria nem grava nada.",
  "setup.storage.checkFailed": "Não foi possível verificar as pastas",
  "setup.storage.categories": "Categorias",
  "setup.storage.categoriesLead":
    "Uma categoria guarda os downloads concluídos em uma pasta própria. O app que adiciona seus downloads envia a sua, então adicione as que você usa, por exemplo tv e movies.",
  "setup.storage.noCategory": "Nenhuma categoria ainda.",
  "setup.storage.category": "Categoria",
  "setup.storage.category.placeholder": "tv",
  "setup.storage.folder": "Pasta",
  "setup.apps.lead":
    "Outras ferramentas acessam o gonzbd por meio da API dele. Na ferramenta, adicione um cliente de download com este endereço e sua chave de API completa (ela está no painel Acesso à API das Configurações). Escolha SABnzbd como tipo de cliente de download na outra ferramenta.",
  "setup.apps.hostPort": "Host e porta",
  "setup.apps.apiKey": "Chave de API",
  "setup.apps.showKey": "Mostrar a chave de API",
  "setup.apps.connected": "Um cliente está conectado",
  "setup.apps.connectedBody":
    "{client} chamou a API com a chave de API completa.",
  "setup.apps.waiting":
    "Aguardando a primeira chamada à API. Esta página percebe isso sozinha.",
  "setup.done.ready":
    "Tudo pronto para baixar. Tudo aqui pode ser alterado depois nas Configurações.",
  "setup.done.readyNamed":
    "{username}, tudo pronto para baixar. Tudo aqui pode ser alterado depois nas Configurações.",
  "setup.done.stepDone": "Concluído",
  "setup.done.stepSkipped": "Ignorado",
  "setup.done.stepNotDone": "Não concluído",
  "setup.done.open": "Abrir o painel",
  "setup.account.exists": "A conta de administrador existe",
  "setup.account.signedInAs": "Você entrou como {username}.",
  "setup.account.body": "As chaves são gerenciadas em Configurações, Usuários.",
  "setup.title.account": "Sua conta de administrador",
  "setup.title.server": "Adicione seu primeiro servidor Usenet",
  "setup.title.storage": "Verifique as pastas e adicione categorias",
  "setup.title.apps": "Conecte um app",
  "setup.title.done": "Está tudo pronto",
  "setup.main.free": "{size} livres",
  "setup.main.firstRun": "Primeira execução",
  "setup.main.heading": "Configure o gonzbd em cerca de dois minutos",
  "setup.main.intro":
    "Traga uma configuração do SABnzbd e quase tudo isto é preenchido sozinho: servidores, chaves, categorias e caminhos. Filas e histórico não são importados.",
  "setup.main.stateFolder": "Pasta de estado",
  "setup.main.step": "Etapa {step} de {total}",
  "setup.main.skipSetup": "Pular configuração",
  "setup.main.loading": "Carregando a configuração inicial…",
} satisfies Record<keyof typeof setup, string>;
