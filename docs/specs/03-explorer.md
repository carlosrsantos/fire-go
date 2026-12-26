# FireGo — Etapa 3 · Navegação e editor em modo de leitura

**Versão 0.1 · Aprovada em 26/12/2026**

## 1. Entrega e limites

Percorrer coleções e subcoleções da sessão ativa, listar documentos em páginas de 50 IDs e abrir o documento selecionado no Monaco com destaque de sintaxe e formatação de FireGo Extended JSON. A tela do explorador funciona em modo de leitura, independentemente da autorização de escrita da sessão.

A etapa cobre a parcela de navegação e visualização de RF-06 e RF-10, além de RF-03, RF-07, RF-20 e RNF-04, RNF-06 e RNF-07. Criação, atualização, exclusão, busca por ID, filtros e ordenação configurável ficam nas etapas correspondentes do roteiro. O codec desta entrega precisa converter valores do Firestore para texto. A conversão de entrada para gravação será implementada na etapa 4.

[Roteiro](../ROADMAP.md#3-navegação-e-editor-em-modo-de-leitura) · [Requisitos](../REQUIREMENTS.md) · [Arquitetura](../ARCHITECTURE.md) · [FireGo Extended JSON](../EXTENDED_JSON.md)

## 2. Experiência na janela

- **Entrada.** Adicionar **Explorador** à navegação. Com sessão ativa, mostrar projeto, banco, ambiente, indicador **Visualização** e estimativa da sessão. Carregar a primeira página de coleções raiz ao abrir a aba pela primeira vez naquela sessão. Sem sessão, indicar como voltar a **Conexões**.
- **Coleções e documentos.** Na árvore lateral, carregar coleções e subcoleções quando o usuário abrir um ramo. Ao selecionar uma coleção, mostrar a primeira página de documentos, com ID e controles **Anterior**, **Próxima** e **Atualizar**. Abrir um documento carrega o conteúdo e mostra o caminho relativo completo, com etapas clicáveis para voltar a um ancestral.
- **Editor.** Mostrar o conteúdo no Monaco em modo somente leitura. Permitir selecionar, copiar e formatar o JSON localmente. A abertura de um documento substitui o conteúdo anterior. Indicar carregamento, ausência de dados e erros com texto distinto.
- **Atualizar.** Na lista de documentos, voltar à primeira página e limpar a seleção. No painel de um documento, reler somente o documento. Quando a atualização falhar ou o documento tiver sido removido, indicar o resultado da tentativa e limpar o conteúdo antigo. Ramo de coleções pode ser recarregado sob demanda.
- **Trocar de sessão.** Limpar árvore, cursores, seleção e editor ao mudar o ID da sessão ou desconectar. Reabrir o explorador na nova conexão começa na raiz. Alternar abas na mesma sessão preserva o estado e não repete consultas por si só.

## 3. Decisões aprovadas

### Subcoleções de um pai inexistente

Na coleção, oferecer **Abrir subcoleções por ID**. O usuário informa o ID conhecido de um documento pai. A árvore monta o caminho relativo e lista as coleções filhas diretamente desse caminho, mesmo que o pai tenha sido excluído ou jamais criado. O pai pode aparecer como etapa do caminho sem ser listado entre os documentos existentes. Se o usuário tentar abrir seu conteúdo e a leitura retornar que ele está ausente, manter a navegação pelas subcoleções disponível.

Por exemplo, em `lojas`, informar `sp` pode revelar `lojas/sp/produtos` mesmo que `lojas/sp` não exista. O fluxo usa o ID dentro da coleção já selecionada. A listagem comum continua mostrando documentos existentes. Descobrir automaticamente todos os ancestrais ausentes permanece fora desta entrega.

A decisão de acesso por ID consta na ADR-017. O teste de integração deve criar um descendente, excluir o pai, listar as coleções pelo caminho do pai e abrir o descendente sem recriar o pai. [Subcoleções de documentos excluídos](https://firebase.google.com/docs/firestore/manage-data/delete-data) · [API de listagem de coleções](https://docs.cloud.google.com/firestore/docs/reference/rest/v1/projects.databases.documents/listCollectionIds)

### Paginação sem leitura antecipada

Para documentos, usar uma consulta ordenada pelo ID, com projeção de IDs, limite 50 e cursor `StartAfter` no último ID recebido. A janela pede os campos somente quando o documento é aberto. Manter a pilha dos cursores iniciais para voltar uma página. **Anterior** consulta novamente a página correspondente.

Uma página cheia habilita **Próxima**. Se houver exatamente 50 documentos, a próxima consulta pode retornar vazia e confirmar o fim. Mostrar **Fim da coleção** e permitir voltar. Assim a consulta inicial não lê um 51º documento para descobrir se há outra página. Atualizar ou trocar de ramo reinicia os cursores. Com dados estáveis, a travessia não repete nem omite IDs. Alterações externas entre páginas podem mudar os resultados, pois as páginas não formam um único snapshot.

Listar IDs de coleções raiz e filhas em páginas de até 50, usando o token devolvido pelo SDK. Mostrar **Carregar mais** apenas quando houver outra página. Tratar resposta vazia como sucesso. Carregar cada ramo separadamente e evitar listagem recursiva.

### Sessão local para validar a interface

Manter o diagnóstico da etapa 1 e adicionar **Conectar ao emulador local** na mesma aba. Usar o fluxo de sessão da etapa 2 com projeto `demo-firego`, banco `(default)` e host exato `127.0.0.1:8080`. Exigir a variável `FIRESTORE_EMULATOR_HOST` já validada pelo conector local. Fixar a sessão como somente leitura e identificar **Emulador local** na interface. A sessão é temporária e tem ID e contador próprios. O modo de conta de serviço continua separado.

## 4. Fluxo de dados e contratos

| Operação | Entrada | Resultado |
|---|---|---|
| `ListCollections` | ID da sessão, caminho opcional do pai e cursor opcional | IDs e caminhos das coleções, cursor da próxima página e estimativa atual |
| `ListDocuments` | ID da sessão, caminho da coleção e cursor opcional | IDs e caminhos dos documentos, cursor da próxima página e estimativa atual |
| `GetDocument` | ID da sessão e caminho do documento | Caminho, texto Extended JSON, versão opaca derivada de `UpdateTime` e estimativa atual |
| `ConnectEmulator` | — | Sessão local validada ou erro seguro |

O Go valida caminhos relativos ao banco ativo. A raiz é válida apenas para a listagem de coleções. Caminhos de coleção têm número ímpar de segmentos e caminhos de documento têm número par. Rejeitar segmentos inválidos e nomes absolutos de recursos. Validar o cursor para a operação, a sessão e o caminho originais antes de consultar. O projeto e o banco vêm da sessão, independentemente dos dados recebidos da interface.

O `App` captura cliente e contexto pelo ID da sessão via `internal/connection`, aplica prazo e passa ambos para `internal/explorer`. Esse pacote chama o SDK e devolve dados ao App. No Vue, conferir o ID da sessão e a solicitação vigente antes de aplicar o resultado. Uma seleção ou atualização mais recente invalida o resultado anterior, inclusive dentro da mesma sessão.

Distinguir caminho inválido, falta de permissão, consulta indisponível ou com prazo excedido, sessão encerrada, documento ausente e falha na representação Extended JSON. Retornar código e mensagem segura sem logar campos ou reproduzir erros brutos do SDK. A falha de leitura de um documento não impede abrir seu ramo de subcoleções.

## 5. Extended JSON e Monaco

Implementar em `internal/codec` a serialização de todos os tipos aprovados no formato Extended JSON. Ler os valores tipados do SDK antes de converter. Preservar inteiros de 64 bits, doubles com parte fracionária explícita quando aplicável, zero negativo, valores especiais, bytes, GeoPoint, referências, instantes, arrays e mapas. Escapar chaves iniciadas por `$` conforme a especificação. Antes de abreviar uma referência, conferir o projeto e o banco na referência original. Se houver vetor, referência externa ou tipo sem representação aprovada, indicar o campo problemático e suspender a exibição do JSON daquele documento. Manter seu caminho disponível para navegar até subcoleções.

Transportar o documento pelo binding como texto. Em **Formatar JSON**, alterar apenas espaços e quebras de linha fora de strings. Usar uma rotina local que preserve os lexemas numéricos, sem converter o conteúdo para valores JavaScript. O texto com `9007199254740993`, `42.0` e `-0.0` deve manter essas grafias depois de formatado.

Fixar Monaco na versão aprovada em [WINDOWS.md](../WINDOWS.md), carregar o editor sob demanda e empacotar seus recursos e workers no build Vite. Confirmar no WebView2 que a visualização funciona com os recursos locais do aplicativo. [Integração ESM do Monaco com Vite](https://github.com/microsoft/monaco-editor/blob/main/docs/integrate-esm.md)

## 6. Estimativa de leitura

| Ação | Incremento estimado |
|---|---:|
| Abrir uma página de IDs de coleções, na raiz ou sob um pai | 1 por página retornada, inclusive vazia |
| Buscar uma página de documentos, mesmo com projeção apenas de IDs | Quantidade retornada, com mínimo de 1 |
| Abrir ou atualizar um documento pelo SDK | 1 por busca concluída, inclusive se o documento estiver ausente |
| Exibir, copiar, formatar ou voltar a uma aba com dados já carregados | 0 |

Contar no Go o resultado da operação, antes da formatação ou da serialização. Uma leitura autorizada cujo documento contém um tipo não suportado ainda entra na estimativa. Se o Go já recebeu documentos antes de uma falha do iterador, considerar as leituras observadas e descartar a página incompleta para exibição. A ausência de confirmação pode deixar a estimativa incompleta.

Atualizar apenas o contador da sessão que originou a operação. Se uma resposta antiga da mesma sessão for descartada pela tela, a leitura efetuada ainda entra no total. Aplicar apenas totais atuais ou crescentes para aquela sessão, sem reaproveitar o valor da conexão anterior. Na sessão local, a estimativa conta operações do emulador, sem faturamento do Firestore. [Guia de custos](../COSTS.md) · [Cobrança por consultas](https://firebase.google.com/docs/firestore/pricing)

## 7. Estrutura

- `internal/explorer/` contém listagens, paginação e leitura por caminho. `internal/codec/` converte campos tipados para texto.
- `internal/connection/` mantém a identidade da sessão e o contador. O App expõe os bindings e trata erros.
- `frontend/src/explorer/` contém a árvore, a trilha de navegação, a listagem e o editor. O estado da sessão é compartilhado com a tela de conexões.

## 8. Critérios de conclusão

- [x] **Hierarquia.** Percorrer coleções raiz e filhas sob demanda. Abrir um descendente de um pai inexistente com **Abrir subcoleções por ID**. Confirmar caminho completo e que o pai continua inexistente.
- [x] **Paginação.** Com 51 documentos, obter 50 IDs e depois um, em ordem e sem repetição. Cobrir também coleção vazia, total de exatamente 50, volta de página e cursor de outra sessão ou coleção rejeitado antes da consulta.
- [x] **Atualização.** Alterar externamente um documento no emulador e verificar a releitura manual. Excluir o documento selecionado e confirmar que o editor limpa o resultado anterior.
- [x] **Isolamento.** Trocar de sessão, de documento e de página durante respostas atrasadas. Confirmar que apenas a seleção e a resposta vigentes repovoam a tela e que o total da sessão antiga não aparece na nova.
- [x] **Editor.** Abrir o exemplo completo do Extended JSON no Windows. Conferir destaque, modo somente leitura, recursos locais do Monaco e preservação de `9007199254740993`, `42`, `42.0` e `-0.0` após formatar. Verificar mensagens para tipos não representáveis.
- [x] **Estimativa.** Conferir os incrementos para listagem de coleções, páginas com 50, um ou zero documentos, releitura e tentativa de abrir documento ausente. Formatar e copiar não incrementam os totais.
- [x] **Regressão.** Executar `wails build`, `go test ./...` e a suíte de integração no emulador, usando dados fictícios. Verificar que a aba de diagnóstico e o fluxo de perfis continuam disponíveis.

## 9. Validação em 26/12/2026

- No Windows 10 com WebView2, a janela conectou ao emulador, abriu o documento com destaque no Monaco e manteve o contador após formatar. A árvore exibiu o caminho completo do filho sob o pai ausente. O executável inclui os workers do Monaco.
- Os testes Go no emulador confirmaram as páginas de 50 e de um documento, o fim da coleção com total de exatamente 50, a releitura após atualização externa, a navegação sob pai inexistente, o isolamento de cursores e a estimativa. Os testes unitários conferiram os tipos Extended JSON, inclusive números e referências.
- Uma verificação do estado Vue simulou respostas atrasadas para páginas, documentos e sessões. Também foi verificado que a formatação preserva a grafia dos números e o conteúdo das strings.
- Os testes usaram dados fictícios no Firestore Emulator. O [README](../../README.md#testar-o-explorador-no-emulador) descreve como repetir a demonstração.
