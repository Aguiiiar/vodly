# Como usamos o Codex no Vodly

## Exemplo da v0.1.0

Na [issue #1](https://github.com/Aguiiiar/vodly/issues/1), um corte vertical
tinha 1080 × 1920 pixels, mas aparecia em 2:3. O Codex ajudou a reproduzir o
problema com uma fonte anamórfica, escrever o teste de regressão e corrigir o
filtro do FFmpeg. O teste falhou com o código anterior. Depois da correção,
o FFprobe confirmou 16:9 no original, 9:16 no vertical e 1:1 no quadrado.

Veja o [filtro](../internal/services/media.go) e o
[teste de integração](../internal/workers/worker_test.go). Para repetir o teste
com as ferramentas instaladas conforme o [guia](../CONTRIBUTING.md), execute
na raiz do projeto

```sh
PATH="$PWD/.tools/ffmpeg:$PATH" go test -v -count=1 ./internal/workers -run '^TestRealMediaImportPreviewAndExport$'
```

Confira se o teste indica `PASS`. Um resultado `SKIP` significa que falta uma
ferramenta. O Codex também ajudou a substituir um download do FFmpeg que
retornava HTTP 404, conferir o SHA-256 e testar a importação HLS em loopback.

## Próximas contribuições

Estes são exemplos de pedidos para uma sessão de desenvolvimento. A revisão
de PRs ainda é manual e as legendas automáticas estão no roadmap.

- **Revisão de PRs** — “Compare esta branch com main. Procure regressões em
  cancelamento e retomada da fila. Para cada problema, indique o arquivo,
  a linha e um cenário reproduzível. Separe dúvidas de falhas confirmadas.”
- **Testes de mídia** — “Gere uma fonte sintética sem áudio. Exporte um
  intervalo fracionário e confira duração e ausência de faixa de áudio
  com FFprobe. Não versione o vídeo.”
- **Manutenção do FFmpeg** — “Na [issue #2](https://github.com/Aguiiiar/vodly/issues/2),
  proponha um diagnóstico de encoders com tempo limite. Teste FFmpeg ausente
  e FFmpeg sem libx264, sem expor caminhos locais.”
- **Legendas automáticas** — “Para a [issue #3](https://github.com/Aguiiiar/vodly/issues/3),
  use segmentos sintéticos para testar SRT. Um segmento de 8 a 12 segundos
  num corte de 10 a 15 deve aparecer de 0 a 2. Não chame provedores externos.”

Antes de integrar uma sugestão, revise o diff, execute os testes relevantes e
registre os resultados no PR. Use apenas dados sintéticos ou autorizados.
O aplicativo v0.1.0 funciona sem credenciais de IA e não envia vídeos ao Codex.
