# Identidade e componentes

A referência aprovada está em `design/conceitos/05-estudo-neutro.png`.

## Paleta

| Token | Valor | Uso |
| --- | --- | --- |
| `--bg` | `#111113` | Fundo |
| `--panel` | `#1B1B1E` | Superfícies |
| `--border` | `#303034` | Divisórias |
| `--text` | `#F4F4F5` | Texto principal e marca |
| `--muted` | `#A1A1AA` | Texto auxiliar |

Ações principais têm fundo branco e texto escuro. Erros e sucesso podem usar cores semânticas discretas. Os vídeos mantêm suas cores originais. A marca não adota cores de YouTube, Twitch ou Kick.

## Logo Corte

Fonte: conceito 01 do arquivo `design/conceitos/01-logos.png`. Símbolo e letras foram extraídos desse desenho e vetorizados, sem substituir as letras por uma fonte. O arquivo de referência original permanece versionado para conferência futura. A transcrição de um raster para vetor aproxima o contorno em frações de pixel; o PNG de origem é a referência visual.

Arquivos em `web/assets/brand`:

- `corte-white.svg` e `corte-black.svg`: símbolo isolado.
- `vodly-horizontal-white.svg` e `vodly-horizontal-black.svg`: assinatura principal.
- `vodly-stacked-white.svg` e `vodly-stacked-black.svg`: assinatura empilhada.
- PNGs com os mesmos nomes: exportações transparentes em alta resolução.
- `favicon.svg`, `favicon.png` e `favicon.ico`: aplicação compacta.

Os SVGs são a fonte de produção: caminhos vetoriais com fundos transparentes, sem fontes, imagens externas ou scripts. Preserve as proporções, a peça triangular separada e o espaço negativo diagonal. A versão branca é usada sobre o fundo escuro; a versão preta, sobre fundos claros. Reserve em torno da marca pelo menos a altura de sua peça triangular menor.

## Componentes

`web/components` contém botões com variantes tipadas Primary, Secondary e Ghost, links de ação, marca, ícones SVG locais e estado vazio. Os componentes crescem quando há reutilização real. `web/layouts` define navegação e estrutura da aplicação.

CSS próprio usa tokens para as cores centrais e layouts responsivos. Controles têm foco visível e nomes acessíveis. Inputs nativos preservam teclado e validação; HTMX cuida das requisições parciais. JavaScript próprio fica restrito à reprodução e seleção de tempos no player.

O mock é uma referência de direção, não uma afirmação de que IA, múltiplos cortes ou formas de onda já existem. Essas partes serão implementadas nas próximas etapas.
