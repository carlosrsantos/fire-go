# FireGo — Resultados da validação da etapa 8

**28–29/12/2026 · Etapa aceita em 29/12/2026** · [Especificação aprovada](08-windows-validation.md) · [Critérios de aceite](../REQUIREMENTS.md)

O usuário aceitou a Etapa 8 e a validação do MVP com base nas evidências registradas neste relatório. Os 28 requisitos constam como aprovados na matriz, considerando testes Go, emulador, IAM, candidata no Windows 11 e interface instrumentada no Windows 10 e 11. O aceite reconhece as limitações de execução descritas ao final; ele não afirma que cada cenário foi repetido na candidata distribuída ou no Windows 11. A publicação permanece uma decisão separada.

## Candidata e ambiente

A revisão principal `cc490c6` terminava na etapa 5. Para incluir as etapas 6 e 7 ainda na árvore de trabalho, a validação usou uma cópia dos arquivos versionados e dos novos arquivos de implementação e documentação. O snapshot Git local `9f9da2c1f75cbe5c0258314708f222fa6bb17450` fica em `.tools/rc8-source`, fora do histórico principal. Para reproduzir a candidata em outra máquina, identificar a revisão correspondente no repositório principal.

- Windows 10 Home Single Language 22H2 x64, build 19045, WebView2 159.0.4402.78. Esta execução cobre compatibilidade local. A execução posterior de referência está em [Continuação no Windows 11](#continuação-no-windows-11-em-29122026).
- Go 1.26.12, Wails 2.17.4, Node.js 24.19.0, npm 12.0.2, JDK 25.0.5.1 e Firebase CLI 16.0.1.
- Os dois clones começaram limpos. `wails doctor`, `wails build` e abertura da janela funcionaram em ambos. Após o build, o Git sinalizou `go.mod` por finais de linha. A comparação normalizada ficou vazia.

| Clone em `.tools/` | SHA-256 de `build/bin/FireGo.exe` |
|---|---|
| `rc8-a` | `513A373AC2FBB94C0D584B37A5DD0ED82FADB74CC30E554EC55382139E71AD49` |
| `rc8-b` | `61C51D52E9A937D0024394E230B3A7B7B1530BDD9D892EDB71440FA876064875` |

## Teste relatado no Windows 11

O usuário confirmou a execução da candidata `e8670c8f1ef98f1237fb830b8c77ec90a850b873` no Windows 11, com SHA-256 `A9C2C7D137E44A31D5DA83D67A3F93470651948FB743CCC7D9529C692AC78631`. O relato cobre criação em lote, atualização, exclusão, filtro, ordenação, paginação, criação e uso de perfis, duas janelas em sessões diferentes, somente leitura e habilitação de escrita. Uma tentativa de criação em perfil sem permissão foi bloqueada. O mecanismo da negativa e as versões do Windows 11 e do WebView2 dessa máquina não foram informados. O relato sobre duas janelas confirma o uso em sessões diferentes. O conflito ao gravar a versão antiga de um mesmo documento tem evidência separada no Windows 10.

## Evidências da execução

- **Go e emulador.** `go test -count=1 ./...` e `go test -tags=integration -count=1 ./...` passaram na raiz e nos quatro pacotes internos. `go vet ./...` terminou com sucesso. A integração usou `demo-firego` em `127.0.0.1:8080`. Os scripts do README confirmaram o diagnóstico e prepararam os 51 documentos.
- **IAM.** O teste temporário `TestStage8IAM` chamou os métodos Go da aplicação com a conta de desenvolvimento indicada pelo usuário. Em uma cópia temporária do perfil, habilitou a escrita local. A conexão leu as coleções. O ID aleatório teve retorno `not_found` antes e depois de `CreateDocument`, que retornou `permission`. A desconexão funcionou. O perfil original manteve a restrição de leitura.
- **Fluxo adicional.** O teste temporário `TestStage8Flow` usou os métodos Go contra o emulador. Confirmou os deltas do contador, o CRUD em uma subcoleção, os tipos, o bloqueio de chamadas da sessão anterior, a reconexão e a desconexão. Os dois testes adicionais foram executados por sobreposição de arquivos do Go em `rc8-a`, fora do código distribuído.
- **Estado do Vue.** Verificações locais com respostas simuladas cobriram criação, lote, busca, consultas concorrentes, conflito e exclusão. Os testes exercitaram o estado dos componentes com bindings substituídos. A simulação de perda após envio em Go e o tratamento no Vue foram verificados separadamente.
- **Pacote.** Cada `build/bin` continha apenas `FireGo.exe` com 26.941.952 bytes. Os dez recursos em `frontend/dist` eram HTML, JS, CSS e fonte. A inspeção dos arquivos e a busca por marcadores de credenciais e cargas de teste nos dois executáveis identificaram apenas `camera-01`, exemplo de uso exibido por `NewBatch.vue`. A configuração real manteve os oito campos previstos. A revisão dos bindings encontrou referências opacas para seleção de credencial e JSON como texto.

## Reexecução em 29/12/2026

No commit `e8670c8f1ef98f1237fb830b8c77ec90a850b873`, a suíte `go test -tags=integration -count=1 ./...` passou em todos os pacotes com o Firestore Emulator local. Ela inclui conflitos de versão e perda de resposta após gravação individual, lote, atualização e exclusão. Os testes locais de estado Vue `stage67-ui-state.mjs`, `stage5-ui-state.mjs` e `rc8-create.mjs`, mantidos em `.tools`, passaram novamente para respostas atrasadas, troca de sessão, conflito e resultado desconhecido. Esses testes usam bindings simulados e dependem dos arquivos locais ignorados pelo Git.

## Verificações no executável no Windows 10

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

Os testes ocorreram no emulador local `demo-firego`, sem alterar o executável da release candidate. Nesta execução, a confirmação perdida foi observada na interface para criação individual. Os testes Go exercitam ainda lote, atualização e exclusão. Os cenários de troca entre perfis fictícios, falha da nova conexão, conflito em duas janelas e perda de confirmação das outras operações foram executados posteriormente.

## Cenários complementares na interface

Os testes usaram o Firestore Emulator em `demo-firego` no Windows 10. A cópia instrumentada de `e8670c8`, em `.tools/ui8-instrumented`, foi compilada com atraso de 12 segundos após a listagem de `explorador` e injeção de erro `Unavailable` após gravações bem-sucedidas nos destinos exclusivos do teste.

- **Troca e falha.** Os perfis fictícios A e B foram selecionados pela tela de conexões durante uma consulta atrasada. A nova sessão ficou somente leitura com a seleção limpa e os contadores reiniciados, mesmo depois de entregue a resposta antiga. Outra consulta atrasada foi seguida pela conexão ao perfil de falha e a interface mostrou estado desconectado e erro de rede. A instrumentação encaminhou esses perfis diretamente às sessões do emulador e simulou a falha depois de iniciar a troca. A seleção de perfil, a apresentação e o descarte foram verificados na janela. O caminho normal de autenticação e abertura de perfis reais permanece coberto pelos testes de Go e pelo teste de IAM, sem essa mesma combinação temporal na interface.
- **Confirmações perdidas.** Após uma atualização parcial efetiva, a janela mostrou resultado desconhecido, destino e estimativa incompleta. Após uma exclusão efetiva, mostrou o mesmo aviso e a releitura confirmou ausência. Após um lote efetivo de dois documentos, mostrou resultado desconhecido, destino e os dois IDs. Uma consulta independente confirmou o valor atualizado, a ausência do documento excluído e a presença dos dois itens. O contador não registrou confirmação para as operações incertas.
- **Conflito em duas janelas.** A release candidate e a cópia instrumentada leram o mesmo documento. A cópia instrumentada salvou uma substituição e a release candidate tentou salvar a versão anterior. A segunda janela exibiu o conflito e solicitou releitura. O valor da primeira gravação foi confirmado no emulador.
- **Subcoleção.** Na release candidate, informar `pai-ausente` abriu a coleção filha. A trilha exibiu `explorador / pai-ausente / detalhes` e a lista mostrou `filho`.

Os testes complementam as evidências anteriores. Os perfis e as falhas injetadas são exclusivos da cópia local. A release candidate continua identificada pelo hash registrado acima.

## Continuação no Windows 11 em 29/12/2026

O ambiente desta execução foi Windows 11 Pro x64 26H2, build 26300.10253, com WebView2 Evergreen 159.0.4402.78. A identificação veio do campo `Branding` de `wails doctor` e da versão do runtime instalado. As ferramentas foram Go 1.26.12, Wails 2.17.4, Node.js 24.19.0, npm 12.0.2, Temurin JDK 25.0.5.1 e Firebase CLI 16.0.1 com Firestore Emulator 1.23.0.

| Artefato do commit `e8670c8` | SHA-256 | Verificação |
|---|---|---|
| Candidata distribuída | `A9C2C7D137E44A31D5DA83D67A3F93470651948FB743CCC7D9529C692AC78631` | Hash conferido e execução no emulador pela janela. |
| Checkout limpo `.tools/rc8-win11-a-clean` | `08269D3A4497317A0EEFF51ECC211EFE1CF278C606829E150DCCA22B3DBD8BF8` | Build, abertura e diagnóstico `status = ok` no emulador. |
| Checkout limpo `.tools/rc8-win11-b-clean` | `8C203B801C450AEA190939524193C2F1D26EFCBDD81928EE7CC763961D3A6241` | Build, abertura e diagnóstico `status = ok` no emulador. |
| Cópia instrumentada `.tools/rc8-win11-instrumented` | `852E892E8B24EEA5C89FFDFED74BCC409191F03C36A5F99100A0A20618D73B3B` | Indicadores de ambiente e troca de perfis com resposta atrasada. |

- **Compilação e automação.** `wails doctor` e `wails build` foram executados nos dois checkouts do mesmo commit. A primeira compilação de A coincidiu com a de B e falhou ao executar o `wailsbindings.exe` compartilhado. Repetir A após o término dos demais builds funcionou. Os dois checkouts permaneceram limpos. No checkout B, `go test -count=1 ./...`, `go vet ./...` e `go test -tags=integration -count=1 -v ./...` passaram. A integração executou os testes com `FIRESTORE_EMULATOR_HOST=127.0.0.1:8080`. `go list -deps ./internal/...` retornou zero correspondências de Wails.
- **Candidata distribuída.** Os scripts `check-emulator.cjs` e `seed-explorer.cjs` prepararam `demo-firego`. O diagnóstico exibiu **Leitura concluída** e `status = ok`, mostrou a mensagem de indisponibilidade na porta 8080 após parar o emulador e voltou a exibir `status = ok` na mesma janela após reiniciar e preparar os dados. No Explorador, abrir a primeira página acrescentou 50 leituras. Formatar no Monaco manteve o contador em 53 após abrir o documento. A criação de `explorador/JaOiRsfsQzGVQajXSppZ` com ID automático acrescentou uma escrita. A releitura exibiu `9007199254740993`, `42`, `42.0` e a string `"2026-12-29"`. O total chegou a 54 leituras, uma escrita e zero exclusões. Em **Conexões → Desconectar**, a janela mostrou **Desconectado** e **Conexão encerrada**.
- **Cores e modos.** Na cópia instrumentada, a aba **Conexões** mostrou `demo-firego-dev / (default)` em verde com escrita habilitada, `demo-firego-stage / (default)` em amarelo com escrita habilitada e `demo-firego-prod / (default)` em vermelho com somente leitura. A instrumentação encaminhou a abertura dos perfis ao emulador e manteve os componentes Vue, a política da sessão e os estilos da candidata.
- **Troca durante consulta.** Na cópia instrumentada, abrir `explorador/doc-001`, aplicar a ordenação por ID e avançar reteve por 35 segundos a segunda página de `demo-firego-dev`. O registro local `.tools/rc8-win11-controlled/events.log` anotou a retenção às 18:28:45, a leitura de acesso de `demo-firego-stage` às 18:28:54 e a entrega da página antiga às 18:29:20. Antes e depois da entrega, o Explorador mostrou apenas a coleção `stage`, sem página ou editor anteriores, com duas leituras e zero escritas e exclusões.
- **Falha durante troca.** Com outra página de `demo-firego-dev` retida às 18:30:11, a conexão ao perfil `demo-firego-fail` iniciou a troca e recebeu o erro injetado às 18:30:19. A interface mostrou **Desconectado** e **O Firestore não respondeu. Confira a rede e tente novamente.** O Explorador continuou pedindo conexão após a entrega da página antiga às 18:30:46. Os horários são locais (UTC−03:00). Os dois cenários usaram perfis fictícios e não exercitaram nessa execução a troca com autenticação e acesso ao projeto controlado.

## Perfis reais e confirmação tardia em 29/12/2026

No Windows 10, uma cópia do commit `a7717858457c9679b59f31fc431280c064795b05` foi compilada para este teste. Usou-se o fluxo normal de conexão ao Firestore real com três perfis em configuração isolada: dois para o mesmo projeto de desenvolvimento e banco, um com escrita habilitada e outro em somente leitura, e um terceiro para um banco inexistente. A configuração original foi preservada. A cópia reteve por 25 segundos as respostas das consultas e, no caso da criação de teste, reteve a resposta de sucesso **após** a gravação ter sido confirmada pelo Firestore. O executável da candidata não foi alterado.

- **Troca durante consulta.** Com uma listagem exibindo “Carregando documentos…”, a troca para o segundo perfil concluiu com somente leitura, contadores reiniciados e Explorador na raiz, sem seleção da coleção anterior. Os dois perfis apontavam para o mesmo banco; essa observação não demonstra isolamento entre destinos diferentes.
- **Falha de conexão.** Após iniciar outra consulta, a tentativa de abrir o perfil com banco inexistente exibiu “O banco informado não foi encontrado” e deixou a sessão desconectada. Não foi registrado o instante de entrega da consulta anterior em relação à falha, portanto este teste não comprova o descarte de uma resposta que chegue depois dela.
- **Resposta tardia de criação.** A criação de um documento fictício foi iniciada no primeiro perfil. Durante “Aguarde…”, o segundo perfil foi conectado. A interface apresentou somente leitura e zero escritas na nova sessão. Depois do atraso, exibiu “Documento criado” com o destino original, e o documento apareceu na leitura da coleção. Como a intervenção ocorreu depois da confirmação do servidor, o teste demonstra tratamento de resposta tardia, sem simular uma gravação ainda pendente no Firestore nem perda de confirmação. Também não verifica direcionamento entre bancos diferentes.

O documento de teste permaneceu em `firego_validacao_sessao/VCZRBoEsV9zkXXFQo9t8` no banco de desenvolvimento. Essas evidências foram complementadas pelos cenários entre projetos distintos a seguir.

## Troca entre projetos reais em 29/12/2026

No Windows 10, o fluxo normal de conexão foi exercitado com dois projetos reais de desenvolvimento, `go-fire-6d7ac` e `fire-go-ff8ac`, e um perfil de banco inexistente. Usou-se uma configuração isolada e uma cópia instrumentada do commit `a771785`; a comparação com `e8670c8` não indicou alterações fora da documentação. A candidata distribuída não foi modificada. As consultas retiveram a resposta por 35 segundos; uma criação na coleção de teste foi retida antes de chamar o SDK. Os horários abaixo são locais (UTC−03:00).

- **Troca bem-sucedida durante consulta.** A resposta de uma listagem no primeiro projeto foi retida às 19:18:12 e entregue às 19:18:47. Antes da entrega, o segundo projeto foi conectado e mostrou-se sem coleções. Após a entrega, continuou na raiz, sem documentos selecionados, com duas leituras e zero escritas e exclusões. A resposta antiga não apareceu no novo destino.
- **Escrita pendente durante troca.** A criação foi preparada no segundo projeto e retida antes do envio às 19:19:11; o primeiro projeto foi conectado enquanto a interface mostrava “Aguarde…”. Às 19:19:46, a chamada ao SDK retornou `Canceled`. A interface mostrou “Resultado desconhecido” com o projeto e o ID originais; a nova sessão permaneceu com zero escritas. Na conferência, o segundo projeto continuou sem coleções e a busca do mesmo ID no primeiro retornou documento inexistente. O teste cobre cancelamento antes do envio, não uma operação já recebida pelo servidor; a confirmação tardia de gravação efetivada tem evidência separada acima.
- **Falha durante consulta.** Outra resposta do primeiro projeto foi retida às 19:20:02. A conexão ao banco inexistente retornou “O banco informado não foi encontrado” e deixou o Explorador desconectado. Depois da entrega registrada às 19:20:37, o Explorador continuou solicitando conexão, sem exibir os dados anteriores.

Os cenários complementam os testes Go de sessão e de escrita pendente. A instrumentação força a ordem dos eventos e é parte da evidência, não da release candidate.

## Matriz por requisito

**Passou** indica evidência para o critério no ambiente indicado. O ambiente de referência está coberto em RNF-01. O aceite considera as limitações registradas após a matriz.

| ID | Ambiente | Resultado | Evidência e pendência |
|---|---|---|---|
| RF-01 | IAM e Go | Passou | `TestStage8IAM` confirmou acesso por leitura e negativa de escrita. `TestCredentialValidation` e `TestProfileErrorCategories` distinguiram credencial inválida e permissão. |
| RF-02 | Go e janela B | Passou | `TestProfileBindings` criou dois perfis, reabriu a configuração, editou e removeu preservando o arquivo original. A janela B listou três perfis fictícios e solicitou nova seleção para o arquivo ausente. |
| RF-03 | Go e Windows instrumentado | Passou | Testes Go cobriram encerramento da sessão. Na cópia instrumentada, o fluxo normal de conexão a dois projetos reais descartou a consulta atrasada após troca bem-sucedida; uma falha real de banco inexistente deixou o Explorador desconectado após outra resposta atrasada. |
| RF-04 | Windows 10 e Windows 11 instrumentado | Passou | A janela B demonstrou a mudança do modo de escrita. No Windows 11, a interface da cópia instrumentada exibiu projeto, banco e modo efetivo e mostrou os indicadores verde, amarelo e vermelho nas respectivas sessões. |
| RF-05 | Go, IAM e janela B | Passou | `TestWritePolicy` e a reconexão cobriram as restrições, autorização temporária e revogação. Na janela, confirmar a autorização alterou o modo e reconectar restaurou somente leitura. |
| RF-06 | Emulador e release candidate | Passou | Os testes Go cobriram operações na subcoleção. A janela exibiu a trilha completa e o documento filho de um pai ausente. |
| RF-07 | Emulador | Passou | `TestExplorerSession` obteve 50 + 1, releu após modificação externa e verificou o fim da coleção. |
| RF-08 | Emulador e Go | Passou | `TestQueryDocumentsInEmulator` buscou o 57º ID diretamente e distinguiu ausência. `TestQueryMessage` cobriu acesso negado. |
| RF-09 | Emulador e Vue | Passou | O filtro numérico com ordenação aninhada retornou 50 + 4 IDs na ordem esperada. Mudanças de filtro e direção invalidaram o cursor. |
| RF-10 | Go e Windows 10 e 11 | Passou | `TestDecodeRoundTrip` e o Monaco cobriram destaque de sintaxe, edição, formatação e releitura dos números exatos. Reproduzido na candidata distribuída no Windows 11. |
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
| RNF-01 | Windows 11 x64 e WebView2 Evergreen | Passou | Dois checkouts limpos geraram executáveis que abriram. Na candidata distribuída, o diagnóstico passou pelo SDK, apresentou a falha e se recuperou após o reinício do emulador. Navegação, criação individual, releitura e desconexão foram observadas. Os demais fluxos relatados pelo usuário constam acima. |
| RNF-02 | Revisão e Go | Passou | Configuração, logs da aplicação, recursos e bindings revisados. `TestProfileBindings` validou a resposta pública. O único log explícito da aplicação trata falha ao iniciar o Wails. |
| RNF-03 | Go, emulador e IAM | Passou | Os bindings bloquearam escritas em somente leitura. O IAM real prevaleceu sobre a autorização local. A autorização de produção ficou na sessão. |
| RNF-04 | Go e Windows instrumentado | Passou | Testes Go cobriram a invalidação e o vínculo da escrita à sessão original. Na interface instrumentada, perfis reais de projetos distintos descartaram a consulta anterior; uma escrita retida antes do envio foi cancelada e seu resultado desconhecido manteve o destino original. A confirmação tardia após gravação efetiva foi observada separadamente. |
| RNF-05 | Go e Windows | Passou | `TestOpeningCancelledBeforePublish` cobriu cancelamento e fechamento. O diagnóstico expirou com o emulador parado. A janela permitiu desconectar após iniciar uma leitura com o serviço parado e encerrou durante uma nova tentativa de conexão. |
| RNF-06 | Go, emulador e Windows 11 | Passou | JSON como texto nos bindings. Na candidata, formatação, gravação e releitura preservaram o inteiro de alta precisão, a distinção entre inteiro e double e a string com aparência de data. |
| RNF-07 | Emulador e Vue | Passou | Ordem conferida ID a ID em 54 resultados empatados. Na simulação, o retorno antigo não substituiu a página nova. |
| RNF-08 | Revisão e Go | Passou | `go list -deps ./internal/...` retornou zero dependências do Wails. A raiz compõe os quatro pacotes e expõe os métodos ao Vue. |

## Limitações reconhecidas no aceite

- **Roteiro do Windows 11.** O relato de uso de perfis e duas janelas não detalha persistência após reinício, credencial ausente ou conflito de versões entre janelas. O relato de operações não detalha os dois formatos de lote, os dois modos de atualização, as subcoleções após exclusão ou os deltas de lote e exclusão. Esses cenários têm evidências em outros ambientes na matriz e não foram confirmados no Windows 11. A perda de confirmação após gravação foi observada na interface instrumentada no Windows 10 e reexecutada em Go no Windows 11.
- **Instrumentação.** A troca entre projetos reais e as respostas atrasadas foram verificadas em cópia instrumentada no Windows 10. A escrita foi retida antes de chamar o SDK e retornou cancelamento; a evidência não demonstra uma escrita já recebida pelo servidor durante a troca. O tratamento de uma confirmação tardia após gravação efetiva foi verificado separadamente.

Em 29/12/2026, uma tentativa anterior de abrir a segunda instância isolada foi rejeitada pela revisão automática. O teste em duas janelas foi posteriormente executado com autorização e está descrito acima.
