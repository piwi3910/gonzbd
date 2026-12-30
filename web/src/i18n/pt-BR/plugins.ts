import type { plugins } from "../en/plugins.ts";

// Brazilian Portuguese. Typed against the English keys: a key missing here fails tsc.
export const ptBRPlugins = {
  "app.route.plugin": "Plugin",
  "settings.panes.group.plugins": "Configurações de plugins",
  "plugins.frame.failed": "Não foi possível carregar a página do plugin.",
  "plugins.page.loading": "Carregando a página do plugin",
  "plugins.page.eyebrow": "Plugin",
  "plugins.page.title": "Página do plugin",
  "plugins.page.frameTitle": "{title}, do plugin {plugin}",
  "plugins.page.missing.title": "Esta página de plugin não está disponível",
  "plugins.page.missing.body":
    "O plugin está desativado, foi removido ou não tem esta página.",
  "plugins.page.missing.back": "Voltar para a visão geral",
  "plugins.panel.aria": "{title}, do plugin {plugin}",
  "plugins.panel.by": "Plugin: {plugin}",
  "plugins.settings.what": "as configurações de {plugin}",
  "plugins.settings.save": "Salvar configurações",
  "plugins.settings.saved": "Configurações do plugin salvas",
  "plugins.settings.nothingToSave": "Nada foi alterado",
  "plugins.settings.footerNote":
    "{plugin} guarda estes valores em seu próprio armazenamento. Segredos nunca são exibidos novamente e são protegidos nos backups.",
  "plugins.settings.defaultSub": "Configurações deste plugin.",
  "plugins.settings.off.title": "Este plugin está desativado",
  "plugins.settings.off.body":
    "Você pode preencher as configurações de {plugin} agora; ele as usará quando for ativado.",
  "plugins.settings.secretSet": "Salvo. Digite para substituir.",
  "plugins.settings.clearSecret": "Limpar",
  "plugins.settings.none": "Nenhum",
  "plugins.settings.listHint": "Uma entrada por linha",
  "plugins.settings.missing.title": "Este plugin não tem configurações",
  "plugins.settings.missing.body":
    "O plugin foi removido ou o formulário de configurações dele não existe mais.",
  "plugins.settings.error.required": "Este campo é obrigatório.",
  "plugins.settings.error.tooLong": "No máximo {max} caracteres.",
  "plugins.settings.error.pattern": "Isto não tem o formato esperado.",
  "plugins.settings.error.number": "Digite um número.",
  "plugins.settings.error.whole": "Digite um número inteiro.",
  "plugins.settings.error.min": "No mínimo {min}.",
  "plugins.settings.error.max": "No máximo {max}.",
  "plugins.settings.error.items": "No máximo {max} entradas.",
} satisfies Record<keyof typeof plugins, string>;
