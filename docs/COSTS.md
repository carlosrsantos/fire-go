# Quanto custa usar o FireGo?

**Guia aprovado · 25/12/2026 · Firestore Standard**

O FireGo é gratuito. Quando ele consulta ou altera um banco real, as operações entram no consumo do projeto Google Cloud desse banco. **Somente leitura protege os dados, mas ainda pode gerar cobrança.** O protótipo local e o Firestore Emulator não fazem operações faturáveis no banco real quando usados isoladamente.

## Contador da sessão

O FireGo estima as leituras, escritas e exclusões da conexão atual (RF-20). Ao trocar de perfil ou reconectar, começa uma nova contagem. As leituras iniciais já podem aparecer ao conectar. Os totais não incluem outros clientes, entradas de índice ou tentativas internas que o aplicativo não observa. Consulte a fatura para conferir o consumo real.

## Quanto custa uma sessão?

Suponha que o teste de conexão consulte um documento, a lista de coleções caiba em uma requisição e as páginas tragam exatamente 50 documentos. Sem leituras adicionais de índices, tentativas extras ou atualização automática:

| Ação | Leituras | Escritas | Exclusões |
|---|---:|---:|---:|
| Testar a conexão e listar as coleções | 2 | 0 | 0 |
| Abrir uma coleção e avançar uma página | 100 | 0 | 0 |
| Abrir três documentos com novas buscas individuais | 3 | 0 | 0 |
| Atualizar manualmente a página atual | 50 | 0 | 0 |
| Inserir um lote de 100 documentos | 0 | 100 | 0 |
| Atualizar dois documentos sem releitura e excluir um | 0 | 2 | 1 |
| **Total** | **155** | **102** | **1** |

Com as tarifas de exemplo abaixo e a franquia já consumida, a sessão custa cerca de **US$ 0,0001384** em operações. Mil sessões iguais custam **US$ 0,1384**. Se toda a sessão couber na franquia disponível, o custo incremental dessas operações é zero.

## O que entra na conta

| Ação do usuário | Como estimar |
|---|---|
| Abrir o programa, editar perfil local, digitar, formatar ou validar JSON localmente | Zero operações enquanto não houver chamada ao banco. |
| Testar conexão ou trocar de perfil | Contar a leitura de teste e cada consulta disparada ao abrir o novo perfil. Criar o cliente localmente não é uma consulta. |
| Listar IDs de coleções ou subcoleções | Uma leitura por requisição, inclusive páginas adicionais da listagem. |
| Buscar por ID, abrir documento ou reler após salvar | Uma leitura por busca individual no servidor. Reutilizar dados já carregados localmente evita outra busca. |
| Listar, filtrar, ordenar, paginar ou atualizar | Contar documentos retornados pelo servidor, com mínimo de uma leitura por consulta, mesmo vazia. Somar índices cobrados. Buscar 51 para exibir 50 consome 51 leituras de documentos. |
| Inserir, alterar um campo ou substituir o documento inteiro | Uma escrita por documento gravado. Uma atualização parcial e uma substituição simples têm o mesmo preço por escrita. |
| Inserir em lote | Um commit de 100 criações bem-sucedidas custa 100 escritas. A atomicidade não oferece desconto. |
| Excluir um documento | Uma exclusão. Os descendentes permanecem armazenados e podem continuar gerando custo de armazenamento. |
| Verificar versão | A substituição completa usa uma transação e acrescenta uma leitura de versão quando o servidor responde a essa leitura. A atualização parcial e a exclusão enviam a precondição junto à operação. |
| Perder a confirmação de uma escrita ou exclusão | O servidor pode ter concluído a operação. O contador sinaliza estimativa incompleta. Conferir o destino antes de repetir e contar as leituras de conferência. |

**Índices.** Em consultas comuns com até um campo de intervalo, não há cobrança por entradas de índice lidas. Nas demais, somar uma leitura por grupo de até 1.000 entradas examinadas por consulta. Por exemplo, 50 documentos e 2.300 entradas cobradas correspondem a 53 leituras. Um campo de ordenação pode contar como intervalo quando já existe outro. O campo `__name__` sempre conta como intervalo quando usado explicitamente. Verificar a consulta efetiva do SDK, especialmente ao desempatar a ordenação pelo caminho. A quantidade de resultados sozinha não revela as entradas examinadas.

**Paginação.** Usar cursor evita pagar pelos documentos pulados com offset. Uma consulta com offset 100 e 50 resultados pode consumir 150 leituras de documentos. O MVP prevê carregamento sob demanda e atualização manual, sem listeners em tempo real.

## Como estimar em dinheiro

Na [tabela oficial do Google Cloud](https://cloud.google.com/firestore/pricing), selecionar a edição, região e moeda do banco. Exemplo em dólares para **Iowa (us-central1), Standard, tarifa padrão**, sem descontos contratuais. Para São Paulo ou outra localização, substituir os três preços.

| Operação | Franquia diária elegível | US$ por 100.000 além da franquia |
|---|---:|---:|
| Leitura | 50.000 | 0,03 |
| Escrita | 20.000 | 0,09 |
| Exclusão | 20.000 | 0,01 |

A franquia vale para apenas um banco elegível por projeto e reinicia por volta da meia-noite do horário do Pacífico. O FireGo compartilha a franquia desse banco com os demais consumidores. Não descontar a franquia inteira de cada sessão nem multiplicá-la pelo número de usuários.

Para cada operação e dia, calcular:

```text
saldo = máximo(0, franquia aplicável − consumo dos demais clientes)
unidades adicionais pagas = máximo(0, uso pelo FireGo − saldo)
custo adicional = unidades adicionais pagas × tarifa por 100.000 / 100.000
```

Somar as três categorias e depois os dias. Em banco sem franquia, usar saldo zero. Se outros clientes consumiram 49.950 leituras, restam 50. Das 155 leituras do exemplo, 105 ficam acima da franquia. Sem faturamento habilitado, o serviço pode recusar operações ao atingir a cota.

## Como evitar surpresas

- Desenvolver e testar no emulador. Confirmar projeto, banco e ambiente antes de consultar dados reais.
- Buscar pelo ID quando conhecido. Evitar recarregar páginas sem necessidade. Uma página cheia recarregada 20 vezes gera mais 1.000 leituras de documentos.
- Conferir o uso do banco e comparar com o faturamento do projeto. Os totais do projeto incluem outros clientes. Uma estimativa local não substitui a fatura.
- Considerar também armazenamento dos documentos e índices, transferência de dados, backups, recuperação pontual e outros recursos habilitados. Os exemplos cobrem apenas operações.

Fontes oficiais consultadas para este guia — [regras de cobrança e franquia](https://firebase.google.com/docs/firestore/pricing), [preços regionais](https://cloud.google.com/firestore/pricing) e [monitoramento de uso](https://firebase.google.com/docs/firestore/monitor-usage). Os preços podem mudar.
