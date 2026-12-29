import type { importMessages } from "../en/importMessages.ts";

// pt-BR. Typed against the English keys: a key missing here fails tsc.
export const ptBRImportMessages = {
  "importMsg.already_rolled_back": "Esta importação já foi revertida.",
  "importMsg.backup_failed":
    "O backup feito antes da importação falhou, então nada foi importado.",
  "importMsg.bad_choice": "Essa escolha não é válida.",
  "importMsg.bad_json": "A solicitação não é um JSON válido.",
  "importMsg.category_differs":
    "Já existe aqui uma categoria {existing} com configurações diferentes ({fields}); a importação as substitui.",
  "importMsg.category_dir_dropped":
    "A pasta da categoria {name} fica fora da pasta de downloads concluídos, então a categoria é importada sem pasta.",
  "importMsg.folder_differs":
    "A pasta «{role}» aqui é {current}; a importação a altera.",
  "importMsg.folder_nested":
    "A pasta «{role}» não foi alterada: a pasta de downloads incompletos e a de concluídos não podem ficar uma dentro da outra.",
  "importMsg.folder_unusable":
    "A pasta «{role}» {path} não existe aqui ou não pode ser gravada, então não é importada.",
  "importMsg.folders_unavailable":
    "Pastas não podem ser importadas aqui, então a pasta «{role}» continua como está.",
  "importMsg.history_not_imported": "O histórico não é importado.",
  "importMsg.item_invalid":
    "Este item ({kind}) não pode ser importado: o valor de {field} não é válido.",
  "importMsg.item_unsupported": "Este item não pode ser importado.",
  "importMsg.key_differs":
    "Outra chave de API para {scope} está em uso aqui; a importação a substitui.",
  "importMsg.no_import": "Não há importação para reverter.",
  "importMsg.no_snapshot":
    "A cópia de reversão desta importação não está mais disponível.",
  "importMsg.not_latest":
    "Somente a importação mais recente pode ser revertida.",
  "importMsg.not_recognised": "Isto não parece um arquivo do {client}.",
  "importMsg.not_selected": "Não selecionado.",
  "importMsg.not_settings":
    "Um {kind} não é uma configuração. Somente configurações são importadas.",
  "importMsg.partial_not_imported": "Downloads parciais não são importados.",
  "importMsg.queue_not_imported": "A fila não é importada.",
  "importMsg.reload_failed":
    "Os servidores importados foram salvos, mas ainda não puderam ser carregados.",
  "importMsg.same_as_existing": "Já é igual aqui ({existing}).",
  "importMsg.script_never_run": "Scripts nunca são importados nem executados.",
  "importMsg.server_differs":
    "Um servidor {existing} com este endereço e usuário difere em {fields}; a importação substitui essas configurações.",
  "importMsg.setting_not_supported":
    "{name} não tem equivalente aqui e não é importado.",
  "importMsg.new_key_needed":
    "A senha do login web de {user} não pode ser importada. Crie aqui uma nova chave de API para os aplicativos que a usavam.",
  "importMsg.port_fixed":
    "A porta de escuta é fixada pelo ambiente deste servidor, por isso não é alterada.",
  "importMsg.setting_differs":
    "Aqui está em uso outro valor ({current}); a importação o substitui.",
  "importMsg.too_many_items": "O arquivo contém mais de {limit} configurações.",
  "importMsg.torrents_not_imported":
    "Torrents, com ou sem dados de retomada, não são importados.",
  "importMsg.encrypted_not_imported":
    "O JDownloader guarda isto criptografado. Nunca é descriptografado, então digite-o aqui manualmente.",
  "importMsg.value_clamped":
    "O valor {from} de {name} é maior que o permitido aqui; {to} será usado.",
  "importMsg.unknown_client":
    "Não é possível importar configurações deste cliente.",
  "importMsg.unknown_item": "Esse item não está na prévia.",
  "importMsg.unknown_token":
    "A prévia expirou ou é desconhecida. Envie o arquivo novamente.",
  "importMsg.upload_format":
    "Envie o arquivo de configurações como dados de formulário multipart no campo «file».",
  "importMsg.upload_invalid": "O envio não contém dados de formulário válidos.",
  "importMsg.upload_no_file": "O envio não contém nenhum arquivo.",
  "importMsg.upload_unreadable":
    "Não foi possível ler o envio. Arquivos maiores que {limit} são recusados.",
} satisfies Record<keyof typeof importMessages, string>;
