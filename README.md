<p align="center"><picture><source media="(prefers-color-scheme: dark)" srcset="web/assets/brand/vodly-horizontal-white.svg" /><img src="web/assets/brand/vodly-horizontal-black.svg" width="230" alt="Vodly" /></picture></p>

# Vodly

Estúdio local para importar vídeos, selecionar momentos e exportar cortes. Monólito em **Go + Chi + templ + HTMX**, com persistência SQLite e processamento por FFmpeg.

Esta é a primeira versão executável. O aplicativo está disponível apenas em loopback e foi validado no Linux.

![Biblioteca do Vodly](docs/design/library-preview.jpg)

## O que já funciona

- Biblioteca com busca, filtro por origem e capas reais dos arquivos importados.
- Envio de arquivos MP4, MOV, MKV e WebM, com limite de 512 MB por requisição.
- Importação de vídeos públicos do YouTube e VODs da Twitch pelo yt-dlp, limitada a 1080p.
- Preparação dos arquivos em H.264/AAC para reprodução no navegador.
- Seleção de início e fim, reprodução do trecho e exportação MP4 no formato original, vertical 9:16 ou quadrado.
- Fila persistente com etapas, bytes, velocidade, previsão de término, cancelamento e retomada dos fragmentos disponíveis.
- Trabalhos na fila continuam após reinício. Trabalhos interrompidos ficam identificados e podem ser reiniciados por ação explícita.
- Logo Corte vetorial e interface neutra aprovada.

Kick, captura de lives, Media Chrome, timeline com formas de onda, legendas e integração de IA estão no [roadmap](docs/roadmap.md). A tela de análise descreve o recurso previsto e não executa chamadas a provedores.

## Executar

Requisitos: Go 1.26.5 ou superior, FFmpeg e FFprobe no PATH. Para importar por link, também é necessário yt-dlp. A base não requer Node, bundler ou frontend separado. As ferramentas em `.tools/ffmpeg` e `.tools/media/bin` têm prioridade dentro do aplicativo.

```sh
make setup-media  # opcional: instala yt-dlp em .tools/media, ignorada pelo Git
make dev
```

Para manter os downloads em execução ao fechar o terminal, use `make start`; `make stop` encerra essa instância. Fechar a aba do navegador não cancela o download.

Se suas ferramentas de mídia estiverem ausentes ou incompatíveis, `make setup-ffmpeg` instala um par FFmpeg/FFprobe fixado e verificado, apenas em `.tools/ffmpeg` (Linux x64).

Abra **http://127.0.0.1:8787**. O comando `make dev` inclui as ferramentas locais no PATH. Para usar apenas seus programas já instalados, `go run ./cmd/vodly` também funciona.

Para gerar um binário com as telas e os assets embutidos:

```sh
make build
./bin/vodly
```

O banco e os vídeos ficam em `data/`. `VODLY_DATA` pode apontar para outra pasta; `VODLY_ADDR` pode mudar a porta, mantendo um endereço de loopback. Essas opções são variáveis de execução, sem necessidade de um arquivo `.env`. Somente uma instância pode usar a mesma pasta de dados.

## Desenvolvimento e proteção de segredos

```sh
make setup-security # baixa Gitleaks fixado e verifica SHA-256
make hooks          # ativa a checagem local antes de cada commit
make check          # gera templ, executa vet e testes com race detector
make security       # verifica arquivos versionados e segredos
```

As ferramentas de segurança usam Python 3, curl e tar; `make setup-media` também precisa do módulo venv. Downloads das ferramentas têm versão fixa e ficam fora do versionamento.

O CI repete os testes com FFmpeg e verifica o histórico Git com Gitleaks. Hooks são uma proteção adicional local e não substituem revisão antes de publicar. Consulte [SECURITY.md](SECURITY.md).

## Validação e limites desta versão

Os testes cobrem validação de fontes e intervalos, proteção de origem e host, escape de títulos, fragmentos HTMX, recuperação do SQLite, conclusão atômica de importações e cancelamento de processos. A integração gera um vídeo sintético com áudio e valida os três formatos exportados.

O fluxo de arquivo local também foi conferido no navegador. Não foi concluída a validação de download de um vídeo público real de cada plataforma. Restrições de disponibilidade e mudanças dos serviços podem afetar o yt-dlp.

O formato vertical/quadrado usa recorte central; ainda não há reenquadramento manual ou automático. Vídeos H.264/AAC compatíveis são reorganizados em MP4 sem recodificação; outros arquivos são convertidos. A tela separa consulta, download e preparação. Percentuais sem tamanho conhecido permanecem indeterminados; estimativas são identificadas. O teste de HLS baixa mídia real de um servidor local com yt-dlp, verifica métricas e prepara o MP4.

## Marca e documentação

A marca foi vetorizada a partir do contorno aprovado, incluindo as letras do nome. Os SVGs não dependem de fontes externas; há símbolos, versões horizontal e empilhada em preto/branco, PNGs transparentes e favicon. Consulte o [guia da marca](docs/design-system.md).

- [Arquitetura](docs/architecture.md)
- [Roadmap](docs/roadmap.md)
- [Decisões](docs/decisions.md)
- [Mock aprovado](docs/design/conceitos/05-estudo-neutro.png)
