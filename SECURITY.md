# Segurança

O Vodly está em desenvolvimento e foi preparado para uso local por uma única pessoa. O servidor aceita somente endereços de loopback, valida o Host e bloqueia requisições de alteração vindas de outras origens. Não o exponha à rede sem implementar autenticação e revisar o modelo de acesso.

## Segredos e arquivos locais

Esta versão não solicita chaves de IA. A integração futura deve usar o cofre de credenciais do sistema operacional. Não há implementação de keyring nesta entrega; nenhum segredo deve ser colocado no SQLite ou nos formulários até essa integração estar pronta.

`.gitignore` exclui arquivos de ambiente, credenciais, chaves privadas, certificados privados, banco, mídias, logs e ferramentas locais. A checagem de caminhos bloqueia esses arquivos caso sejam forçados para o índice. Gitleaks inspeciona os commits e o CI inspeciona o histórico completo. Nenhum scanner garante encontrar todo tipo de segredo; revise o conteúdo antes de publicar.

Os vídeos e o SQLite são arquivos locais comuns, sem criptografia adicional do aplicativo. Use as proteções do seu sistema para controlar o acesso à pasta de dados.

## Processamento

Processos externos são iniciados com argumentos separados, sem interpolação em shell, e interrompidos como um grupo quando o trabalho é cancelado. Importações por URL aceitam apenas endereços reconhecidos de vídeos do YouTube e VODs da Twitch. Parâmetros de rastreamento são descartados. Arquivos enviados são nomeados pelo aplicativo, sem utilizar caminhos enviados pelo usuário. FFmpeg e FFprobe ficam restritos a protocolos locais ao ler os arquivos.

Bibliotecas web e assets são servidos localmente; o navegador não precisa de CDN. Chamadas às plataformas de mídia partem apenas do processo de importação. Mantenha FFmpeg, FFprobe e yt-dlp atualizados.

## Relatar um problema

Utilize a opção de relato privado de vulnerabilidade do repositório quando disponível. Não abra issues públicas com chaves, cookies, arquivos de ambiente ou dados de mídia privados.
