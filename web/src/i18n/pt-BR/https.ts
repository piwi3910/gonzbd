import type { https } from "../en/https.ts";

// Brazilian Portuguese. Typed against the English keys: a key missing here fails tsc.
export const ptBRHttps = {
  "https.title": "Certificado HTTPS",
  "https.description":
    "O Gonzo pode servir HTTPS por conta própria com um certificado gratuito do Let's Encrypt, para uma instalação sem proxy reverso. Um proxy reverso continua sendo a instalação habitual: deixe isto desativado se você já usa um.",
  "https.enable": "Servir HTTPS com um certificado",
  "https.enable.hint":
    "Desativado por padrão. Enquanto estiver desativado, o Gonzo não abre nenhuma porta extra e nunca contata uma autoridade certificadora.",
  "https.status": "Certificado",
  "https.state.off": "Desativado",
  "https.state.pending": "Aguardando o certificado",
  "https.state.issuing": "Solicitando o certificado",
  "https.state.ready": "Certificado instalado",
  "https.state.failed": "A última tentativa falhou",
  "https.nextAttempt": "Próxima tentativa: {when}",
  "https.cert.names": "Nomes no certificado",
  "https.cert.issuer": "Emitido por",
  "https.cert.expires": "Expira em",
  "https.domains": "Nomes de domínio",
  "https.domains.hint":
    "Um por linha. Um nome como *.example.com (um curinga) exige a prova por DNS.",
  "https.email": "E-mail (opcional)",
  "https.email.hint":
    "Para onde a autoridade certificadora envia os avisos de expiração.",
  "https.directory": "Autoridade certificadora",
  "https.directory.hint":
    "Teste primeiro o staging: ele tem limites bem mais folgados, mas os navegadores não confiam nos certificados dele.",
  "https.directory.production": "Let's Encrypt",
  "https.directory.staging": "Let's Encrypt staging (certificados de teste)",
  "https.directory.custom": "Outra autoridade: {url}",
  "https.listen": "Endereço HTTPS",
  "https.listen.hint":
    "Onde o Gonzo serve HTTPS, por exemplo :8443. Encaminhe a porta pública 443 para ele.",
  "https.challenge": "Prova do domínio",
  "https.challenge.hint":
    "HTTP exige que a porta pública 80 chegue ao Gonzo. DNS não precisa de porta de entrada e também permite nomes curinga.",
  "https.challenge.http": "HTTP (porta 80)",
  "https.challenge.dns": "DNS (sem porta de entrada)",
  "https.challengeListen": "Endereço extra para a prova HTTP",
  "https.challengeListen.hint":
    "Opcional, por exemplo :80. Vazio, só o endereço principal do Gonzo responde.",
  "https.dnsProvider": "Provedor de DNS",
  "https.provider.none": "Escolha um provedor",
  "https.provider.cloudflare": "Cloudflare",
  "https.provider.rfc2136": "Servidor de nomes RFC 2136",
  "https.dnsZone": "Zona DNS",
  "https.dnsZone.hint":
    "A zona que contém os nomes, como example.com. O Cloudflare a encontra quando está vazia; o RFC 2136 precisa dela.",
  "https.dnsServer": "Servidor de nomes",
  "https.dnsServer.hint":
    "Host ou host:porta que aceita atualizações; porta 53 por padrão.",
  "https.dnsKeyName": "Nome da chave TSIG",
  "https.dnsKeyAlgorithm": "Algoritmo TSIG",
  "https.dnsSecret.cloudflare": "Token de API do Cloudflare",
  "https.dnsSecret.rfc2136": "Segredo TSIG (base64)",
  "https.dnsSecret.hint":
    "Um segredo: é guardado à parte, nunca mais exibido e mascarado nos logs. Deixe os pontos como estão para manter o segredo guardado.",
  "https.save": "Salvar configurações de HTTPS",
  "https.saved": "Configurações de HTTPS salvas",
  "https.footerNote": "Uma alteração vale sem reiniciar",
  "https.loadFailed": "Não foi possível carregar as configurações de HTTPS",
  "https.confirm.title": "Ativar HTTPS?",
  "https.confirm.body":
    "O Gonzo pedirá à autoridade certificadora um certificado para os nomes acima e o renovará antes de expirar. Valem os termos de serviço da autoridade.",
  "https.confirm.termsLink": "Ler os termos de serviço",
  "https.confirm.customTerms":
    "Os termos de serviço são publicados pela autoridade por trás de {url}.",
  "https.confirm.terms": "Aceito os termos de serviço",
  "https.confirm.staging":
    "Primeira tentativa sugerida: o Let's Encrypt limita tentativas com falha na autoridade real. Use o staging até um certificado ser emitido e depois mude para a real.",
  "https.confirm.useStaging": "Ativar com staging",
  "https.confirm.turnOn": "Ativar HTTPS",
  "https.problem.directory_unreachable":
    "Não foi possível contatar a autoridade certificadora.",
  "https.problem.account_failed":
    "Não foi possível registrar a conta na autoridade certificadora.",
  "https.problem.order_failed":
    "A autoridade certificadora recusou o pedido de certificado.",
  "https.problem.challenge_failed":
    "A autoridade certificadora não conseguiu verificar o domínio.",
  "https.problem.finalize_failed": "O certificado não foi emitido.",
  "https.problem.store_failed":
    "Não foi possível guardar o certificado na pasta de estado.",
  "https.problem.rate_limited":
    "A autoridade certificadora pediu para tentar de novo mais tarde.",
  "https.problem.no_solver": "Este tipo de prova não está disponível.",
  "https.problem.dns_provider_failed":
    "O provedor de DNS {provider} recusou a atualização (status {status}): {detail}",
  "https.problem.listen_failed":
    "Não é possível escutar em {address}: {detail}",
  "https.problem.unknown": "A tentativa falhou ({code}).",
  "https.err.terms_not_accepted":
    "Aceite primeiro os termos de serviço da autoridade certificadora.",
  "https.err.no_domain": "Informe pelo menos um domínio.",
  "https.err.too_many_domains": "Um certificado contém no máximo 100 nomes.",
  "https.err.invalid_domain":
    "Use nomes de host como gonzo.example.com, ou *.example.com com a prova por DNS.",
  "https.err.invalid_email": "Use um endereço simples como admin@example.com.",
  "https.err.invalid_directory":
    "Use production, staging ou o endereço https de um diretório ACME.",
  "https.err.invalid_address": "Use host:porta ou :porta.",
  "https.err.invalid_challenge": "Escolha HTTP ou DNS.",
  "https.err.dns_provider_missing": "Escolha o provedor de DNS.",
  "https.err.invalid_dns_provider": "Escolha Cloudflare ou RFC 2136.",
  "https.err.invalid_dns_zone": "Use um nome de zona como example.com.",
  "https.err.invalid_dns_server":
    "Use um nome de host ou endereço, com porta opcional.",
  "https.err.invalid_dns_key_name": "Use um nome DNS válido para a chave.",
  "https.err.invalid_dns_key_algorithm": "Escolha um dos algoritmos listados.",
  "https.err.invalid_dns_secret": "Um segredo TSIG é texto em base64.",
  "https.err.dns_secret_missing": "Informe a credencial do provedor de DNS.",
  "https.err.dns_server_missing": "Informe o servidor de nomes.",
  "https.err.dns_key_name_missing": "Informe o nome da chave TSIG.",
  "https.err.dns_zone_missing": "Informe a zona DNS.",
} satisfies Record<keyof typeof https, string>;
