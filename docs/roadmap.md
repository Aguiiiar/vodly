# Roadmap

## Acompanhamento público

- [x] [Corrigir a proporção de vídeos anamórficos nos cortes 9:16 e 1:1](https://github.com/Aguiiiar/vodly/issues/1).
- [ ] [Diagnosticar encoders ausentes no FFmpeg](https://github.com/Aguiiiar/vodly/issues/2).
- [ ] [Gerar e revisar legendas automáticas por corte, com saída SRT](https://github.com/Aguiiiar/vodly/issues/3).

## Entrega inicial

- [x] Base nova em Go, Chi, templ e HTMX.
- [x] Logo Corte extraída para SVG e paleta neutra aprovada.
- [x] Componentes e assets locais, layouts responsivos.
- [x] Biblioteca, upload local e fluxo de URL com yt-dlp.
- [x] SQLite, worker, cancelamento, nova tentativa e recuperação de estados.
- [x] Editor manual, preview de trecho e exportação MP4 nos três formatos.
- [x] Testes de persistência, proteção HTTP e mídia sintética com áudio.
- [x] Proteção de versionamento e checagem de segredos.

## Próxima etapa: ingestão e edição

- [ ] Validar com vídeos públicos reais de YouTube e Twitch.
- [ ] Adicionar Kick e validar sua disponibilidade no provedor.
- [ ] Adicionar captura com Streamlink, com duração e cancelamento explícitos.
- [x] Progresso real do download remoto e retomada de fragmentos.
- [ ] Escolha de qualidade.
- [ ] Integrar Media Chrome, filmstrip e waveform.
- [ ] Salvar múltiplos cortes editáveis e ajustar enquadramento.
- [ ] Exclusão de arquivos, paginação e limites de armazenamento.
- [ ] Preview renderizado fiel ao recorte e integração de legendas.

## Análise inteligente

- [ ] Implementar cofre de credenciais e testes de indisponibilidade do keyring.
- [ ] Definir a combinação de transcrição e análise para DeepSeek e OpenAI.
- [ ] Transcrever, localizar candidatos e aprofundar análise de contexto.
- [ ] Revisar riscos de descontextualização, sugerir títulos e integrar ao editor.
- [ ] Validar qualidade com amostras reais e autorização explícita para enviar mídia a provedores.

## Estabilidade

- [ ] Métricas agregadas, limites de disco/CPU e políticas de limpeza.
- [ ] Garantir compatibilidade adicional de sistemas operacionais.
- [ ] Expandir poucos E2E para os fluxos críticos de mídia remota e IA.
