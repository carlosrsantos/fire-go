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

## Teste relatado no Windows 11

O usuário informou que testou a release candidate em uma máquina Windows 11 e que o executável funcionou perfeitamente. A candidata entregue foi gerada do commit `e8670c8f1ef98f1237fb830b8c77ec90a850b873`, com SHA-256 do executável `A9C2C7D137E44A31D5DA83D67A3F93470651948FB743CCC7D9529C692AC78631`. O usuário confirmou o funcionamento da sessão somente leitura e da habilitação de escrita. Também atualizou e excluiu um documento e verificou ordenação, filtro e paginação. O usuário também informou sucesso com duas janelas em sessões diferentes, criação em lote e criação de perfil. Uma tentativa de criação em perfil sem permissão foi bloqueada. O relato não identificou o mecanismo que negou essa criação. O usuário informou que os fluxos transcorreram sem gargalos percebidos. A versão do WebView2 e os resultados dos demais cenários específicos não foram informados.

## Evidências da execução

- **Go e emulador.** `go test -count=1 ./...` e `go test -tags=integration -count=1 ./...` passaram na raiz e nos quatro pacotes internos. `go vet ./...` terminou com sucesso. A integração usou `demo-firego` em `127.0.0.1:8080`. Os scripts do README confirmaram o diagnóstico e prepararam os 51 documentos.
- **IAM.** O teste temporário `TestStage8IAM` chamou os métodos Go da aplicação com a conta de desenvolvimento indicada pelo usuário. Em uma cópia temporária do perfil, habilitou a escrita local. A conexão leu as coleções. O ID aleatório teve retorno `not_found` antes e depois de `CreateDocument`, que retornou `permission`. A desconexão funcionou. O perfil original manteve a restrição de leitura.
- **Fluxo adicional.** O teste temporário `TestStage8Flow` usou os métodos Go contra o emulador. Confirmou os deltas do contador, o CRUD em uma subcoleção, os tipos, o bloqueio de chamadas da sessão anterior, a reconexão e a desconexão. Os dois testes adicionais foram executados por sobreposição de arquivos do Go em `rc8-a`, fora do código distribuído.
- **Estado do Vue.** Verificações locais com respostas simuladas cobriram criação, lote, busca, consultas concorrentes, conflito e exclusão. Os testes exercitaram o estado dos componentes com bindings substituídos. A simulação de perda após envio em Go e o tratamento no Vue foram verificados separadamente.
- **Pacote.** Cada `build/bin` continha apenas `FireGo.exe` com 26.941.952 bytes. Os dez recursos em `frontend/dist` eram HTML, JS, CSS e fonte. A inspeção dos arquivos e a busca por marcadores de credenciais e cargas de teste nos dois executáveis identificaram apenas `camera-01`, exemplo de uso exibido por `NewBatch.vue`. A configuração real manteve os oito campos previstos. A revisão dos bindings encontrou referências opacas para seleção de credencial e JSON como texto.

## Reexecução em 29/12/2026

No commit `e8670c8f1ef98f1237fb830b8c77ec90a850b873`, a suíte `go test -tags=integration -count=1 ./...` passou em todos os pacotes com o Firestore Emulator local. Ela inclui conflitos de versão e perda de resposta após gravação individual, lote, atualização e exclusão. Os testes locais de estado Vue `stage67-ui-state.mjs`, `stage5-ui-state.mjs` e `rc8-create.mjs`, mantidos em `.tools`, passaram novamente para respostas atrasadas, troca de sessão, conflito e resultado desconhecido. Esses testes usam bindings simulados e dependem dos arquivos locais ignorados pelo Git.
## Verificações no executável

1. **Janela A com o emulador.** O diagnóstico mostrou `status = ok`, avisou sobre a porta 8080 ao interromper o serviço e voltou a mostrar sucesso após reiniciar e preparar os dados. A conexão abriu com duas leituras. A página inicial aumentou o total para 52 e a página com `doc-051` para 53. Buscar `doc-001` a partir da segunda página elevou o total para 54. Formatar manteve 54 e preservou `42`, `42.0` e `9007199254740993`.
2. **Operações individuais.** O FireGo gerou um ID e releu os três campos gravados. A atualização parcial de um campo preservou o double e o inteiro exato dos outros dois. A confirmação de exclusão indicou projeto, banco, caminho e preservação das subcoleções. O contador chegou a 56 leituras, duas escritas e uma exclusão.
3. **Lote e consulta.** O conflito entre `doc-051` e um novo ID manteve duas escritas. Uma consulta direta ao emulador confirmou o conteúdo original e HTTP 404 para o novo ID. O lote válido exibiu dez IDs e levou a 12 escritas. O filtro `ordem == 99` voltou à página 1, encontrou apenas `rc8-9` e somou uma leitura.
4. **Falhas.** Com o emulador desligado, a criação exibiu “Resultado desconhecido”, destino, ID e aviso de estimativa incompleta. O contador permaneceu em 12 escritas. Ao desconectar, a tela do explorador voltou a pedir conexão. O aviso de exclusão anterior continuou visível com o destino original até ser dispensado ou fechar a janela. O processo encerrou ao fechar durante uma tentativa de reconexão.
5. **Janela B.** Uma configuração isolada com credencial fictícia ausente levou à solicitação de nova seleção. Três perfis temporários apontaram para o mesmo projeto real de desenvolvimento. Desenvolvimento e Homologação abriram com escrita local habilitada. Produção abriu em somente leitura, pediu confirmação explícita e voltou a somente leitura na reconexão. Cada sessão começou com uma leitura e zero escritas e exclusões. A configuração temporária foi removida.

## Cenários controlados na interface

Em uma cópia local do commit `e8670c8f1ef98f1237fb830b8c77ec90a850b873`, compilada em Windows 10, foram introduzidas duas intervenções exclusivamente para o teste. A listagem da coleção `explorador` reteve a resposta já recebida por 12 segundos. A criação em `falha-confirmacao-local` chamou o Firestore Emulator e, após sucesso, devolveu um erro `Unavailable` simulado ao fluxo normal da aplicação. A versão instrumentada fica em `.tools/ui8-instrumented`.

- Na janela, uma consulta em andamento foi seguida da troca da sessão do emulador com escrita para uma nova sessão somente leitura. Após o retorno atrasado, a coleção e o documento anteriores continuaram sem seleção e o contador da nova sessão permaneceu em duas leituras e zero escritas e exclusões. O cenário usou duas sessões do mesmo emulador.
- Um documento vazio foi criado com ID automático. A interface mostrou **Resultado desconhecido**, o caminho e o ID original, sem incrementar escritas, e sinalizou estimativa incompleta. **Conferir documento** abriu o mesmo documento gravado no emulador. A coleção apresentou um único documento.
- Com esse documento aberto para edição, uma alteração externa local criou uma nova versão. Ao tentar substituir o documento com a versão anterior, a interface exibiu o conflito e exigiu releitura. Uma leitura independente confirmou a preservação do campo alterado externamente.

Os testes ocorreram no emulador local `demo-firego`, sem alterar o executável da release candidate. A troca efetiva entre perfis distintos e a falha da nova conexão durante uma consulta seguem pendentes de observação na janela. O teste em duas janelas também continua pendente. A confirmação perdida foi observada na interface para criação individual. Os testes Go exercitam ainda lote, atualização e exclusão.
## Cenários complementares na interface

Os testes usaram o Firestore Emulator em `demo-firego` no Windows 10. A cópia instrumentada de `e8670c8`, em `.tools/ui8-instrumented`, foi compilada com atraso de 12 segundos após a listagem de `explorador` e injeção de erro `Unavailable` após gravações bem-sucedidas nos destinos exclusivos do teste.

- **Troca e falha.** Os perfis fictícios A e B foram selecionados pela tela de conexões durante uma consulta atrasada. A nova sessão ficou somente leitura com a seleção limpa e os contadores reiniciados, mesmo depois de entregue a resposta antiga. Outra consulta atrasada foi seguida pela conexão ao perfil de falha e a interface mostrou estado desconectado e erro de rede. A instrumentação encaminhou esses perfis diretamente às sessões do emulador e simulou a falha depois de iniciar a troca. A seleção de perfil, a apresentação e o descarte foram verificados na janela. O caminho normal de autenticação e abertura de perfis reais permanece coberto pelos testes de Go e pelo teste de IAM, sem essa mesma combinação temporal na interface.
- **Confirmações perdidas.** Após uma atualização parcial efetiva, a janela mostrou resultado desconhecido, destino e estimativa incompleta. Após uma exclusão efetiva, mostrou o mesmo aviso e a releitura confirmou ausência. Após um lote efetivo de dois documentos, mostrou resultado desconhecido, destino e os dois IDs. Uma consulta independente confirmou o valor atualizado, a ausência do documento excluído e a presença dos dois itens. O contador não registrou confirmação para as operações incertas.
- **Conflito em duas janelas.** A release candidate e a cópia instrumentada leram o mesmo documento. A cópia instrumentada salvou uma substituição e a release candidate tentou salvar a versão anterior. A segunda janela exibiu o conflito e solicitou releitura. O valor da primeira gravação foi confirmado no emulador.
- **Subcoleção.** Na release candidate, informar `pai-ausente` abriu a coleção filha. A trilha exibiu `explorador / pai-ausente / detalhes` e a lista mostrou `filho`.

Os testes complementam as evidências anteriores. Os perfis e as falhas injetadas são exclusivos da cópia local. A release candidate continua identificada pelo hash registrado acima.
## Matriz por requisito

**Passou** indica evidência para o critério no ambiente indicado. **Parcial** indica a verificação que falta. O aceite do ambiente de referência segue registrado em RNF-01.

| ID | Ambiente | Resultado | Evidência e pendência |
|---|---|---|---|
| RF-01 | IAM e Go | Passou | `TestStage8IAM` confirmou acesso por leitura e negativa de escrita. `TestCredentialValidation` e `TestProfileErrorCategories` distinguiram credencial inválida e permissão. |
| RF-02 | Go e janela B | Passou | `TestProfileBindings` criou dois perfis, reabriu a configuração, editou e removeu preservando o arquivo original. A janela B listou três perfis fictícios e solicitou nova seleção para o arquivo ausente. |
| RF-03 | Go e Vue | Parcial | A falha após iniciar a troca encerrou a sessão em `TestSwitchCancelsOldSessionAndDropsAuthorization`. A resposta tardia foi descartada no Vue e na janela ao trocar sessões do emulador. Perfis fictícios distintos foram selecionados na janela durante uma consulta atrasada. A conexão desses perfis foi encaminhada diretamente ao emulador na cópia instrumentada. |
| RF-04 | Vue e janela B | Parcial | A lista identificou os ambientes. A janela exibiu os três ambientes ativos e a mudança do modo de escrita. Classes de cores verificadas em Vue e no CSS compilado. Falta conferir visualmente as cores na referência Windows 11. |
| RF-05 | Go, IAM e janela B | Passou | `TestWritePolicy` e a reconexão cobriram as restrições, autorização temporária e revogação. Na janela, confirmar a autorização alterou o modo e reconectar restaurou somente leitura. |
| RF-06 | Emulador e release candidate | Passou | Os testes Go cobriram operações na subcoleção. A janela exibiu a trilha completa e o documento filho de um pai ausente. |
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
| RF-17 | Emulador e Windows 11 | Passou | O lote de 100 retornou IDs. Conflito em um ID manteve o original e impediu os demais. O usuário relatou criação em lote bem-sucedida no Windows 11. |
| RF-18 | Emulador e interface instrumentada | Passou | Perda de resposta injetada após gravação no Go. Vue preservou destino e IDs conhecidos nas simulações. A janela mostrou a incerteza ao perder o serviço antes da tentativa. A janela confirmou o tratamento após uma criação efetivada, com falha injetada na cópia de teste. Na cópia instrumentada, a janela exibiu incerteza após lote, atualização e exclusão efetivados no emulador. Os resultados foram conferidos. |
| RF-19 | Go, IAM e Windows | Passou | Mensagens de credencial ausente e indisponibilidade observadas. IAM, índice, conflito e falhas simuladas produziram códigos distintos. A janela diferenciou conflito de lote e resultado desconhecido. |
| RF-20 | Emulador | Passou | `TestStage8Flow` confirmou +50, +10, +1 e reconexão com uma leitura inicial, zero escritas e zero exclusões. |
| RNF-01 | Windows 10 | Parcial | A e B abriram no Windows 10. A leu o diagnóstico pelo SDK. O usuário relatou o funcionamento da release candidate no Windows 11. O usuário confirmou somente leitura, habilitação de escrita, atualização, exclusão, ordenação, filtro e paginação. O usuário também confirmou lote, criação de perfil, bloqueio de criação em perfil sem permissão e uso de duas janelas em sessões diferentes. |
| RNF-02 | Revisão e Go | Passou | Configuração, logs da aplicação, recursos e bindings revisados. `TestProfileBindings` validou a resposta pública. O único log explícito da aplicação trata falha ao iniciar o Wails. |
| RNF-03 | Go, emulador e IAM | Passou | Os bindings bloquearam escritas em somente leitura. O IAM real prevaleceu sobre a autorização local. A autorização de produção ficou na sessão. |
| RNF-04 | Go e Vue | Parcial | O cliente anterior foi invalidado e os retornos simulados mantiveram o destino de origem. A janela descartou o retorno após trocar sessões do mesmo emulador. A troca de perfis fictícios foi observada na janela com encaminhamento instrumentado para o emulador. |
| RNF-05 | Go e Windows | Passou | `TestOpeningCancelledBeforePublish` cobriu cancelamento e fechamento. O diagnóstico expirou com o emulador parado. A janela permitiu desconectar após iniciar uma leitura com o serviço parado e encerrou durante uma nova tentativa de conexão. |
| RNF-06 | Go e emulador | Passou | JSON como texto nos bindings. A releitura preservou o inteiro de alta precisão, double e texto com aparência de data. |
| RNF-07 | Emulador e Vue | Passou | Ordem conferida ID a ID em 54 resultados empatados. Na simulação, o retorno antigo não substituiu a página nova. |
| RNF-08 | Revisão e Go | Passou | `go list -deps ./internal/...` retornou zero dependências do Wails. A raiz compõe os quatro pacotes e expõe os métodos ao Vue. |

## Pendências para o aceite

- Verificar no Windows 11 os cenários do roteiro cuja execução não foi informada, incluindo as cores dos ambientes.
- Se necessário para o aceite, repetir a troca de perfis reais durante uma consulta atrasada na interface. O cenário observado usou perfis fictícios com conexão instrumentada ao emulador.
- A perda de confirmação de criação, lote, atualização e exclusão foi verificada na interface com falhas injetadas após gravações no emulador.

Em 29/12/2026, uma tentativa anterior de abrir a segunda instância isolada foi rejeitada pela revisão automática. O teste em duas janelas foi posteriormente executado com autorização e está descrito acima.
