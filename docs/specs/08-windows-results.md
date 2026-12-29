# FireGo — Resultados da validação da etapa 8

**28/12/2026 · Validação parcial** · [Especificação aprovada](08-windows-validation.md) · [Critérios de aceite](../REQUIREMENTS.md)

## Candidata e ambiente

A revisão principal `cc490c6` terminava na etapa 5. Para incluir as etapas 6 e 7 ainda na árvore de trabalho, a validação usou uma cópia dos arquivos versionados e dos novos arquivos de implementação e documentação. O snapshot Git local `9f9da2c1f75cbe5c0258314708f222fa6bb17450` fica em `.tools/rc8-source`, fora do histórico principal. Para reproduzir a candidata em outra máquina, identificar a revisão correspondente no repositório principal.

- Windows 10 Home Single Language 22H2 x64, build 19045, WebView2 159.0.4402.78. Esta execução cobre compatibilidade local. O aceite no Windows 11 x64 continua pendente.
- Go 1.26.12, Wails 2.17.4, Node.js 24.19.0, npm 12.0.2, JDK 25.0.5.1 e Firebase CLI 16.0.1.
- Os dois clones começaram limpos. `wails doctor`, `wails build` e abertura da janela funcionaram em ambos. Após o build, o Git sinalizou `go.mod` por finais de linha. A comparação normalizada ficou vazia.

| Clone em `.tools/` | SHA-256 de `build/bin/FireGo.exe` |
|---|---|
| `rc8-a` | `513A373AC2FBB94C0D584B37A5DD0ED82FADB74CC30E554EC55382139E71AD49` |
| `rc8-b` | `61C51D52E9A937D0024394E230B3A7B7B1530BDD9D892EDB71440FA876064875` |

## Evidências da execução

- **Go e emulador.** `go test -count=1 ./...` e `go test -tags=integration -count=1 ./...` passaram na raiz e nos quatro pacotes internos. `go vet ./...` terminou com sucesso. A integração usou `demo-firego` em `127.0.0.1:8080`. Os scripts do README confirmaram o diagnóstico e prepararam os 51 documentos.
- **IAM.** O teste temporário `TestStage8IAM` chamou os métodos Go da aplicação com a conta de desenvolvimento indicada pelo usuário. Em uma cópia temporária do perfil, habilitou a escrita local. A conexão leu as coleções. O ID aleatório teve retorno `not_found` antes e depois de `CreateDocument`, que retornou `permission`. A desconexão funcionou. O perfil original manteve a restrição de leitura.
- **Fluxo adicional.** O teste temporário `TestStage8Flow` usou os métodos Go contra o emulador. Confirmou os deltas do contador, o CRUD em uma subcoleção, os tipos, o bloqueio de chamadas da sessão anterior, a reconexão e a desconexão. Os dois testes adicionais foram executados por sobreposição de arquivos do Go em `rc8-a`, fora do código distribuído.
- **Estado do Vue.** Verificações locais com respostas simuladas cobriram criação, lote, busca, consultas concorrentes, conflito e exclusão. Os testes exercitaram o estado dos componentes com bindings substituídos. A simulação de perda após envio em Go e o tratamento no Vue foram verificados separadamente.
- **Pacote.** Cada `build/bin` continha apenas `FireGo.exe` com 26.941.952 bytes. Os dez recursos em `frontend/dist` eram HTML, JS, CSS e fonte. A inspeção dos arquivos e a busca por marcadores de credenciais e cargas de teste nos dois executáveis identificaram apenas `camera-01`, exemplo de uso exibido por `NewBatch.vue`. A configuração real manteve os oito campos previstos. A revisão dos bindings encontrou referências opacas para seleção de credencial e JSON como texto.

## Verificações no executável

1. **Janela A com o emulador.** O diagnóstico mostrou `status = ok`, avisou sobre a porta 8080 ao interromper o serviço e voltou a mostrar sucesso após reiniciar e preparar os dados. A conexão abriu com duas leituras. A página inicial aumentou o total para 52 e a página com `doc-051` para 53. Buscar `doc-001` a partir da segunda página elevou o total para 54. Formatar manteve 54 e preservou `42`, `42.0` e `9007199254740993`.
2. **Operações individuais.** O FireGo gerou um ID e releu os três campos gravados. A atualização parcial de um campo preservou o double e o inteiro exato dos outros dois. A confirmação de exclusão indicou projeto, banco, caminho e preservação das subcoleções. O contador chegou a 56 leituras, duas escritas e uma exclusão.
3. **Lote e consulta.** O conflito entre `doc-051` e um novo ID manteve duas escritas. Uma consulta direta ao emulador confirmou o conteúdo original e HTTP 404 para o novo ID. O lote válido exibiu dez IDs e levou a 12 escritas. O filtro `ordem == 99` voltou à página 1, encontrou apenas `rc8-9` e somou uma leitura.
4. **Falhas.** Com o emulador desligado, a criação exibiu “Resultado desconhecido”, destino, ID e aviso de estimativa incompleta. O contador permaneceu em 12 escritas. Ao desconectar, a tela do explorador voltou a pedir conexão. O aviso de exclusão anterior continuou visível com o destino original até ser dispensado ou fechar a janela. O processo encerrou ao fechar durante uma tentativa de reconexão.
5. **Janela B.** Uma configuração isolada com credencial fictícia ausente levou à solicitação de nova seleção. Três perfis temporários apontaram para o mesmo projeto real de desenvolvimento. Desenvolvimento e Homologação abriram com escrita local habilitada. Produção abriu em somente leitura, pediu confirmação explícita e voltou a somente leitura na reconexão. Cada sessão começou com uma leitura e zero escritas e exclusões. A configuração temporária foi removida.

## Matriz por requisito

**Passou** indica evidência para o critério no ambiente indicado. **Parcial** indica a verificação que falta. O aceite do ambiente de referência segue registrado em RNF-01.

| ID | Ambiente | Resultado | Evidência e pendência |
|---|---|---|---|
| RF-01 | IAM e Go | Passou | `TestStage8IAM` confirmou acesso por leitura e negativa de escrita. `TestCredentialValidation` e `TestProfileErrorCategories` distinguiram credencial inválida e permissão. |
| RF-02 | Go e janela B | Passou | `TestProfileBindings` criou dois perfis, reabriu a configuração, editou e removeu preservando o arquivo original. A janela B listou três perfis fictícios e solicitou nova seleção para o arquivo ausente. |
| RF-03 | Go e Vue | Parcial | A falha após iniciar a troca encerrou a sessão em `TestSwitchCancelsOldSessionAndDropsAuthorization`. A resposta tardia foi descartada pelo Vue. Falta observar a troca de perfis durante uma consulta na janela. |
| RF-04 | Vue e janela B | Parcial | A lista identificou os ambientes. A janela exibiu os três ambientes ativos e a mudança do modo de escrita. Classes de cores verificadas em Vue e no CSS compilado. Falta conferir visualmente as cores na referência Windows 11. |
| RF-05 | Go, IAM e janela B | Passou | `TestWritePolicy` e a reconexão cobriram as restrições, autorização temporária e revogação. Na janela, confirmar a autorização alterou o modo e reconectar restaurou somente leitura. |
| RF-06 | Emulador | Parcial | `TestExplorerSession` leu o descendente de um pai ausente. `TestStage8Flow` criou, leu, editou e excluiu em uma subcoleção. Falta observar a trilha completa na janela da candidata. |
| RF-07 | Emulador | Passou | `TestExplorerSession` obteve 50 + 1, releu após modificação externa e verificou o fim da coleção. |
| RF-08 | Emulador e Go | Passou | `TestQueryDocumentsInEmulator` buscou o 57º ID diretamente e distinguiu ausência. `TestQueryMessage` cobriu acesso negado. |
| RF-09 | Emulador e Vue | Passou | O filtro numérico com ordenação aninhada retornou 50 + 4 IDs na ordem esperada. Mudanças de filtro e direção invalidaram o cursor. |
| RF-10 | Go e janela A | Passou | `TestDecodeRoundTrip` e o Monaco cobriram destaque de sintaxe, edição, formatação e releitura dos números exatos. |
| RF-11 | Go e emulador | Passou | `TestDecodeRejectsInvalidValues`, `TestCreateLimits` e criação individual rejeitaram entradas inválidas antes da escrita. |
| RF-12 | Emulador | Passou | `TestCreateDocumentInEmulator` cobriu ID automático, personalizado, criação e tentativa de sobrescrita. |
| RF-13 | Emulador | Passou | `TestDocumentMutationsInEmulator` conservou dados omitidos na atualização parcial, removeu na substituição e rejeitou versão antiga e documento ausente. |
| RF-14 | Emulador e Vue | Passou | O teste de mutações excluiu o pai e releu o neto. A confirmação identifica destino e preservação das subcoleções. |
| RF-15 | Emulador e Vue | Passou | `TestCreateBatchInEmulator` verificou os dois formatos. `NewBatch.vue` permite selecionar o modo explicitamente. |
| RF-16 | Go e emulador | Passou | Lote de 100 aceito. 101 itens, ID repetido, item inválido e excesso de tamanho rejeitados. `TestCommitSizeMatchesFirestoreSDK` conferiu o tamanho enviado. |
| RF-17 | Emulador | Passou | O lote de 100 retornou IDs. Conflito em um ID manteve o original e impediu os demais. |
| RF-18 | Emulador e Vue | Parcial | Perda de resposta injetada após gravação no Go. Vue preservou destino e IDs conhecidos nas simulações. A janela mostrou a incerteza ao perder o serviço antes da tentativa. Falta simular nela a perda específica da resposta após o commit. |
| RF-19 | Go, IAM e Windows | Passou | Mensagens de credencial ausente e indisponibilidade observadas. IAM, índice, conflito e falhas simuladas produziram códigos distintos. A janela diferenciou conflito de lote e resultado desconhecido. |
| RF-20 | Emulador | Passou | `TestStage8Flow` confirmou +50, +10, +1 e reconexão com uma leitura inicial, zero escritas e zero exclusões. |
| RNF-01 | Windows 10 | Parcial | A e B abriram. A leu o diagnóstico pelo SDK. Repetir o fluxo completo no Windows 11 x64. |
| RNF-02 | Revisão e Go | Passou | Configuração, logs da aplicação, recursos e bindings revisados. `TestProfileBindings` validou a resposta pública. O único log explícito da aplicação trata falha ao iniciar o Wails. |
| RNF-03 | Go, emulador e IAM | Passou | Os bindings bloquearam escritas em somente leitura. O IAM real prevaleceu sobre a autorização local. A autorização de produção ficou na sessão. |
| RNF-04 | Go e Vue | Parcial | O cliente anterior foi invalidado e os retornos simulados mantiveram o destino de origem. Falta observar a troca durante a chamada na janela. |
| RNF-05 | Go e Windows | Passou | `TestOpeningCancelledBeforePublish` cobriu cancelamento e fechamento. O diagnóstico expirou com o emulador parado. A janela permitiu desconectar após iniciar uma leitura com o serviço parado e encerrou durante uma nova tentativa de conexão. |
| RNF-06 | Go e emulador | Passou | JSON como texto nos bindings. A releitura preservou o inteiro de alta precisão, double e texto com aparência de data. |
| RNF-07 | Emulador e Vue | Passou | Ordem conferida ID a ID em 54 resultados empatados. Na simulação, o retorno antigo não substituiu a página nova. |
| RNF-08 | Revisão e Go | Passou | `go list -deps ./internal/...` retornou zero dependências do Wails. A raiz compõe os quatro pacotes e expõe os métodos ao Vue. |

## Pendências para o aceite

- Repetir o roteiro da [especificação](08-windows-validation.md) no Windows 11 x64 com WebView2, usando a revisão final que inclua as etapas 6 e 7. Conferir em especial as cores dos três ambientes, o caminho de subcoleção e o conflito de edição em duas janelas.
- Alternar perfis com uma consulta atrasada no executável e registrar a limpeza da tela, o descarte da resposta anterior e a falha de uma nova conexão após iniciar a troca. A troca entre perfis foi observada em repouso.
- Reproduzir na janela a perda de confirmação após o servidor efetivar a escrita. A interrupção antes da tentativa e a injeção posterior ao commit no backend cobrem partes distintas do cenário.

Em 29/12/2026, a tentativa de abrir a segunda instância isolada para o teste de concorrência foi rejeitada pela revisão automática de aprovação. O teste em duas janelas continua pendente.
