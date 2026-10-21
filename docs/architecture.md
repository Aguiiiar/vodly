# Arquitetura

Um processo Go serve HTML gerado por templ, fragmentos HTMX e assets embutidos. Chi roteia as requisições. SQLite registra vídeos e jobs; um worker consome a fila persistente com concorrência inicial igual a um.

## Organização atual

- `cmd/vodly`: configuração de execução, lock da pasta de dados e encerramento.
- `internal/server`: rotas HTTP e validação de requisições.
- `internal/domain`: modelos e validação de fontes e cortes.
- `internal/database`: migração inicial, consultas e transações de conclusão.
- `internal/services`: execução de FFmpeg/FFprobe e diagnóstico de ferramentas.
- `internal/workers`: importação, exportação, cancelamento e nova tentativa.
- `web/components`, `web/layouts`, `web/pages`: componentes tipados e páginas templ.
- `web/assets`: CSS, HTMX local, JavaScript de controle de mídia e marca.
- `migrations`: SQL embutido e executado de forma idempotente no início.

Os módulos de ingestão, análise e clipping serão separados à medida que as responsabilidades crescerem. Não foram criadas camadas vazias.

## Dados e processos

Os arquivos de upload permanecem disponíveis até a conclusão da importação. O arquivo preparado é H.264/AAC. A inclusão na biblioteca e o sucesso do job ocorrem na mesma transação. Cancelamento e conclusão usam atualização condicional de estado para evitar que um trabalho cancelado apareça como concluído.

Um lock impede dois processos de recuperarem a mesma fila. Na inicialização, jobs `running` tornam-se falhas recuperáveis; jobs `queued` permanecem na fila. A nova tentativa reinicia o processamento, sem prometer retomada no mesmo frame.

As exportações usam arquivo parcial até a finalização. Apenas jobs concluídos expõem o MP4 para download. Logs estruturados registram identificador, tipo, estado e duração do trabalho, sem URL, título ou credenciais. O browser recebe HTML escapado e só executa scripts locais.

## Limites atuais

Aplicativo local, sem autenticação e sem suporte a múltiplos usuários. Inicialmente validado no Linux. Processos externos e lock usam APIs Unix. O limite de envio é de 512 MB incluindo multipart; importações remotas são limitadas a 10 GB pelo yt-dlp. Há até 32 novos trabalhos pendentes na fila. Uma biblioteca grande ainda precisará de paginação e política de armazenamento.
