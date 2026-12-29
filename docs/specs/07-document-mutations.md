# Etapa 7 — Atualização e exclusão individuais

As operações usam a sessão ativa e o caminho completo do documento em uma coleção ou subcoleção. Ler o documento fornece a versão exigida pela edição e pela exclusão. O Go valida a sessão, a política de escrita, o caminho e a versão em cada operação. O IAM da conta de serviço continua valendo.

## Editar um documento

Escolha o modo no editor de [FireGo Extended JSON](../EXTENDED_JSON.md).

- **Atualização parcial.** Cada campo informado é atualizado. Mapas são mesclados recursivamente. Um mapa vazio, um array ou `null` substitui o valor do campo. Pontos em chaves JSON são literais. O mapa na raiz precisa conter ao menos um campo.
- **Substituição completa.** O documento fica com os campos enviados. Um objeto vazio remove todos os campos. O ID permanece nas duas modalidades.

A atualização parcial usa `LastUpdateTime`. A substituição confere `UpdateTime` e grava dentro da mesma transação, com uma tentativa. Uma versão diferente exige releitura. Ambos os modos exigem que o documento exista.

## Excluir um documento

O FireGo exibe projeto, banco e caminho antes da confirmação. A exclusão usa `LastUpdateTime` e afeta apenas o documento selecionado. As subcoleções permanecem acessíveis pelo caminho do pai.

## Confirmar o resultado

O aplicativo incrementa o contador de escritas ou exclusões após confirmação. A estimativa soma a leitura da transação de substituição e as releituras solicitadas. Se a confirmação se perder, o destino fica visível para conferência e a interface sinaliza a estimativa incompleta. Em caso de conflito ou resultado incerto, releia o documento para prosseguir. [Custos](../COSTS.md) · [README](../../README.md#testar-atualização-e-exclusão)
