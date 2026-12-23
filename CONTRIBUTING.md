# Como contribuir com o Vodly

Comece pelas [issues abertas](https://github.com/Aguiiiar/vodly/issues) e pelo
[roadmap](docs/roadmap.md). Se já houver uma discussão, conte como pretende
ajudar. Para uma mudança visual grande, compartilhe um mock e aguarde aprovação
antes de implementar. As decisões do projeto estão em [AGENTS.md](AGENTS.md).

## Preparar o ambiente

Faça um fork, clone seu fork e entre na pasta do projeto. Use Linux, Go 1.26.5
ou superior, Git, Make, compilador C para o detector de corridas, Python 3
com venv, curl e tar. Instale FFmpeg com libx264 e AAC e o FFprobe no PATH.
Em Linux x86-64, `make setup-ffmpeg` instala uma versão local verificada.

```sh
git switch -c minha-melhoria
make setup-security
make hooks
make setup-media
make dev
```

Abra [127.0.0.1:8787](http://127.0.0.1:8787). Use uma pasta de dados de teste
com `VODLY_DATA="$(mktemp -d)" make dev` se quiser isolar a biblioteca.
Para encerrar, pressione Ctrl+C.

## Reportar um bug

Informe a versão ou o commit, o sistema, as versões das ferramentas de mídia,
os passos mínimos, o resultado esperado e o observado. Para problemas de vídeo,
inclua formato, duração e proporção. Prefira uma receita reproduzível com
mídia sintética, como na [issue #1](https://github.com/Aguiiiar/vodly/issues/1).
Oculte caminhos pessoais, URLs assinadas e dados privados. Para vulnerabilidades,
siga [SECURITY.md](SECURITY.md).

## Enviar um pull request

1. Mantenha a alteração focada. Para corrigir um bug, inclua um teste que falhe
   antes da correção. Edite os arquivos `.templ` e versione também os
   `_templ.go` regenerados por `make check`.
2. Rode `make check` e `make security`. O primeiro executa o gerador, o vet,
   testes Go com detector de corridas e testes Python. Sem as ferramentas de
   mídia, alguns testes podem ser pulados. Confira com `PATH="$PWD/.tools/ffmpeg:$PWD/.tools/media/bin:$PATH" go test -v -count=1 ./internal/services ./internal/workers`.
3. Adicione só os arquivos necessários, revise `git diff --cached` e rode
   `python3 scripts/check-tracked.py --staged`. Não versione mídia, bancos,
   logs, chaves, cookies ou ferramentas. Mantenha o hook de segurança ativo.
4. Faça o commit, envie a branch ao fork e abra um PR para `main`. Relacione
   a issue, explique o impacto e registre comandos executados, resultados e
   limitações. Se usou Codex, diga o que ele ajudou a fazer e como você verificou.

Envie apenas contribuições que possa distribuir sob a [licença MIT](LICENSE).
Preserve as licenças de terceiros e consulte o escopo de uso da marca no
[README](README.md#licença).
