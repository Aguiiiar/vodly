# Vodly — regras do projeto

- Monólito Go com Chi, templ, HTMX e SQLite. Sem SPA e sem backend separado.
- Esta é uma base nova; não copiar a implementação Python anterior.
- Identidade aprovada: logo **Corte** e interface neutra. Referência: `docs/design/conceitos/05-estudo-neutro.png`.
- Preservar o símbolo e as letras em `web/assets/brand`. Não substituir a logo por um V genérico ou por texto com outra fonte.
- Propor mock e obter aprovação antes de mudanças visuais significativas. Reutilizar componentes tipados e tokens CSS.
- Trabalhar em incrementos pequenos. Não criar camadas, bibliotecas ou testes sem uma necessidade concreta.
- Arquivos `.templ` são a fonte; regenerar e versionar os respectivos `_templ.go`.
- Testar os riscos alterados: intervalos, persistência, estados, processos externos e respostas HTTP/HTMX. Evitar testes que apenas repetem detalhes da implementação.
- Após mudanças em Go/templ: `make check`. O teste de mídia exige FFmpeg e FFprobe.
- Nunca versionar `.env`, credenciais, cookies, certificados privados, chaves, arquivos de mídia, banco de dados, logs ou pastas de ferramentas locais.
- Usar `make setup-security` e `make hooks` no clone local. Não contornar a verificação de segredos no commit.
- Antes de publicar: revisar os arquivos staged, executar a checagem de caminhos e o Gitleaks. Não imprimir credenciais em saídas de ferramentas.
- Integrações futuras de IA devem guardar credenciais no cofre do sistema. Esta versão não recebe nem armazena chaves de IA.
- Não simular análise de IA ou progresso de download. Mostrar explicitamente o que está disponível.
