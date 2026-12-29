# FireGo — Roteiro de implementação do MVP

**Versão 0.2 · Aprovada em 25/12/2026**

O primeiro marco de uso é inserir um documento pelo editor e relê-lo com os tipos preservados (etapa 4). Em seguida, a inserção em lote resolve o principal caso de uso do FireGo. Consultas, edição e exclusão completam o fluxo antes da validação no Windows.

Este roteiro organiza os [28 requisitos do MVP](REQUIREMENTS.md) conforme a [arquitetura aprovada](ARCHITECTURE.md) e a [especificação do Extended JSON](EXTENDED_JSON.md). A ordem é sugerida. As dependências indicam quais entregas precisam estar disponíveis para demonstrar cada etapa.

| Etapa | Entrega demonstrável | Depende de |
|---|---|---|
| 1 | Aplicação desktop conectada ao emulador | — |
| 2 | Perfis e sessão protegida por ambiente | 1 |
| 3 | Navegação e leitura de documentos no editor | 2 |
| 4 | Criação individual e releitura sem perda de tipos | 3 |
| 5 | Inserção atômica em lote | 4 |
| 6 | Busca, filtro e ordenação no banco | 3 |
| 7 | Atualização e exclusão individuais | 4 |
| 8 | Versão candidata do MVP para Windows | 5, 6 e 7 |

## Como concluir uma etapa

Marcar os critérios após demonstrar a entrega e executar os testes correspondentes. Registrar o resultado e eventuais limitações junto à alteração. Os requisitos citados em cada etapa orientam a verificação e podem reaparecer quando outro fluxo usar a mesma proteção.

Resolver as decisões indicadas antes de implementar o comportamento afetado e registrá-las em [DECISIONS.md](DECISIONS.md). Usar o Firestore Emulator sem credenciais reais nos testes de integração. Reservar os testes de IAM para um projeto de desenvolvimento controlado.

## 1. Aplicação desktop e emulador

**Entrega.** Abrir o FireGo no Windows e executar uma leitura de teste no emulador pela interface Vue, passando pelos bindings Wails e pelo SDK Go.

**Concluída em 25/12/2026.** [Especificação e resultados da validação](specs/01-desktop-emulator.md).

**Ambiente aprovado.** Seguir as [versões e os requisitos de desenvolvimento no Windows](WINDOWS.md) da ADR-019.

**Critérios de conclusão**

- [x] Gerar o executável a partir de um checkout limpo seguindo instruções documentadas e abrir a janela no Windows.
- [x] Ler um registro conhecido no emulador. Com o emulador desligado, exibir uma falha compreensível sem recorrer a um banco real.
- [x] Executar os testes Go e o build do frontend. Verificar que os pacotes internos criados até aqui independem do Wails.

**Cobertura** — RNF-01, RNF-08, RF-19.

## 2. Perfis e segurança da sessão

**Entrega.** Selecionar credenciais, testar acesso, salvar perfis e alternar entre projetos com o destino e a permissão de escrita visíveis.

**Especificação aprovada.** Ver [perfis e segurança da sessão](specs/02-connections.md) para os fluxos e as verificações.

**Critérios de conclusão**

- [ ] Confirmar acesso por leitura real e distinguir credencial inválida, permissão negada e falha de rede. Verificar que perfis, logs e bindings não expõem segredos.
- [ ] Criar e editar dois perfis, reiniciar e conferir os dados. Remover um perfil sem apagar a credencial. Solicitar nova seleção se o arquivo estiver ausente.
- [ ] Exibir projeto, banco, ambiente e modo de escrita. Testar no Go os padrões de desenvolvimento e homologação e a habilitação temporária em produção. Reconectar ao mesmo perfil de produção deve restaurar somente leitura.
- [ ] Alternar perfis durante uma leitura e simular falha na nova conexão. Encerrar o cliente anterior, cancelar operações e permanecer desconectado. Testar também expiração do prazo e fechamento da aplicação.

- [ ] Exibir a estimativa da sessão ativa e reiniciar a contagem na troca de perfil antes das novas leituras.

**Cobertura** — RF-20, RF-01, RF-02, RF-03, RF-04, RF-05, RF-19, RNF-02, RNF-03, RNF-04, RNF-05.

## 3. Navegação e editor em modo de leitura

**Entrega.** Percorrer coleções e subcoleções, abrir um documento no Monaco e formatar seu conteúdo sem gravar alterações.

**Concluída em 26/12/2026.** Ver [navegação e editor em modo de leitura](specs/03-explorer.md) para o acesso a subcoleções de pais inexistentes (ADR-017).

**Critérios de conclusão**

- [x] Carregar a hierarquia sob demanda e mostrar o caminho completo. Em uma coleção estável com 51 documentos, obter 50 na primeira página e um na segunda, sem omissões ou repetições.
- [x] Alterar um documento externamente e confirmar a nova leitura após atualização manual. Trocar de perfil e verificar que páginas, seleção e editor anteriores desaparecem mesmo com respostas atrasadas.
- [x] Abrir o exemplo do Extended JSON com destaque de sintaxe. Formatar no Monaco mantendo `9007199254740993` exato e distinguindo `42` de `42.0`. Testar a serialização de todos os tipos suportados no Go.

- [x] Conferir leituras de páginas e consultas vazias. Formatar JSON localmente não altera o total.

**Cobertura** — RF-20, RF-03, RF-06, RF-07, RF-10, RNF-04, RNF-06, RNF-07.

## 4. Primeira escrita pelo editor

**Entrega.** Editar JSON, validar, inserir um documento com ID automático ou informado e relê-lo no destino escolhido.

**Implementada em 27/12/2026.** Ver [criação individual pelo editor](specs/04-create-document.md) para os resultados do emulador e a [validação da etapa 8](specs/08-windows-results.md) para a negativa de escrita pelo IAM.

**Critérios de conclusão**

- [x] Criar documentos em coleção nova e em subcoleção. Exibir o ID gravado. Repetir um ID existente e confirmar que o original permanece intacto.
- [x] Gravar e reler no emulador o exemplo completo do Extended JSON. Comparar tipos e valores, incluindo limites numéricos, chaves escapadas e valores especiais. Rejeitar JSON inválido e tipos sem representação segura antes do envio.
- [x] Chamar a escrita diretamente pelo backend em sessão somente leitura e confirmar o bloqueio. Verificar em desenvolvimento que uma negativa de IAM prevalece mesmo com escrita local habilitada.
- [x] Simular perda de confirmação e troca de perfil durante o envio. Informar resultado desconhecido, destino original e ID disponível, sem repetir a criação com outro ID nem redirecionar a operação.

**Cobertura** — RF-05, RF-06, RF-10, RF-11, RF-12, RF-18, RF-19, RNF-03, RNF-04, RNF-06.

## 5. Inserção atômica em lote

**Entrega.** Colar um array, selecionar o formato, validar todos os itens e inserir até 100 documentos em uma única operação.

**Concluída em 27/12/2026.** Ver [inserção atômica em lote](specs/05-batch-insert.md).

**Critérios de conclusão**

- [x] No modo automático, preservar campos chamados `id` e `data`. No personalizado, usar `id` como identificador e salvar apenas `data`. Conferir os IDs retornados.
- [x] Aceitar 100 documentos válidos dentro dos limites. Rejeitar 101 itens, tamanho excessivo, ID repetido ou último item inválido antes de enviar. Identificar a posição do erro quando aplicável.
- [x] Incluir um ID já existente e verificar no emulador que nenhum documento foi criado ou sobrescrito. Confirmar que o backend bloqueia o lote inteiro em somente leitura.
- [x] Simular confirmação perdida e mostrar os IDs para conferência, sem dividir o lote ou repetir automaticamente a operação com novos IDs.

- [x] Verificar que 100 criações confirmadas somam 100 escritas e que a validação local rejeitada não soma nenhuma.

**Cobertura** — RF-20, RF-11, RF-15, RF-16, RF-17, RF-18, RF-19, RNF-03, RNF-06.

## 6. Busca, filtro e ordenação

**Entrega.** Localizar um documento por ID e consultar a coleção por um campo e valor, com ordenação e paginação no Firestore.

**Implementada em 28/12/2026.** Emulador para busca e paginação, testes simulados para IAM e índice ausente, e teste de estado Vue para respostas fora de ordem. [Especificação da etapa 6](specs/06-query.md)

**Critérios de conclusão**

- [x] Buscar um ID fora da página atual. Distinguir documento ausente de acesso negado.
- [x] Aplicar filtro tipado e ordenação a dados com valores repetidos em várias páginas. Conferir os IDs retornados contra o conjunto esperado, sem perdas ou duplicações.
- [x] Mudar filtro ou ordem durante uma consulta. Descartar o cursor e a resposta anterior. Verificar o comportamento definido para índice ausente.

**Cobertura** — RF-07, RF-08, RF-09, RF-19, RNF-06, RNF-07.

## 7. Atualização e exclusão individuais

**Entrega.** Escolher atualização parcial ou substituição completa e excluir um documento em qualquer nível da hierarquia.

**Implementada em 28/12/2026.** Emulador para os dois modos de edição, exclusão, concorrência e contadores. A perda de confirmação foi simulada após a gravação local. [Especificação da etapa 7](specs/07-document-mutations.md)

**Critérios de conclusão**

- [x] Em um documento com A e B, enviar apenas A. Conferir que a atualização parcial mantém B e a substituição o remove. Ambas preservam o ID e falham se o documento não existir.
- [x] Testar mapas aninhados e uma alteração concorrente entre leitura e gravação conforme as decisões registradas. Verificar a preservação dos tipos dos campos mantidos.
- [x] Informar que as subcoleções permanecem e verificar no emulador que excluir o documento pai preserva os descendentes.
- [x] Testar os dois modos de edição e a exclusão com escrita bloqueada, sessão expirada e confirmação de rede perdida. Não apresentar sucesso sem confirmação.

- [x] Contar uma escrita por edição e uma exclusão por documento excluído, separando as releituras.

**Cobertura** — RF-20, RF-05, RF-06, RF-11, RF-13, RF-14, RF-18, RF-19, RNF-03, RNF-04, RNF-06.

## 8. Validação do MVP no Windows

**Concluída e aceita em 29/12/2026.** O MVP foi validado com as evidências combinadas da candidata no Windows 11, dos testes Go e do emulador, da verificação de IAM e dos cenários controlados em interface instrumentada. O usuário aceitou a etapa com base nesses resultados. Alguns detalhes do roteiro não foram observados especificamente no Windows 11 e estão registrados como limitações, junto à identificação da candidata e dos ambientes. [Especificação](specs/08-windows-validation.md) · [Resultados e limitações](specs/08-windows-results.md)

**Entrega.** Gerar uma versão candidata reproduzível e registrar o resultado da validação dos 20 requisitos funcionais e oito não funcionais.

**Critérios de conclusão**

- [x] Executar os testes unitários e de integração e repetir no Windows o fluxo de conexão, navegação, criação individual e em lote, consulta, edição, exclusão e desconexão. Os detalhes não confirmados no Windows 11 estão registrados no relatório.
- [x] Conferir cada critério de [REQUIREMENTS.md](REQUIREMENTS.md) nos ambientes indicados na seção 3 daquele documento e registrar as evidências. O aceite considera as limitações e os cenários controlados identificados no relatório.
- [x] Revisar isolamento entre sessões, cancelamento, negativas de IAM, logs, arquivos de configuração e conteúdo do pacote distribuível. Confirmar ausência de credenciais e dados de teste no pacote.
- [x] Reproduzir o build e a execução com as instruções entregues. Revisar as dependências dos quatro pacotes Go e os contratos entre Vue e Go.

**Cobertura** — todos os requisitos, incluindo RNF-01, RNF-02, RNF-05 e RNF-08 no executável final.

A publicação é uma decisão separada. Antes de distribuir publicamente, confirmar a licença de código aberto e a política de distribuição. As funcionalidades fora do MVP permanecem na [seção 5 dos requisitos](REQUIREMENTS.md#5-fora-do-escopo-aprovado-para-o-mvp).
