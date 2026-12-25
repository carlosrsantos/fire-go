# FireGo Extended JSON

**Versão 0.1 · Aprovada em 25/12/2026**

O FireGo aceita JSON convencional e usa marcadores para valores que precisam de um tipo explícito. A regra central é que abrir, formatar e salvar um documento sem alterar seus campos deve preservar o tipo e o valor de cada campo suportado.

A [ADR-014](DECISIONS.md#adr-014--firego-extended-json) aprova o uso de Extended JSON. A sintaxe aprovada atende a [RF-10, RF-11 e RNF-06](REQUIREMENTS.md) nos [contratos entre Vue e Go](ARCHITECTURE.md#contratos-entre-vue-e-go).

## 1. Exemplo de edição

```json
{
  "nome": "Câmera 01",
  "ativa": true,
  "observacao": null,
  "etiquetas": ["entrada", "externa"],
  "instalacao": {
    "dataInformada": "2026-12-25",
    "instante": {"$timestamp": "2026-12-25T13:30:00.123456Z"},
    "local": {"$geoPoint": {"latitude": -23.55, "longitude": -46.63}}
  },
  "loja": {"$reference": "lojas/sp"},
  "assinatura": {"$bytes": "AQID"},
  "serie": 9007199254740993,
  "leituras": 42,
  "ganho": 42.0,
  "ultimaMedicao": {"$double": "NaN"}
}
```

Aqui, `dataInformada` continua sendo texto e `instante` representa um instante no tempo. O campo `leituras` é inteiro e `ganho` é double. Remover o `.0` de `ganho` durante a edição muda o tipo. O formatador deve manter essa distinção.

## 2. Como interpretar o JSON

O documento é um objeto de campos. Cada valor pode ser um escalar JSON, um array, um mapa ou um marcador. As regras se repetem em mapas e itens de arrays.

| Entrada no editor | Tipo no Firestore | Regra |
|---|---|---|
| `null` | Null | Grava um valor nulo. Não exclui o campo. |
| `true`, `false` | Boolean | Preserva o valor lógico. |
| `"42"`, `"2026-12-25"` | String | Nunca infere número, data, referência ou bytes a partir do conteúdo. |
| `42`, `-7` | Integer | Número sem parte fracionária nem expoente, limitado a int64. |
| `42.0`, `1e3` | Double | Número com ponto decimal ou expoente, convertido para float64. |
| `{"nome":"Ana"}` | Map | Preserva nomes e valores, inclusive mapas vazios. |
| `[1,"a",null]` | Array | Preserva ordem e tipos. Um array não pode conter outro array diretamente. |

Usar JSON válido em UTF-8, sem comentários, vírgulas finais ou valores extras após a raiz. Rejeitar chaves duplicadas após interpretar escapes JSON, inclusive `"a"` e `"\u0061"` no mesmo objeto. Rejeitar sequências Unicode inválidas em vez de substituir caracteres.

### Marcadores

Um marcador ocupa o valor inteiro e contém exatamente uma chave reservada. Os nomes diferenciam maiúsculas de minúsculas. O marcador é consumido pelo codec e não vira um mapa no banco.

| Marcador | Exemplo de entrada | Valor no SDK Go |
|---|---|---|
| `$timestamp` | `{"$timestamp":"2026-12-25T10:30:00-03:00"}` | `time.Time` |
| `$geoPoint` | `{"$geoPoint":{"latitude":0,"longitude":0}}` | `*latlng.LatLng` |
| `$reference` | `{"$reference":"lojas/sp/produtos/p1"}` | `*firestore.DocumentRef` |
| `$bytes` | `{"$bytes":"AAEC/w=="}` | `[]byte` |
| `$integer` | `{"$integer":"9223372036854775807"}` | `int64` |
| `$double` | `{"$double":"42"}` | `float64` |

### Campos literais iniciados por dólar

Para gravar uma chave que começa com `$`, acrescente um `$` no início. Na leitura, o FireGo acrescenta esse caractere a toda chave de dados iniciada por `$`. Na gravação, remove exatamente um dos dois primeiros dólares, sem reinterpretar a chave resultante como marcador.

```json
{
  "$$origem": "importado",
  "metadados": {"$$timestamp": "texto literal"},
  "outro": {"$$$bytes": 3},
  "instante": {"$timestamp": "2026-12-25T00:00:00Z"}
}
```

No banco, os nomes literais são `$origem`, `$timestamp` e `$$bytes`. Apenas `instante` vira um timestamp. O escape vale também na raiz do documento. Strings como `"$bytes"` dispensam escape.

Uma chave com um único dólar inicial exige um marcador conhecido em posição de valor. Rejeitar marcadores desconhecidos, marcadores na raiz de um documento e objetos que misturem marcador e campos adicionais. Isso evita salvar um erro de digitação como mapa. Ao colar JSON externo com chaves iniciadas por dólar, o usuário precisa escapá-las.

## 3. Precisão e normalização

### Números

- **Inteiros** vão de `-9223372036854775808` a `9223372036854775807`. Aceitar o literal JSON inteiro ou `$integer` com string decimal na mesma sintaxe, sem sinal positivo, zeros iniciais redundantes, ponto ou expoente. Rejeitar estouro sem converter para double. Na leitura, emitir o inteiro em decimal, sem aspas.
- **Doubles finitos** seguem IEEE 754 de 64 bits. O conteúdo de `$double` é uma string com a sintaxe de um número JSON, inclusive inteiro. A conversão decimal usa o arredondamento de float64. Rejeitar estouro para infinito e valores não nulos que se tornariam zero. Para inteiros exatos grandes, usar a forma inteira.
- **Na leitura**, emitir a menor representação decimal que recupere o mesmo float64. Acrescentar `.0` quando não houver ponto nem expoente. Emitir zero negativo de double como `-0.0`. O literal `-0` representa o inteiro zero.
- **Valores especiais** aceitam somente `{"$double":"NaN"}`, `{"$double":"Infinity"}` e `{"$double":"-Infinity"}`. Emitir essas mesmas formas. Para NaN, preservar a categoria, pois o Firestore normaliza o valor.

Assim, `{"$integer":"42"}` volta como `42` e `{"$double":"42"}` volta como `42.0`. A grafia pode mudar ao reler do banco. O comando de formatação altera apenas espaços e quebras de linha fora das strings.

### Instantes

Usar RFC 3339 com data, hora, segundos e fuso obrigatório, em `Z` ou deslocamento explícito. Aceitar de zero a nove casas fracionárias. Rejeitar dígitos não nulos após a sexta casa para evitar truncamento. Validar o instante em UTC entre os anos 0001 e 9999. Emitir UTC com `Z` e remover zeros finais da fração.

Por exemplo, `2026-12-25T10:30:00.120000-03:00` volta como `2026-12-25T13:30:00.12Z`. O instante é o mesmo. O deslocamento original não é armazenado.

### Pontos geográficos, referências e bytes

- **Ponto geográfico** exige exatamente `latitude` e `longitude` como números JSON finitos. Os intervalos inclusivos são de −90 a 90 e de −180 a 180, respectivamente. Validar sem arredondar coordenadas para os limites.
- **Referência** exige caminho relativo a um documento do banco ativo, com pares de segmentos coleção/documento. Rejeitar segmentos vazios, barras nas extremidades e caminhos absolutos de recursos. Validar os IDs sem exigir que o documento exista. Ao ler, verificar projeto e banco antes de abreviar o caminho. Se a origem for externa ou não puder ser confirmada, bloquear a gravação para evitar redirecionamento.
- **Bytes** usam Base64 padrão canônico, com preenchimento `=` quando necessário, sem espaços ou quebras de linha. A string vazia representa zero bytes. Rejeitar dados inválidos e a variante URL-safe quando usar caracteres exclusivos dessa variante.

## 4. Aplicação no FireGo

| Operação | O que passa pelo codec |
|---|---|
| Criação, edição parcial e substituição | O objeto de campos do documento. O caminho, a versão e o modo de edição ficam fora dele. |
| Lote automático | Cada objeto do array é um documento completo, inclusive campos chamados `id` e `data`. |
| Lote personalizado | Apenas `data` de cada envelope `{id, data}` é um documento. O ID é metadado textual. |
| Filtro por valor | Um único valor tipado, que pode ser escalar ou marcador, sujeito às restrições da consulta. |

O modo de lote é escolhido explicitamente. O array externo e os envelopes não fazem parte dos documentos armazenados. Validar todos os itens antes do único commit, respeitando o limite de 100 documentos e os limites do banco.

O editor e os bindings transportam texto. No Go, usar `json.Decoder.UseNumber` e verificar duplicidades antes de montar mapas. Não passar o documento por `JSON.parse` seguido de `JSON.stringify` para formatar ou gravar. Ao ler do SDK, distinguir os tipos concretos antes de serializar, especialmente bytes, referências e números.

Aplicar os limites do Firestore aos dados convertidos, incluindo nomes de campos, profundidade e tamanho. Na edição Standard, o documento tem limite de 1 MiB e a profundidade máxima de campos é 20. O tamanho do texto no editor inclui espaços, marcadores e Base64 e não mede o documento armazenado.

Vetores e outros tipos sem representação definida ficam fora desta versão. Se a leitura encontrar um deles, identificar o campo e bloquear a gravação pelo editor. Nunca omitir o campo, convertê-lo em string ou substituí-lo por nulo.

## 5. Erros e critérios de aceite

Indicar o caminho do erro, o motivo e, quando possível, a correção. Usar índices de array a partir de zero e mostrar o número do item do lote a partir de um. Exemplo de mensagem para o segundo item de um lote personalizado:

> Item 2 — [1].data.local.$geoPoint.latitude deve estar entre −90 e 90.

Qualquer erro de validação impede o envio da operação inteira. As mensagens e os logs não devem reproduzir o conteúdo do documento.

| Caso | Resultado esperado |
|---|---|
| Formatar o exemplo da seção 1 e reler após gravar | `serie` mantém todos os dígitos, `leituras` continua inteiro e `ganho` continua double. |
| Ler e gravar um mapa com chave literal `$timestamp` | O editor exibe `$$timestamp` e o banco recebe a chave original. |
| Informar `9223372036854775808`, `1e309` ou `1e-4000` | Rejeitar por perda de intervalo numérico. |
| Informar um timestamp com fração `.1234567Z` | Rejeitar por perda de precisão. A fração `.1234560Z` é válida. |
| Informar `{"$bytes":"!"}`, `{"$date":"hoje"}` ou `{"$integer":"1","x":2}` | Rejeitar o marcador e identificar o campo. |
| Informar `[[1]]` ou `[{"valores":[1]}]` como valor de campo | Rejeitar o primeiro e aceitar o segundo. |
| Informar `{"$reference":"lojas"}` | Rejeitar caminho de coleção. |
| Encontrar um marcador inválido no último item do lote | Identificar o item e impedir a escrita de todo o lote. |

Nos testes unitários do codec, comparar tipo e valor após conversão nos dois sentidos. No Firestore Emulator, gravar e reler o exemplo completo, campos escapados, valores especiais e limites numéricos. No Windows, repetir o teste de formatação pelo Monaco e pelos bindings.

## Referências técnicas

- [Tipos de dados do Firestore](https://firebase.google.com/docs/firestore/manage-data/data-types) e [limites do serviço](https://firebase.google.com/docs/firestore/quotas).
- [Representação de valores no Firestore](https://docs.cloud.google.com/firestore/docs/reference/rest/v1/Value) e [SDK oficial para Go](https://pkg.go.dev/cloud.google.com/go/firestore).
