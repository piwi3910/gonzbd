import type { failureReasons } from "../en/failureReasons.ts";

// Brazilian Portuguese. Typed against the English keys: a key missing here fails tsc.
export const ptBRFailureReasons = {
  "history.reason.intake.fetch_failed":
    "Não foi possível buscar o NZB a partir da URL.",
  "history.reason.intake.nzb_invalid":
    "O NZB não é válido ou usa algo que o gonzbd não suporta.",
  "history.reason.intake.nzb_empty": "O NZB não lista nenhum arquivo.",
  "history.reason.intake.nzb_too_large":
    "O NZB é maior que o limite de tamanho.",
  "history.reason.intake.duplicate":
    "Já existe um download com o mesmo conteúdo ou nome: {original}.",
  "history.reason.download.articles_missing":
    "{missing} de {total} artigos estão ausentes em todos os servidores, e nenhum dado de recuperação os cobre.",
  "history.reason.download.health_check":
    "A verificação de integridade antes do download encontrou apenas cerca de {percent}% dos artigos nos servidores.",
  "history.reason.download.cannot_complete":
    "{missing} de {total} artigos estão ausentes em todos os servidores, então a tarefa não pode ser concluída e foi interrompida antes.",
  "history.reason.download.nzb_gaps":
    "O NZB não tem alguns artigos, ou os arquivos são menores que o declarado, então a saída teria lacunas.",
  "history.reason.download.past_retention":
    "O lançamento é mais antigo que a retenção de todos os servidores.",
  "history.reason.download.server_auth":
    "Um servidor recusou o login, então os artigos não puderam ser buscados: {servers}.",
  "history.reason.download.servers_unavailable":
    "Servidores estavam inacessíveis, então os artigos não puderam ser buscados: {servers}.",
  "history.reason.download.disk_full":
    "O disco está cheio ou não permite gravação durante o download.",
  "history.reason.download.failed": "O download parou com um erro.",
  "history.reason.download.checksum_mismatch":
    "O arquivo baixado não corresponde ao seu checksum, então nada foi publicado.",
  "history.reason.verify.failed": "A verificação dos arquivos baixados falhou.",
  "history.reason.repair.insufficient":
    "{bad} blocos estão danificados ou ausentes, mas existem apenas {available} blocos de recuperação.",
  "history.reason.repair.failed": "O reparo PAR2 falhou.",
  "history.reason.repair.par2_invalid":
    "Os arquivos PAR2 são inválidos, então os arquivos não podem ser verificados nem reparados.",
  "history.reason.unpack.password_wrong":
    "A senha do arquivo compactado está incorreta.",
  "history.reason.unpack.password_missing":
    "O arquivo compactado precisa de uma senha.",
  "history.reason.unpack.encrypted":
    "O arquivo compactado está criptografado e nenhuma senha conhecida o abre.",
  "history.reason.unpack.crc":
    "O arquivo compactado está danificado (erro de checksum).",
  "history.reason.unpack.volume_missing":
    "Falta um volume do arquivo compactado: {name}.",
  "history.reason.unpack.unsupported":
    "O formato ou o método do arquivo compactado não é suportado.",
  "history.reason.unpack.limit":
    "O arquivo compactado é maior do que os limites de extração permitem.",
  "history.reason.unpack.no_files":
    "Os arquivos compactados não contêm nenhum arquivo.",
  "history.reason.unpack.disk_full":
    "O disco está cheio ou não permite gravação durante a extração.",
  "history.reason.unpack.unwanted_extension":
    "Foi encontrado um arquivo com uma extensão indesejada.",
  "history.reason.unpack.failed": "A extração falhou.",
  "history.reason.publish.nothing": "Não há nada para publicar.",
  "history.reason.publish.plugin_refused":
    "Um plugin recusou a tarefa antes de ela ser publicada.",
  "history.reason.publish.plugin_emptied":
    "Um plugin removeu todos os arquivos, então não resta nada para publicar.",
  "history.reason.publish.sorter_failed":
    "Um organizador não conseguiu posicionar a saída.",
  "history.reason.publish.disk_full":
    "O disco está cheio ou não permite gravação durante a publicação.",
  "history.reason.publish.failed": "Não foi possível publicar a saída.",
  "history.reason.plugin.job_failed": "Um plugin fez a tarefa falhar.",
  "history.reason.system.interrupted":
    "O gonzbd parou ou reiniciou enquanto a tarefa estava em execução.",
  "history.reason.system.unknown": "A tarefa falhou.",
  "history.reason.user.cancelled": "Cancelada pelo usuário.",
} satisfies Record<keyof typeof failureReasons, string>;
