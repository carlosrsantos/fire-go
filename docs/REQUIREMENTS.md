# FireGo — Requisitos do MVP

**Versão 0.2 · Aprovada em 25/12/2026**

O FireGo é um cliente desktop gratuito e de código aberto para navegar pelo Google Cloud Firestore e gerenciar documentos em JSON. O fluxo principal é conectar ao banco desejado, localizar uma coleção, validar os dados e inserir um documento ou um lote sem sobrescrever dados existentes.

Este documento consolida o [registro de decisões, versão 0.16](DECISIONS.md) e a [arquitetura aprovada](ARCHITECTURE.md). Cada requisito tem um identificador e um critério de aceite observável. As referências a ADRs incluem o contexto das propostas. Os detalhes que ainda dependem de decisão estão na seção 4.

## 1. Requisitos funcionais

### Conexões e ambientes

Fontes — ADR-004, ADR-005, ADR-009, ADR-010 e ADR-023.

| ID | Requisito | Critério de aceite |
|---|---|---|
| RF-01 | Selecionar credenciais, testar o acesso e conectar ao projeto e banco escolhidos. | O teste confirma acesso por uma leitura real. Credencial inválida e falta de permissão produzem mensagens distintas. |
| RF-02 | Salvar, listar, editar e remover perfis locais. | Após reiniciar, a lista reflete as alterações. Remover um perfil preserva a credencial original. Se o arquivo referenciado estiver ausente, a aplicação solicita nova seleção. |
| RF-03 | Desconectar e alternar entre perfis com no máximo uma conexão ativa. | Ao trocar de perfil, a seleção, as páginas e o editor anteriores são limpos. Se a nova conexão falhar, a aplicação permanece desconectada. |
| RF-04 | Exibir projeto, banco, ambiente e modo de escrita da sessão ativa. | A interface identifica desenvolvimento em verde, homologação em amarelo e produção em vermelho. O modo exibido acompanha a autorização da sessão. |
| RF-05 | Aplicar a política de escrita do ambiente. | Desenvolvimento e homologação permitem escrita por padrão. Produção inicia somente leitura e exige habilitação explícita. Desconectar, trocar de perfil ou reconectar ao mesmo perfil revoga a habilitação. |

### Navegação e consultas

Fontes — ADR-017, ADR-018 e ADR-023.

| ID | Requisito | Critério de aceite |
|---|---|---|
| RF-06 | Navegar por coleções raiz, documentos e subcoleções sob demanda. | Ao abrir uma subcoleção, a trilha de navegação mostra o caminho completo. É possível ler, criar, editar e excluir documentos nesse nível. |
| RF-07 | Paginar documentos e permitir atualização manual. | Em uma coleção com 51 documentos, a primeira página mostra 50 e a seguinte mostra o restante. Atualizar reinicia a paginação e consulta o banco novamente. |
| RF-08 | Buscar um documento pelo ID exato na coleção atual. | A busca encontra um documento fora da página carregada e distingue um ID ausente de uma falha de acesso. |
| RF-09 | Filtrar por um campo e valor e ordenar por campo no Firestore. | A consulta considera toda a coleção e pagina os resultados. Alterar filtro ou ordem descarta o cursor anterior. |

### Editor e operações individuais

Fontes — ADR-011, ADR-014 a ADR-017, ADR-023 e [FireGo Extended JSON](EXTENDED_JSON.md).

| ID | Requisito | Critério de aceite |
|---|---|---|
| RF-10 | Visualizar, formatar e editar JSON convencional e FireGo Extended JSON com destaque de sintaxe. | O editor abre o documento selecionado. Formatar preserva os valores e tipos suportados, inclusive inteiros de alta precisão. |
| RF-11 | Validar o conteúdo antes de gravar. | JSON inválido ou tipo sem representação segura gera erro de validação e nenhuma escrita é enviada. |
| RF-12 | Criar um documento com ID automático ou informado, inclusive em uma nova coleção. | A inserção retorna o ID e torna a coleção acessível. Se o ID já existir, a criação falha e o conteúdo anterior permanece intacto. |
| RF-13 | Permitir escolha explícita entre atualização parcial e substituição completa. | Dado um documento com campos simples A e B, enviar apenas A preserva B no modo parcial e remove B na substituição. Ambos mantêm o ID e falham se o documento não existir. |
| RF-14 | Excluir um documento individual e informar que suas subcoleções permanecem. | Após a exclusão, o documento deixa de existir e os documentos das subcoleções permanecem acessíveis pelo caminho original no banco. |

### Inserção em lote e resultados

Fontes — ADR-011 a ADR-013 e ADR-023.

| ID | Requisito | Critério de aceite |
|---|---|---|
| RF-15 | Exigir seleção explícita do formato do array JSON. | No modo automático, cada objeto é salvo integralmente, mesmo que contenha campos `id` e `data`. No personalizado, `id` identifica o documento e somente o objeto `data` é salvo. |
| RF-16 | Validar todos os itens, IDs e limites antes de enviar o lote. | Um lote válido de 100 documentos dentro dos limites de tamanho é aceito. Com 101 itens, tamanho excessivo, ID repetido ou item inválido, nada é enviado. O erro identifica a posição do item quando aplicável. |
| RF-17 | Inserir o lote em uma única operação atômica e apresentar os IDs. | Em caso de sucesso, todos os documentos são criados. Se um ID já existir, o lote inteiro falha, sem sobrescrita ou divisão em lotes menores. |
| RF-18 | Distinguir falha confirmada de resultado desconhecido. | Se a confirmação se perder após o envio, a interface informa a incerteza, o destino original e os IDs disponíveis para conferência. A aplicação não repete automaticamente a inserção com novos IDs. |
| RF-19 | Exibir erros compreensíveis por categoria. | A interface distingue autenticação, permissão, rede, validação, conflito e resultado desconhecido sem exibir erros brutos do SDK. |

### Consumo da sessão

Fonte — ADR-024 e [guia de custos](COSTS.md).

| ID | Requisito | Critério de aceite |
|---|---|---|
| RF-20 | Exibir leituras, escritas e exclusões estimadas da sessão ativa. | Uma consulta de 50 documentos, um lote confirmado de 10 e uma exclusão acrescentam respectivamente 50, 10 e 1 aos totais. Formatar JSON não altera a contagem. Reconectar não acumula valores da sessão anterior. |

## 2. Requisitos não funcionais

Fontes — ADR-001 a ADR-003, ADR-009, ADR-010, ADR-012, ADR-014, ADR-017 a ADR-019, ADR-021 a ADR-023 e [fluxos críticos](ARCHITECTURE.md#fluxos-críticos).

| ID | Propriedade | Critério de aceite |
|---|---|---|
| RNF-01 | Compatibilidade e operação local | A aplicação desktop inicia no Windows e permite executar o fluxo principal usando Vue, Wails, Go e o SDK oficial, sem depender de servidor intermediário próprio. |
| RNF-02 | Confidencialidade | O FireGo não persiste chaves privadas, tokens ou cópias das credenciais. Os bindings não expõem segredos. Logs omitem segredos e conteúdo dos documentos, inclusive em falhas. |
| RNF-03 | Controle de acesso | Mesmo que a interface seja contornada, o Go bloqueia toda escrita em sessão somente leitura, inclusive lotes. A habilitação em produção fica apenas em memória. Uma negativa de IAM prevalece sobre a permissão local. |
| RNF-04 | Isolamento de sessões | Ao trocar de perfil, uma chamada da sessão antiga é rejeitada ou permanece vinculada ao cliente original. Respostas atrasadas não repovoam a tela e nenhuma escrita é redirecionada. |
| RNF-05 | Ciclo de vida e cancelamento | As operações têm prazo e aceitam cancelamento. Desconectar ou fechar a aplicação cancela chamadas pendentes e encerra o cliente. Uma escrita já enviada segue RF-18 se o resultado for incerto. |
| RNF-06 | Integridade dos dados | Ler, formatar, gravar e reler preserva valor e tipo. O inteiro `9007199254740993` permanece exato e uma string com aparência de data continua string. O conteúdo do editor atravessa os bindings como texto. |
| RNF-07 | Eficiência e consistência da navegação | A listagem busca páginas sob demanda sem carregar toda a coleção. Com dados estáveis e valores de ordenação repetidos, percorrer páginas não omite nem duplica documentos. Respostas de consultas substituídas são descartadas. |
| RNF-08 | Manutenibilidade | A revisão de código confirma as responsabilidades de `connection`, `config`, `codec` e `explorer`, composição manual e ausência de dependência do Wails nos pacotes internos. |

## 3. Verificação do MVP

| Ambiente | Cenários prioritários | Requisitos |
|---|---|---|
| Testes unitários em Go | Perfis sem segredos, revogação de escrita, sessão inválida, conversão de tipos e validação de lotes | RF-02, RF-05, RF-11, RF-15, RF-16, RNF-02 a RNF-06 |
| Firestore Emulator sem credenciais reais | Hierarquia, paginação com empates, consultas, documento ausente, campos omitidos e conflito em lote | RF-06 a RF-09, RF-12 a RF-17, RNF-07 |
| Aplicação no Windows | Fluxo completo, troca de perfil durante consulta, precisão no editor, falhas de rede e perda de confirmação simulada | RF-01 a RF-05, RF-10, RF-18, RF-19, RF-20, RNF-01, RNF-04 a RNF-06 |
| Projeto de desenvolvimento controlado | Leitura autorizada e escrita negada pelo IAM com escrita local habilitada | RF-01, RF-05, RF-19, RNF-03 |
| Revisão de código | Dependências entre pacotes e limites dos bindings | RNF-02, RNF-08 |

## 4. Pontos em aberto

Estas escolhas dependem de validação. Os critérios acima cobrem apenas o comportamento já definido.

| Área | Decisão pendente | Referência |
|---|---|---|
| Plataforma | Versões das dependências, requisitos de build do Windows e WebView2 | ADR-019 |
| Conexão | Uso de arquivo JSON de Service Account, fluxo de seleção e confirmação, conexão temporária e formato de persistência dos perfis locais | ADR-004 e ADR-005 |
| Ambientes | Política para perfis sem classificação | ADR-010 |
| Navegação e consultas | Acesso pela árvore a subcoleções de pais inexistentes, operadores de filtro e tratamento de índices ausentes | ADR-017 e ADR-018 |
| Edição e exclusão | Mapas aninhados, caminhos de campos, controle de concorrência por versão e confirmação de exclusão | ADR-008, ADR-015 e ADR-016 |
| Distribuição | Licença de código aberto e política de distribuição | Questões em aberto de DECISIONS.md |

## 5. Fora do escopo aprovado para o MVP

- Conexões simultâneas, listeners em tempo real e suporte inicial a Linux ou macOS.
- Múltiplos filtros, consultas de grupo de coleções e editor avançado de consultas.
- Inserção parcial de lotes, atualização ou exclusão em lote e exclusão recursiva.
- Importação de documentos por arquivo, exportação e formato REST para edição.

Copiar e duplicar documentos continuam como propostas complementares. ADC e OAuth ficam para avaliação futura.
