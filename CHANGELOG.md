# Histórico de versões

## [v0.1.0](https://github.com/Aguiiiar/vodly/releases/tag/v0.1.0) — 23/12/2026

Primeiro pacote executável para Linux x86-64. O Vodly roda em loopback e
guarda biblioteca, vídeos e histórico de processamentos no computador.

- Importação local e por link com yt-dlp, fila persistente, cancelamento e retomada.
- Seleção e reprodução do trecho, com exportação MP4 original, vertical ou quadrada.
- Correção da [proporção de fontes anamórficas](https://github.com/Aguiiiar/vodly/issues/1)
  e teste das proporções de exibição com FFprobe.
- Atualização do instalador local do FFmpeg após a remoção do pacote anterior.

O recorte é central. A demonstração usa um VOD local. A importação remota foi
testada com HLS em loopback. A disponibilidade de vídeos públicos no YouTube
e na Twitch depende da plataforma e do yt-dlp.
