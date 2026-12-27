# FireGo — Etapa 4 · Primeira escrita pelo editor

**Versão 0.1 · Aprovada em 27/12/2026**

## 1. Entrega e escopo

Criar um documento a partir de JSON ou FireGo Extended JSON, com ID automático ou informado. O usuário pode escolher uma coleção existente, informar o caminho de uma coleção nova e abrir o documento após a confirmação.

A etapa cobre RF-05, RF-06, RF-10 a RF-12, RF-18 a RF-20 e RNF-03 a RNF-06 no fluxo de criação individual. O editor de documentos existentes continua em modo de leitura. Lotes, alteração e exclusão entram nas etapas correspondentes.

[Roteiro](../ROADMAP.md#4-primeira-escrita-pelo-editor) · [Requisitos](../REQUIREMENTS.md) · [Decisões](../DECISIONS.md) · [Extended JSON](../EXTENDED_JSON.md)

## 2. Fluxo na interface

1. Em **Explorador → Novo documento**, abrir um rascunho com `{}` no Monaco. Sugerir a coleção atual e aceitar outro caminho relativo de coleção, inclusive `lojas/sp/produtos`. A criação do primeiro documento torna a coleção acessível.
2. Mostrar projeto, banco, ambiente e caminho de destino perto do botão **Criar documento**. Oferecer os modos **ID automático** e **ID personalizado**. No segundo, exigir o ID em um campo separado do JSON.
3. Permitir **Formatar JSON** e **Validar**. A validação do Go informa o motivo e, quando disponível, o campo ou a posição do erro. Formatar e validar são operações locais.
4. Durante o envio, desabilitar novo envio pelo mesmo formulário. Em sucesso, exibir o caminho completo e a ação **Abrir documento criado**. A abertura é uma leitura separada. Se a releitura falhar, manter a confirmação da criação e mostrar o erro de leitura.
5. Em erro de validação, conflito ou negativa de IAM, preservar o rascunho enquanto a sessão estiver ativa. Na troca de sessão, limpar editor e coleção selecionada. Se uma escrita já enviada terminar depois da troca, exibir o resultado em um aviso com o destino original, sem abrir o documento na conexão nova.

## 3. Decisões aprovadas

| Tema | Decisão |
|---|---|
| Criação sem sobrescrita | Usar `DocumentRef.Create` no SDK Go nos dois modos. No modo automático, gerar um ID uma vez com `CollectionRef.NewDoc` antes do envio. No modo personalizado, usar o ID validado. A condição de inexistência no Firestore protege o documento sem uma leitura prévia. |
| Coleção nova | Receber somente o caminho relativo da coleção. Validar o caminho e criar o documento diretamente nele. Usar o mesmo fluxo para subcoleções, inclusive sob um pai ausente. |
| Escrita no emulador | A conexão padrão do emulador continua em somente leitura. Oferecer uma escolha explícita **Conectar ao emulador para testar escrita**. Fixar o destino em `demo-firego / (default)` no host `127.0.0.1:8080`. A escolha permite escrever apenas nessa sessão local e não cria perfil persistente. |
| Resultado sem confirmação | Preservar o destino e o ID da tentativa. Exibir **Resultado desconhecido** e orientar a conferência naquele caminho. A aplicação não reenvia a criação automaticamente nem gera outro ID para a mesma tentativa. |

As decisões complementam as ADRs 008, 010 e 011 para a criação individual. A edição de documentos existentes continua sujeita às decisões da ADR-016. [SDK Firestore para Go](https://pkg.go.dev/cloud.google.com/go/firestore#DocumentRef.Create)

## 4. Validação e contrato entre Vue e Go

| Operação | Entrada | Saída |
|---|---|---|
| `ValidateNewDocument` | ID da sessão, caminho da coleção, modo de ID, ID informado e texto JSON | Validação local com código, mensagem e posição ou campo quando disponível |
| `CreateDocument` | Os mesmos dados de validação | Código, mensagem, destino original, ID quando disponível e estimativa da sessão de origem quando ativa |

- Reutilizar as regras de caminhos do explorador. Para o ID personalizado, validar o identificador do Firestore, incluindo comprimento em bytes, segmentos reservados e ausência de barras. Tratar o caminho e o ID como texto literal.
- Transportar o JSON como texto até o Go. Implementar a decodificação em `internal/codec`, conforme a especificação aprovada. Exigir um objeto na raiz, rejeitar chaves duplicadas após interpretar escapes, validar Unicode e identificar marcadores e tipos inválidos antes do envio.
- Preservar as diferenças entre inteiros e doubles, incluindo inteiros de 64 bits, `42.0`, zero negativo e valores especiais. Converter timestamps, bytes, coordenadas e referências para os tipos do SDK. Resolver referências somente no projeto e no banco da sessão, sem buscas adicionais.
- Validar os limites de nomes, profundidade e tamanho em termos dos dados convertidos. O tamanho do texto no Monaco inclui espaços, marcadores e Base64. Tratar eventuais rejeições adicionais do serviço como erros de validação. [Limites do Firestore](https://firebase.google.com/docs/firestore/quotas)
- Repetir a validação no envio. Antes de chamar o SDK, usar a autorização de escrita do Go para capturar o cliente e o contexto associados ao ID da sessão. Uma sessão desconectada ou trocada e uma sessão somente leitura bloqueiam chamadas diretas ao binding.
- Reusar o Monaco e a apresentação do explorador. Manter a conversão no codec, a chamada de criação em `internal/explorer` e a coordenação e os resultados no App. O frontend recebe uma mensagem segura, sem conteúdo do documento nos logs.

## 5. Resultado, contagem e troca de sessão

| Resultado | Comportamento |
|---|---|
| **Criado** | Incrementar em uma escrita confirmada na sessão de origem, se ela ainda estiver ativa. Mostrar destino e ID e permitir abrir o documento quando conectado a esse destino. |
| **Validação, sessão inválida ou somente leitura** | Impedir o envio ao SDK e manter o contador. |
| **Permissão negada** | Identificar a negativa do Firestore. A autorização local não concede permissões do IAM. |
| **ID ocupado** | Exibir o conflito do ID e permitir conferir o documento. O SDK pode repetir chamadas internamente com o mesmo caminho. A presença do documento por si só não atribui sua criação à tentativa atual. |
| **Resultado desconhecido** | Se prazo, cancelamento ou falha de transporte impedir confirmação após iniciar a chamada de escrita, mostrar o destino e o ID disponível. Indicar que o total pode estar incompleto e manter a escrita fora das confirmadas. A conferência explícita pelo usuário conta como leitura separada. |

Cancelar o contexto ao trocar de sessão. Manter a tentativa vinculada ao cliente e ao caminho originais até receber o resultado. O aviso de escrita tardia pode aparecer na nova sessão com o destino original claramente identificado. Páginas, editor e contadores da nova sessão permanecem vinculados somente a ela. [Guia de custos](../COSTS.md)

## 6. Critérios de conclusão

- [x] **Criação.** No emulador, criar com ID automático e personalizado. Cobrir coleção raiz nova e subcoleção. Abrir o documento criado. Repetir o ID personalizado com dados diferentes e conferir que o conteúdo anterior foi preservado.
- [x] **Fidelidade dos tipos.** Gravar e reler o exemplo completo do Extended JSON. Comparar tipos e valores para inteiros nos limites, `9007199254740993`, `42.0`, zero negativo, valores especiais, chaves escapadas e referências. Formatar e validar sem incrementar o contador.
- [x] **Validação.** Cobrir raiz inválida, duplicidade após escapes, Unicode inválido, overflow, marcadores inválidos, caminhos e IDs inválidos, profundidade e tamanho. Confirmar que nenhuma escrita é enviada nesses casos.
- [ ] **Política de escrita.** Chamar o binding diretamente com uma sessão somente leitura e conferir o bloqueio. Em projeto de desenvolvimento controlado, usar a conta Viewer da etapa 2 com escrita local habilitada. A leitura deve funcionar e a criação deve retornar permissão negada. Não é necessário promover a conta a um papel de escrita para comprovar a negativa. [Permissões do Firestore](https://docs.cloud.google.com/firestore/native/docs/security/iam)
- [x] **Resultado incerto.** Simular perda de confirmação após envio e troca de sessão. Conferir destino e ID originais, ausência de reenvio automático e contadores independentes. Testar também criação confirmada seguida de falha ao reler.
- [x] **Regressão.** Executar `wails build`, `go test ./...`, a suíte de integração no emulador e o fluxo manual no Windows. Atualizar o README com os comandos de execução e um exemplo de criação.

## 7. Validação em 27/12/2026

- No FireGo para Windows, a sessão local de escrita abriu o Monaco editável. A formatação preservou o inteiro e o double. Criar com ID automático acrescentou uma escrita e a leitura posterior exibiu o conteúdo gravado.
- Os testes no emulador passaram para ID automático e personalizado, conflito sem sobrescrita, coleção nova, subcoleção sob pai ausente, fidelidade dos tipos e bloqueio do binding em somente leitura. Os testes também simularam permissão negada e perda de confirmação após envio com troca de sessão.
- Uma verificação do estado Vue confirmou que um erro na releitura preserva a confirmação original e que uma resposta tardia não repõe o rascunho em outra sessão.
- A validação de uma negativa real do IAM com a conta Viewer permanece pendente. O [README](../../README.md#testar-a-criação-individual) descreve o teste em projeto de desenvolvimento autorizado.
