# FireGo — Etapa 5 · Inserção atômica em lote

**Versão 0.1 · Aprovada em 27/12/2026**

## 1. Entrega e escopo

Colar um array JSON no Monaco, selecionar o modo de IDs e criar de 1 a 100 documentos em uma única coleção da sessão ativa. O FireGo valida o lote inteiro antes do envio, mostra os IDs na ordem dos itens e protege documentos existentes contra sobrescrita.

A etapa cobre RF-11, RF-15 a RF-20 e RNF-03 a RNF-06 no fluxo de inserção em lote. As ADRs 011 a 014 estabelecem o formato, a atomicidade e o Extended JSON. Importação por arquivo, lotes parciais, atualização e exclusão em lote ficam fora desta entrega.

[Roteiro](../ROADMAP.md#5-inserção-atômica-em-lote) · [Requisitos](../REQUIREMENTS.md) · [Decisões](../DECISIONS.md) · [Extended JSON](../EXTENDED_JSON.md)

## 2. Fluxo na interface

1. Em **Explorador → Novo lote**, abrir um rascunho no Monaco com `[]`. Sugerir a coleção atual e permitir informar outra coleção relativa ao banco ativo, inclusive uma coleção nova ou subcoleção.
2. Mostrar projeto, banco, ambiente e coleção de destino. Exigir que o usuário selecione **IDs automáticos** ou **IDs personalizados**. Mostrar um exemplo do modo escolhido e manter o texto ao alternar.
3. Oferecer **Formatar JSON** e **Validar lote**. Após a validação, exibir quantos documentos serão criados ou indicar o item inválido. As duas ações são locais e não alteram os contadores.
4. Em **Criar lote**, repetir a validação no Go e bloquear novo envio pelo mesmo formulário enquanto a operação estiver em andamento.
5. Exibir o resultado, o destino e os IDs disponíveis. Em erro de validação ou conflito, manter o rascunho na sessão ativa. Uma resposta após troca de sessão aparece em um aviso identificado pelo destino original.

O botão **Novo lote** acompanha a autorização de escrita da sessão. A verificação no Go continua obrigatória para chamadas diretas ao binding.

## 3. Formatos de entrada

### IDs automáticos

```json
[
  {"id":"codigo-interno","data":{"origem":"importação"},"nome":"Câmera"},
  {"nome":"Sensor","serie":9007199254740993}
]
```

Cada objeto vira o conteúdo integral de um documento. O Go gera um ID de documento para cada item antes do commit. Campos chamados `id` e `data` permanecem no documento.

### IDs personalizados

```json
[
  {"id":"camera-01","data":{"nome":"Câmera","calibracao":42.0}},
  {"id":"sensor-01","data":{"nome":"Sensor","ativo":true}}
]
```

Cada item exige exatamente as chaves `id` e `data`. O ID é uma string válida do Firestore. `data` é um objeto e somente seu conteúdo é armazenado. Preservar a grafia do ID. Detectar IDs repetidos após interpretar escapes JSON e apontar a segunda ocorrência e a posição da primeira.

## 4. Validação e contratos

| Operação | Entrada | Saída |
|---|---|---|
| `ValidateBatch` | ID da sessão, coleção relativa, modo de IDs e array JSON como texto | Código, mensagem, quantidade, IDs personalizados validados e caminho do erro quando disponível |
| `CreateBatch` | A mesma entrada | Código, mensagem, destino original, IDs na ordem dos itens quando disponíveis e estimativa da sessão de origem quando ativa |

- Reusar o Monaco e os controles de criação individual. O Vue transporta texto para preservar os números. O codec Go interpreta o array, detecta duplicidades de chaves e Unicode inválido e reaproveita as regras de profundidade, marcadores e conversão por documento.
- Exigir de 1 a 100 itens e um destino válido. Em modo personalizado, validar todos os envelopes e IDs. Indicar o item a partir de 1 para o usuário e usar índices a partir de zero no caminho, como **Item 2 — `[1]/data/local`**.
- Aplicar os limites por documento da etapa 4. Verificar também o tamanho agregado da requisição de commit com os valores convertidos, caminhos completos e metadados do lote. Usar o limite publicado da API para Firestore Standard, de 18 MiB na consulta desta especificação, e conferir os limites do emulador e do serviço na implementação. O tamanho do texto no editor inclui espaços e marcadores e não serve como medida da requisição. [Limites do Firestore](https://firebase.google.com/docs/firestore/quotas)
- Rejeitar o lote inteiro antes de chamar o Firestore se qualquer item ou limite for inválido. A mensagem apresenta posição e motivo quando disponíveis, sem reproduzir os dados do documento.

## 5. Commit, sessão e contadores

1. Revalidar a sessão e a escrita no Go antes do envio. Manter a operação associada ao mesmo cliente, projeto e banco durante sua execução. Aplicar prazo e cancelamento da sessão.
2. Alocar os IDs automáticos uma vez, guardar a relação entre itens e caminhos e incluir cada criação no mesmo `WriteBatch` com `Create`. Enviar um único `Commit`. O Firestore verifica conflitos sem consulta prévia. [Gravações em lote](https://firebase.google.com/docs/firestore/manage-data/transactions#batched-writes) · [SDK Go](https://pkg.go.dev/cloud.google.com/go/firestore#WriteBatch.Create)
3. Ao confirmar sucesso, somar **uma escrita por documento** na sessão de origem, se ainda ativa. O resultado apresenta os IDs sem releitura automática. Consultas explícitas de conferência são contabilizadas separadamente. [Guia de custos](../COSTS.md)

| Resultado | Comportamento |
|---|---|
| **Lote criado** | Mostrar a quantidade e todos os IDs na ordem da entrada. |
| **Validação ou sessão somente leitura** | Bloquear o envio e manter a estimativa. |
| **Conflito de ID** | Informar a rejeição atômica pelo Firestore. Nenhum documento existente é sobrescrito. Indicar o ID em conflito quando o serviço o identificar. |
| **Permissão negada** | Identificar a negativa do IAM sem confirmar escritas. |
| **Resultado desconhecido** | Mostrar o destino original e os IDs planejados disponíveis. A estimativa pode estar incompleta. Orientar a conferência antes de uma nova tentativa. |

O aplicativo mantém os mesmos IDs durante a tentativa e não divide nem reenvia o lote automaticamente. Se a comunicação com o próprio binding falhar, mostrar os IDs que a interface conhece e informar quando os automáticos estiverem indisponíveis. A troca de sessão cancela a chamada anterior, mas um commit já enviado ainda pode ser concluído. O resultado tardio conserva o destino original e não altera o contador nem repõe o rascunho da nova sessão.

## 6. Organização e critérios de conclusão

O codec valida e converte os itens. O explorador prepara o lote atômico. O App aplica a política da sessão, faz o commit pelo explorador e traduz o resultado. O contador da sessão aceita a quantidade de escritas confirmadas e mantém o indicador de resultado incerto da etapa 4.

- [x] **Formatos.** Gravar pelos dois modos e conferir os IDs na ordem da entrada. Verificar que `id` e `data` permanecem como campos no automático e que somente `data` é armazenado no personalizado. Reler valores Extended JSON e comparar tipos e precisão.
- [x] **Limites.** Aceitar 100 itens válidos dentro dos limites. Rejeitar array vazio, 101 itens, requisição acima do limite, ID repetido, último item inválido e envelope com chaves extras. Capturar que nenhum commit foi chamado nos casos inválidos.
- [x] **Atomicidade e autorização.** Incluir um ID já existente ao lado de IDs novos no emulador. Conferir que o original ficou intacto e nenhum ID novo foi criado. Invocar o binding em somente leitura e verificar o bloqueio integral.
- [x] **Resultado incerto.** Simular perda da resposta após o envio e troca de sessão. Conferir que o aviso mantém destino e IDs originais e que o aplicativo não repete nem divide a operação.
- [x] **Estimativa.** Cem documentos confirmados somam 100 escritas. Validação, conflito e IAM negado não somam escritas confirmadas. Verificar isolamento entre sessões.
- [x] **Regressão.** Executar `wails build`, `go test ./...` e os testes de integração no emulador. Demonstrar o fluxo no Windows e atualizar o README com um exemplo de cada formato.

## 7. Validação em 27/12/2026

- Os testes Go, o `go vet` e o build Wails passaram. O teste de tamanho comparou a estimativa com a requisição serializada que o SDK enviou a um servidor de teste.
- A suíte de integração passou em uma instância isolada do emulador na porta 8185, com os mesmos caminhos de código e preservando a instância já aberta na porta 8080. Validou 100 criações, conflitos atômicos, formatos, contadores, sessão somente leitura e perda simulada de confirmação após a escrita. Um lote acima de 18 MiB foi rejeitado antes do commit. A sondagem local confirmou commits com 11.401.786 e 18.052.794 bytes.
- No Windows, a validação de um lote personalizado com dois documentos manteve zero escritas. A criação exibiu os dois IDs na ordem da entrada e incrementou o contador em duas escritas. O [README](../../README.md#testar-a-inserção-em-lote) ensina a repetir o fluxo nos dois modos.
