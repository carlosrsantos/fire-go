# FireGo — Etapa 1 · Aplicação desktop e emulador

**Versão 0.1 · Aprovada em 25/12/2026**

## 1. Entrega e limites

Ao abrir `FireGo.exe` no Windows, o usuário poderá clicar em **Testar leitura** e conferir o valor de um documento conhecido no Firestore Emulator. A leitura deve percorrer Vue → bindings Wails → Go → SDK oficial → emulador. Se o emulador parar, a próxima tentativa deve mostrar a falha sem reaproveitar o sucesso anterior.

A [etapa 1 do roteiro](../ROADMAP.md#1-aplicação-desktop-e-emulador) cobre a execução local (RNF-01), a separação de responsabilidades (RNF-08) e os erros aplicáveis a esse fluxo (RF-19). Os [requisitos completos](../REQUIREMENTS.md) continuam válidos para as etapas seguintes.

O aplicativo desta etapa apenas lê. O script existente prepara o documento de teste. Credenciais, perfis, acesso a bancos reais, contador de sessão, navegação e editor ficam para as próximas etapas. O protótipo permanece independente.

## 2. Experiência na janela

Exibir a marca FireGo, o indicador **Emulador local** e o destino fixo. Não solicitar credenciais nem oferecer seleção de projeto.

| Estado | Conteúdo da janela | Ação |
|---|---|---|
| Inicial | Projeto `demo-firego`, banco `(default)`, endereço e caminho do documento | Testar leitura |
| Em andamento | Lendo documento… | Desabilitar o botão e limpar o resultado anterior |
| Sucesso | Leitura concluída · `status = ok` | Testar novamente |
| Falha | Mensagem que identifica o problema e orienta a correção | Tentar novamente |

Abrir a janela não inicia uma consulta. Cada clique aceito faz uma nova leitura pelo SDK. A interface permanece responsiva e impede tentativas simultâneas.

## 3. Organização dos arquivos

Seguir a [arquitetura aprovada](../ARCHITECTURE.md). Criar apenas os arquivos necessários para demonstrar o fluxo.

| Arquivo ou pasta | Responsabilidade |
|---|---|
| `main.go` e `wails.json` | Inicializar a janela, incorporar o frontend compilado, registrar os bindings e gerar `build/bin/FireGo.exe`. |
| `app.go` | Receber a chamada da interface, controlar o prazo, coordenar o cliente e traduzir o resultado para o Vue. |
| `internal/connection/emulator.go` | Validar o destino local antes de criar o cliente do SDK. |
| `internal/explorer/diagnostic.go` | Receber contexto e cliente, ler `diagnostico/conexao` e verificar o campo `status`. |
| `frontend/src/App.vue` | Renderizar os estados e chamar o binding TypeScript gerado pelo Wails. |
| `*_test.go` | Exercitar as regras ao lado do código correspondente. |

Manter o Wails fora de `internal/`. A interface não acessa o endpoint HTTP do emulador. Não criar um pacote de diagnóstico, um repositório genérico ou uma API intermediária.

## 4. Contrato e proteção do destino

Contrato do binding Go sem parâmetros, `TestEmulatorRead() DiagnosticResult`. O frontend recebe `code` e `message` como strings. O campo `status` contém o valor lido apenas em caso de sucesso. O destino não é controlado pelo frontend.

1. Exigir que `FIRESTORE_EMULATOR_HOST` seja exatamente `127.0.0.1:8080`, conforme [firebase.json](../../firebase.json). Rejeitar variável ausente, protocolo, porta diferente ou outro host antes de criar o cliente.
2. Fixar projeto `demo-firego` e banco `(default)`. Não carregar credenciais, iniciar o emulador automaticamente ou tentar conexão alternativa.
3. Criar um cliente por tentativa e fechá-lo ao terminar, inclusive em caso de erro. Aplicar prazo de cinco segundos para a operação, com cancelamento ao fechar a janela. A sessão reutilizável pertence à etapa 2.
4. Ler o documento com o SDK Go. Só retornar sucesso quando o campo `status` for a string `ok`. Não registrar o conteúdo do documento nem expor erros brutos do SDK.

| Código | Condição | Mensagem sugerida |
|---|---|---|
| `ok` | Documento e campo conferidos | Leitura concluída. |
| `invalid_host` | Configuração ausente ou divergente | Defina FIRESTORE_EMULATOR_HOST como 127.0.0.1:8080 e reabra o FireGo pelo terminal. |
| `unavailable` | Conexão recusada ou prazo excedido | O emulador não respondeu. Confira se está em execução na porta 8080. |
| `not_found` | Documento ausente | Prepare o documento de diagnóstico e tente novamente. |
| `invalid_data` | Campo ausente, tipo ou valor inesperado | Confira se o documento de diagnóstico contém o campo status com valor “ok”. |
| `unexpected` | Outra falha | Não foi possível concluir a leitura. Consulte o diagnóstico local. |

Se o próprio binding falhar, a interface deve sair do estado de carregamento e permitir nova tentativa com uma mensagem segura.

## 5. Sequência de implementação

1. Criar o projeto Wails na raiz sem substituir os arquivos existentes. Aplicar as [versões aprovadas](../WINDOWS.md), configurar Vue, TypeScript, Vite e Tailwind e versionar os manifestos e arquivos de lock.
2. Gerar a janela com o estado inicial e validar o build do frontend.
3. Implementar a validação do host, a leitura e os testes Go. Manter os testes unitários independentes do emulador. Executar os testes de integração separadamente com a tag `integration`.
4. Conectar o botão ao binding gerado, tratar os resultados e validar o executável em um checkout limpo.

## 6. Roteiro de verificação após a implementação

Usar dois terminais PowerShell na raiz, com as ferramentas de [desenvolvimento no Windows](../WINDOWS.md) disponíveis. Execute os comandos na ordem indicada.

**Terminal 1 — manter o emulador em execução**

```powershell
.\scripts\dev.ps1
npx.cmd --yes firebase-tools@16.0.1 emulators:start --only firestore --project demo-firego
```

**Terminal 2 — gerar o executável e preparar o registro**

```powershell
.\scripts\dev.ps1
$env:FIRESTORE_EMULATOR_HOST = '127.0.0.1:8080'
npm.cmd --prefix frontend ci
wails build
npm.cmd --prefix frontend run build
go test ./...
node scripts/check-emulator.cjs
go test -tags=integration -count=1 ./...
.\build\bin\FireGo.exe
```

O build Wails deve gerar os bindings antes de o frontend importá-los e produzir os arquivos incorporados pelo Go. O [script de preparação](../../scripts/check-emulator.cjs) grava e confere `{"status":"ok"}` na instância que continuará aberta para o teste manual. O comando `emulators:exec` isolado encerra a instância ao terminar o script.

### Critérios de conclusão

- [x] **Build limpo.** Gerar o executável sem depender de bindings ou arquivos de build anteriores. Abrir a janela no Windows e registrar a versão do sistema testado.
- [x] **Testes Go e frontend.** Confirmar que os comandos terminam com sucesso e que os pacotes internos não importam Wails.
- [x] **Destino inválido.** Cobrir por teste unitário variável ausente, host externo e porta incorreta. Confirmar que o cliente não é criado nesses casos.
- [x] **Dados.** Cobrir no emulador o documento válido, ausente e com campo inválido. Restaurar o registro válido ao terminar os testes.
- [x] **Fluxo completo.** Ler pela janela e conferir o valor retornado. O sucesso do script HTTP sozinho não satisfaz esse critério.
- [x] **Indisponibilidade e recuperação.** Parar o emulador no terminal 1, repetir a leitura e verificar que o sucesso anterior desaparece. Reiniciar o emulador, preparar o registro de novo e repetir a leitura sem reabrir o FireGo.

## 7. Resultado da validação · 25/12/2026

- Windows 10 Home 22H2 x64, build 19045, WebView2 159.0.4402.78. O teste no Windows 11 continua pendente.
- O build gerou `build/bin/FireGo.exe` na raiz e em uma cópia limpa dos arquivos versionados e novos, sem `node_modules`, bindings ou artefatos de compilação prévios. A cópia incluiu as alterações ainda sem commit.
- Passaram o build do frontend, os testes unitários, os testes de integração com o emulador e `go vet ./...`. A inspeção com `go list -deps ./internal/...` confirmou a ausência de dependências do Wails nos pacotes internos.
- Na mesma janela, a leitura exibiu `status = ok`, a parada do emulador produziu o aviso de indisponibilidade na porta 8080 e uma nova tentativa teve sucesso após reiniciar o emulador e restaurar o documento.
