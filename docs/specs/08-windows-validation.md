# FireGo — Etapa 8 · Validação do MVP no Windows

**Versão 0.1 · Aprovada em 28/12/2026**

[Resultados, aceite e limitações da validação](08-windows-results.md)

## 1. Entrega

Gerar uma versão candidata de `FireGo.exe` a partir de um checkout limpo e validar o executável no Windows 11 x64 com WebView2 Evergreen. Registrar evidências para os 20 requisitos funcionais e os oito não funcionais. Executar o roteiro após a revisão desta especificação. A publicação segue a decisão de licença e distribuição do [roadmap](../ROADMAP.md#8-validação-do-mvp-no-windows).

## 2. Ambientes e dados

| Ambiente | Uso |
|---|---|
| Windows de referência | Compilar com a stack aprovada, abrir o executável gerado e conferir a interface, os perfis locais e os fluxos completos. Usar uma conta Windows de teste ou uma pasta de configuração isolada para os cenários de persistência. |
| Firestore Emulator | Executar testes de integração e o fluxo manual com `demo-firego` em `127.0.0.1:8080`. Preparar os dados fictícios com `scripts/check-emulator.cjs` e `scripts/seed-explorer.cjs`. |
| Projeto de desenvolvimento controlado | Validar autenticação e IAM com a conta de serviço de teste e documentos fictícios. Abrir outra instância do FireGo pelo PowerShell sem `FIRESTORE_EMULATOR_HOST`. |
| Testes Go e revisão de código | Confirmar autorização no backend, ciclo de vida, perda simulada de confirmação, integridade dos dados, limites dos bindings e dependências dos pacotes internos. |

Os cenários de produção usam a classificação **Produção** em um perfil apontado para o projeto controlado. As operações de criação, edição e exclusão do roteiro manual usam o emulador. O teste de IAM na nuvem usa uma tentativa de escrita que deve ser negada, com um ID de teste exclusivo para permitir a conferência do resultado. [Ambiente Windows](../WINDOWS.md) · [Custos](../COSTS.md)

## 3. Gerar e identificar a candidata

Em um checkout limpo do commit candidato, abrir o PowerShell na raiz e seguir a preparação do [README](../../README.md#preparar-o-ambiente). Executar estes comandos na ordem indicada. Se um comando falhar, registrar a saída relevante antes de prosseguir.

```powershell
.\scripts\dev.ps1
git rev-parse HEAD
git status --short
wails doctor
wails build
go test -count=1 ./...
go vet ./...
npx.cmd --yes firebase-tools@16.0.1 emulators:exec --only firestore --project demo-firego "go test -tags=integration -count=1 ./..."
Get-FileHash .\build\bin\FireGo.exe -Algorithm SHA256
```

Registrar commit, build do Windows, versões do WebView2 e das ferramentas usadas, e hash do executável testado. Repetir a compilação e a abertura em outro checkout limpo do mesmo commit, seguindo a documentação entregue. O objetivo da repetição é obter um executável funcional pela mesma receita. Usar o hash para identificar cada artefato.

## 4. Roteiro de validação

Executar os cenários de interface em `build\bin\FireGo.exe`. Usar o roteiro do README para preparar o emulador e repetir os exemplos. Conferir os critérios individuais no documento de requisitos e registrar um resultado por ID. [Execução no emulador](../../README.md#executar-e-testar-no-emulador) · [Requisitos](../REQUIREMENTS.md)

| Cenário | O que demonstrar | Requisitos |
|---|---|---|
| Executável no Windows | Abrir, conferir a interface e o destaque no Monaco, ler `status = ok` no diagnóstico e parar o emulador local para conferir a mensagem de falha. Reiniciar o emulador e confirmar a recuperação. | RNF-01, RF-10, RF-19 |
| Perfis e estado da sessão | Criar, editar e remover perfis em configuração isolada. Reiniciar e conferir a lista, a preservação da credencial original e a solicitação de nova seleção se a credencial de teste estiver ausente. Conferir projeto, banco, cores dos ambientes e modo efetivo. | RF-02, RF-04 |
| Política de escrita | Conferir os padrões de desenvolvimento e homologação, **Sempre somente leitura** e o diálogo de habilitação em produção. Reconectar, desconectar e trocar de perfil para verificar a revogação. Em testes Go, chamar criação, lote, atualização e exclusão em somente leitura e com sessão inválida. | RF-05, RNF-03 |
| Troca, falha e cancelamento | Abrir um documento, alternar perfis e conferir que árvore, páginas e editor são limpos. Provocar falha na nova conexão. Usar respostas atrasadas em testes controlados para verificar descarte de resultados antigos, prazo, cancelamento ao desconectar ou fechar e vínculo da escrita pendente ao destino original. | RF-03, RNF-04, RNF-05 |
| Navegação e consulta | Paginar `explorador` em 50 + 1, buscar `doc-051` na primeira página, buscar um ID ausente, testar filtro tipado e mudar a ordem durante a paginação. Conferir a trilha de uma subcoleção e exercitar leitura, criação, edição e exclusão nela. Cobrir empates no emulador e mensagens de acesso negado e índice ausente com respostas simuladas. | RF-06 a RF-09, RF-19, RNF-07 |
| Editor e criação | Formatar, criar e reler Extended JSON. Comparar valores e tipos, incluindo `9007199254740993`, `42`, `42.0` e uma string com aparência de data. Usar os dois modos de ID, repetir um ID e enviar JSON inválido. Confirmar bloqueio antes do envio para conteúdo inválido e preservação do documento existente. | RF-10 a RF-12, RNF-06 |
| Lote | Exercitar os dois formatos e conferir o conteúdo persistido e os IDs. Verificar os limites de 100 e 101 itens, tamanho, ID repetido e item inválido nos testes de integração. Na interface, enviar um lote com um ID ocupado e um novo, depois conferir que o novo continua ausente e o original está intacto. | RF-15 a RF-17 |
| Edição e exclusão | Em dois modos, enviar apenas o campo A de um documento com A e B. Conferir preservação de B no modo parcial e remoção na substituição. Em duas janelas, alterar a versão e provocar conflito. Confirmar a exclusão do pai e abrir um descendente pelo caminho original. | RF-13, RF-14, RF-19 |
| Confirmação perdida | Simular a perda da resposta após criação individual, lote, atualização e exclusão. Conferir a mensagem de resultado desconhecido, o destino original, os IDs disponíveis e a indicação de estimativa incompleta. Verificar que a operação não é repetida automaticamente. | RF-18, RF-19, RF-20 |
| Contador | Conferir os deltas de +50 leituras ao carregar uma página cheia, +10 escritas num lote de 10 e +1 exclusão. Formatar localmente e conferir delta zero. Reconectar e comparar o novo total com as leituras da nova sessão, incluindo o teste de acesso. | RF-20 |
| IAM real | Em um perfil **Desenvolvimento** com escrita local habilitada, conectar com a conta de teste com **Cloud Datastore Viewer** e sem papéis efetivos de escrita. Confirmar leitura, tentar criar no caminho exclusivo e conferir permissão negada e documento ausente. Conferir a distinção entre credencial inválida, falta de permissão e resultado ausente nos cenários correspondentes. | RF-01, RF-05, RF-08, RF-19, RNF-03 |
| Configuração, logs e pacote | Inspecionar a configuração gerada, bindings, logs de sucesso e falha, conteúdo do frontend incorporado e arquivos da candidata. A configuração pode conter a referência local à credencial prevista pela etapa 2. Conferir que o pacote está livre de credenciais, perfis, dados de carga e logs de teste. A configuração e as respostas dos bindings devem omitir chaves e tokens. Os logs devem omitir também o conteúdo dos documentos. | RNF-02 |
| Dependências e contratos | Revisar `internal/connection`, `internal/config`, `internal/codec` e `internal/explorer` conforme a arquitetura. Confirmar composição manual, ausência de dependência dos pacotes internos em Wails e contratos de sessão, resultados e JSON como texto entre Go e Vue. | RNF-06, RNF-08 |

Para perda de confirmação, registrar o teste automatizado que produz a falha após o envio e a evidência do tratamento na interface. Se a falha não puder ser reproduzida na janela com um cenário controlado, registrar essa parte como pendente. Aplicar o mesmo registro ao descarte de respostas antigas quando a verificação usar um ambiente simulado.

```powershell
go list -deps ./internal/... | Select-String 'github.com/wailsapp/wails'
```

A revisão espera que o comando de dependências termine sem correspondências de Wails. Conferir o código e o manifesto dos arquivos entregues junto com o resultado do comando. [Arquitetura](../ARCHITECTURE.md) · [Perfis e segurança da sessão](02-connections.md)

## 5. Evidências e conclusão

Registrar os resultados em uma matriz com **ID do requisito**, **ambiente**, **cenário**, **resultado** e **evidência**. Usar saídas de testes, capturas com dados fictícios ou observações reproduzíveis. Cada evidência deve identificar o cenário e a candidata usada. Em falhas, anotar o resultado esperado, o observado e como reproduzir. Em pendências, registrar o motivo.

- [x] A compilação e a abertura foram reproduzidas em dois checkouts limpos no Windows 11 x64 seguindo o README. Os hashes e o commit estão no [relatório da execução](08-windows-results.md#continuação-no-windows-11-em-29122026).
- [x] Os testes Go, a análise estática e a integração foram executados; o roteiro do executável e as evidências combinadas cobrem os 28 requisitos. O aceite registra os detalhes não confirmados no Windows 11 e os cenários que usaram instrumentação.
- [x] A checagem de IAM no projeto controlado demonstrou leitura autorizada e escrita negada mesmo com autorização local.
- [x] A revisão de sessão, cancelamento, configuração, logs, bindings e pacote foi concluída.
- [x] A etapa foi aceita pelo usuário com base nas evidências existentes e nas limitações registradas no relatório. O aceite não declara que todos os cenários foram repetidos na candidata distribuída ou no Windows 11.
