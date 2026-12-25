# FireGo — Diretrizes do repositório

## Estrutura do projeto

O FireGo é um cliente desktop para Windows que permite acessar o Google Cloud Firestore. O repositório contém a documentação aprovada, um protótipo para navegador e a configuração do emulador local.

- `prototype/index.html` reúne HTML, CSS, JavaScript e dados simulados. Mantenha `prototype/firego.svg` na mesma pasta.
- Consulte as etapas em `docs/ROADMAP.md` e os critérios de aceite em `docs/REQUIREMENTS.md`. Antes de implementar uma proposta, verifique seu status em `docs/DECISIONS.md`.
- `docs/ARCHITECTURE.md` descreve a estrutura prevista para a aplicação Go com Wails, incluindo os pontos de entrada, os pacotes `internal/{connection,config,codec,explorer}` e as funcionalidades Vue em `frontend/src/`. Crie os pacotes conforme a necessidade.
- Consulte `docs/EXTENDED_JSON.md` para preservar os tipos de dados e `docs/COSTS.md` para estimar o consumo de operações.

## Desenvolvimento local e verificações

Execute os comandos no PowerShell, a partir da raiz do repositório. Consulte `docs/WINDOWS.md` para preparar o ambiente e executar o teste local de gravação e leitura com `scripts/check-emulator.cjs`.

- `.\scripts\dev.ps1` ativa as ferramentas locais no terminal atual.

- `Start-Process .\prototype\index.html` abre o protótipo no navegador padrão. Recarregue a página para restaurar os dados simulados.
- `git diff --check` verifica problemas de espaçamento nas alterações ainda não preparadas para o commit. Após prepará-las, use `git diff --cached --check`.

O protótipo dispensa compilação e instalação de dependências. O projeto ainda não tem configuração de build da aplicação desktop, execução de testes automatizados ou análise estática de código.

## Estilo de código e nomenclatura

Escreva a documentação e os textos da interface em português do Brasil. Siga o estilo do código existente no protótipo. Em novos blocos JavaScript, use dois espaços por nível de indentação e nomeie funções em camelCase.

Em Go, formate o código com `gofmt`. Use letras minúsculas nos nomes de pacotes e PascalCase nos identificadores exportados. Mantenha os pacotes internos independentes do Wails.

## Testes e segurança

Ao alterar o protótipo, troque de perfil, verifique se produção inicia em modo somente leitura e confirme que a reconexão reinicia as estimativas da sessão. Teste um lote com IDs repetidos e confirme que nenhum documento foi inserido.

Quando o módulo Go estiver disponível, escreva funções `TestXxx` em arquivos `*_test.go` ao lado do código testado e execute `go test ./...`. Use o Firestore Emulator nos testes de integração, sem credenciais reais. Reserve os testes de IAM para um projeto de desenvolvimento controlado. Nunca versione chaves de contas de serviço nem registre o conteúdo de documentos em logs.

## Commits e pull requests

Siga o padrão dos commits recentes, com mensagens em português como `docs: atualiza critérios de aceite` ou `feat: adiciona filtro por campo`. Separe alterações sem relação entre si em commits distintos.

Na descrição do pull request, explique o que mudou no comportamento da aplicação, referencie as issues ou os requisitos relacionados, como `RF-20`, e liste as verificações realizadas. Inclua capturas de tela quando houver mudanças visuais na interface.
