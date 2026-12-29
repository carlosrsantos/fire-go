# Etapa 6 — Busca, filtro e ordenação

A busca por ID exato lê diretamente um documento da coleção selecionada, inclusive fora da página atual e em subcoleções. O FireGo exibe mensagens distintas para documento ausente e acesso negado.

## Consultar a coleção

- Use um filtro por campo com `==`, `!=`, `>`, `>=`, `<` ou `<=`. O valor segue o [FireGo Extended JSON](../EXTENDED_JSON.md). Digite `"ativo"` para texto, `42` para inteiro e `42.0` para double. A comparação segue a semântica do Firestore.
- Informe campos aninhados com pontos, como `endereco.cidade`. A interface usa o ponto como separador de segmentos.
- Escolha uma direção e, opcionalmente, um campo para ordenar. Com filtro de desigualdade, a ordenação usa o campo do filtro. Quando a consulta ordena por campo, o Firestore inclui apenas documentos que contêm esse campo. O ID desempata valores iguais.
- Se a combinação exigir um índice, consulte os índices no console do Firestore. A criação do índice é uma ação administrativa no console.

## Paginação e custos

Cada consulta busca até 50 documentos. O cursor é vinculado à sessão, ao caminho e aos critérios aplicados. Aplicar ou limpar critérios reinicia a paginação. Uma página cheia habilita a navegação para a próxima, que pode vir vazia. A paginação acompanha o estado consultado a cada requisição.

O contador estima uma leitura por documento retornado, com mínimo de uma por consulta vazia. Consulte os detalhes de cobrança e o roteiro de teste. [Custos](../COSTS.md) · [README](../../README.md#testar-busca-filtro-e-ordenação)
