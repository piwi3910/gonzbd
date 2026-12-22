import type { sorting } from "../en/sorting.ts";

// Brazilian Portuguese. Typed against the English keys: a key missing here fails tsc.
export const ptBRSorting = {
  "settings.panes.sorting": "Organização",
  "settings.sorting.what": "os organizadores",
  "settings.sorting.title": "Organização",
  "settings.sorting.sub":
    "Posicione e renomeie downloads concluídos de séries e filmes por um formato, dentro da pasta da categoria. O primeiro organizador da lista que se aplica a uma tarefa decide. Sem organizador, as tarefas são publicadas em uma pasta com o próprio nome, como estão.",
  "settings.sorting.add": "Adicionar organizador",
  "settings.sorting.empty":
    "A organização está desligada. Adicione um organizador, como {format}, para uma categoria.",
  "settings.sorting.table.aria": "Organizadores, na ordem em que são testados",
  "settings.sorting.col.order": "Ordem",
  "settings.sorting.col.sorter": "Organizador",
  "settings.sorting.col.categories": "Categorias",
  "settings.sorting.col.kinds": "Tipos",
  "settings.sorting.col.on": "Ativo",
  "settings.sorting.col.actions": "Ações",
  "settings.sorting.alsoApi": "Também tarefas da API",
  "settings.sorting.renames": "Renomeia arquivos de {size} ou mais",
  "settings.sorting.enable.aria": "Ativar {name}",
  "settings.sorting.moveUp.aria": "Mover {name} para cima",
  "settings.sorting.moveDown.aria": "Mover {name} para baixo",
  "settings.sorting.edit.aria": "Editar {name}",
  "settings.sorting.toggleFailed": "Não foi possível alterar {name}",
  "settings.sorting.orderFailed": "Não foi possível alterar a ordem",
  "settings.sorting.everyKind": "Todos os tipos",
  "settings.sorting.everyCategory": "Todas as categorias",
  "settings.sorting.defaultCategory": "Padrão",
  "settings.sorting.type.tv": "Episódios de séries",
  "settings.sorting.type.tv.hint": "Show.S02E05 ou uma temporada",
  "settings.sorting.type.date": "Episódios com data",
  "settings.sorting.type.date.hint": "Show.2021.03.07",
  "settings.sorting.type.movie": "Filmes",
  "settings.sorting.type.movie.hint": "Title.2020.1080p",
  "settings.sorting.type.unknown": "Outros nomes",
  "settings.sorting.type.unknown.hint": "Nenhuma série ou filme encontrado",
  "settings.sorting.skip.disabled": "desligado",
  "settings.sorting.skip.category": "outra categoria",
  "settings.sorting.skip.type": "outro tipo de lançamento",
  "settings.sorting.skip.api": "ignora tarefas adicionadas por uma API",
  "settings.sorting.skip.line": "{name}: {reason}",
  "settings.sorting.format.title": "Formato",
  "settings.sorting.format.sub":
    "Um formato é um caminho dentro da pasta da categoria. Um formato que termina em .%ext ou %fn renomeia o maior arquivo e os arquivos que o acompanham; qualquer outro apenas coloca os arquivos em suas pastas. Vários episódios em uma tarefa (uma temporada) são nomeados um a um quando o nome do arquivo contém %e ou %0e. Um nome já usado recebe um número, nada é sobrescrito.",
  "settings.sorting.tokens.aria": "Tokens de um formato",
  "settings.sorting.col.token": "Token",
  "settings.sorting.col.meaning": "Significa",
  "settings.sorting.token.title":
    "Título da série ou do filme, com iniciais maiúsculas",
  "settings.sorting.token.titleAsWritten": "Título como escrito",
  "settings.sorting.token.year": "Ano",
  "settings.sorting.token.decade": "Década: 10 ou 2010",
  "settings.sorting.token.season": "Temporada: 2 ou 02",
  "settings.sorting.token.episode": "Episódio: 5 ou 05, vários como 5-6",
  "settings.sorting.token.episodeTitle": "Título do episódio",
  "settings.sorting.token.airDate": "Mês e dia da exibição",
  "settings.sorting.token.resolution": "Resolução, como 1080p",
  "settings.sorting.token.jobName": "Nome da tarefa",
  "settings.sorting.token.fileName": "Nome do arquivo, sem a extensão",
  "settings.sorting.token.extension": "Extensão do arquivo",
  "settings.sorting.token.lower": "Minúsculas para o texto dentro",
  "settings.sorting.editor.addTitle": "Adicionar organizador",
  "settings.sorting.editor.editTitle": "Editar organizador · {name}",
  "settings.sorting.editor.added": "Organizador adicionado",
  "settings.sorting.editor.saved": "Organizador salvo",
  "settings.sorting.editor.deleted": "{name} excluído",
  "settings.sorting.editor.deleted.body":
    "Os arquivos que foram organizados continuam onde estão.",
  "settings.sorting.editor.saveFailed": "Não foi possível salvar o organizador",
  "settings.sorting.editor.deleteConfirm": "Excluir o organizador",
  "settings.sorting.editor.namePlaceholder": "Séries de TV",
  "settings.sorting.editor.format": "Formato",
  "settings.sorting.editor.format.hint":
    "O caminho dentro da pasta da categoria. Termine com .%ext para renomear o maior arquivo; caso contrário, os arquivos apenas são movidos para as pastas.",
  "settings.sorting.editor.minSize": "Renomear arquivos de pelo menos (MB)",
  "settings.sorting.editor.minSize.hint":
    "Arquivos menores são movidos, nunca renomeados",
  "settings.sorting.editor.label": "Rótulo para arquivos em várias partes",
  "settings.sorting.editor.label.hint":
    "Adicionado ao nome de cada parte, %1 é o número dela",
  "settings.sorting.editor.kinds": "Tipos de lançamento",
  "settings.sorting.editor.needCategory":
    "Escolha uma categoria ou todas as categorias",
  "settings.sorting.editor.needKind":
    "Escolha um tipo de lançamento ou todos os tipos",
  "settings.sorting.editor.includeApi":
    "Organizar também tarefas adicionadas pela API",
  "settings.sorting.editor.includeApi.note":
    "Desligado, uma tarefa que outro app adiciona pela API do SABnzbd ou pela API nativa fica como está. Uma tarefa adicionada aqui, pela pasta monitorada ou por um feed, é sempre organizada quando um organizador se aplica.",
  "settings.sorting.preview.title": "Prévia",
  "settings.sorting.preview.sub.draft":
    "Mostra o formato que você está editando, não os organizadores salvos.",
  "settings.sorting.preview.sub":
    "Digite o nome de uma tarefa para ver o organizador que a assume e o caminho que seus arquivos recebem. Nada é movido.",
  "settings.sorting.preview.jobName": "Nome da tarefa",
  "settings.sorting.preview.category": "Categoria",
  "settings.sorting.preview.noCategory": "Padrão (sem categoria)",
  "settings.sorting.preview.viaApi": "A tarefa foi adicionada por uma API",
  "settings.sorting.preview.readsAs": "O nome é lido como",
  "settings.sorting.preview.sorter": "Organizador",
  "settings.sorting.preview.beingEdited": "O formato em edição",
  "settings.sorting.preview.noneTakes": "Nenhum se aplica",
  "settings.sorting.preview.path": "Caminho na pasta da categoria",
  "settings.sorting.preview.asIs":
    "A tarefa é publicada como está, em uma pasta com o próprio nome.",
  "settings.sorting.preview.renamed":
    "O maior arquivo é renomeado para isto; os arquivos que o acompanham o seguem.",
  "settings.sorting.preview.moved":
    "Os arquivos mantêm os nomes e são movidos para esta pasta.",
  "settings.sorting.read.title": "“{title}”",
  "settings.sorting.read.season": "temporada {season}",
  "settings.sorting.read.seasonEpisode":
    "temporada {season}, episódio {episodes}",
  "settings.sorting.read.episodeTitle": "título do episódio “{title}”",
  "settings.importPage.kind.sorter": "Organizador",
  "settings.importReview.count.sorter":
    "{count, plural, one {# organizador} other {# organizadores}}",
  "settings.importReview.sort.title": "Organização",
  "settings.importReview.sort.sub":
    "Os organizadores do SABnzbd viram organizadores aqui, na mesma ordem. Aqui um organizador deixa em paz as tarefas que outro app adiciona por uma API, a menos que você ative isso para ele.",
  "settings.importReview.sort.aria": "Organizadores no arquivo",
  "settings.importReview.sort.import.aria": "Importar organizador {name}",
  "settings.importReview.sort.alreadyHere.fallback": "um organizador",
} satisfies Record<keyof typeof sorting, string>;
