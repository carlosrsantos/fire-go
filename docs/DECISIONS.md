# FireGo — Guia de decisões arquiteturais

**Versão:** 0.21 | **Data:** 2026-12-27 | **Status:** arquitetura aprovada, com pendências indicadas em cada ADR

## 1. Objetivo
Criar um cliente desktop gratuito e open source para Google Cloud Firestore, com navegação por coleções e documentos e inserção/edição amigável em JSON. Repositório: `fire-go`.

## 2. Registro de decisões

| ID | Decisão | Status |
|---|---|---|
| ADR-001 | Aplicação desktop, não CLI | Definida |
| ADR-002 | Go + TypeScript | Definida |
| ADR-003 | Wails, Vue 3, Tailwind e Monaco Editor | Aceita (ADR-019) |
| ADR-004 | Importar arquivo JSON de Service Account no MVP | Aceita |
| ADR-005 | Persistir perfis em connections.json, sem copiar segredos | Aceita |
| ADR-006 | SDK oficial Firestore para Go, sem servidor externo | Proposta |
| ADR-007 | Paginação e suporte explícito a tipos Firestore | Proposta |
| ADR-008 | Escritas protegidas contra sobrescrita acidental | Proposta |
| ADR-009 | Múltiplos perfis, apenas uma conexão ativa no MVP | Aceita |
| ADR-010 | Política de segurança por ambiente | Aceita |
| ADR-011 | Inserção JSON individual e em lote no MVP | Aceita quanto ao escopo; detalhes propostos |
| ADR-012 | Lote atômico de até 100 documentos | Aceita |
| ADR-013 | Dois formatos explícitos de inserção em lote | Aceita |
| ADR-014 | FireGo Extended JSON no MVP | Aceita |
| ADR-015 | CRUD básico completo no MVP | Aceita quanto ao CRUD; detalhes propostos |
| ADR-016 | Atualização parcial e substituição completa | Aceita quanto às modalidades; proteções propostas |
| ADR-017 | Navegação hierárquica em coleções e subcoleções | Aceita |
| ADR-018 | Consultas e filtros básicos | Aceita |
| ADR-019 | Stack tecnológica, Windows e documentação modular | Aceita |
| ADR-020 | Organização da documentação (detalha ADR-019) | Aceita |
| ADR-021 | Monólito modular desktop simplificado | Aceita |
| ADR-022 | Nome do pacote explorer | Aceita |
| ADR-023 | Arquitetura inicial do MVP | Aceita |
| ADR-024 | Contador estimado de operações por sessão | Aceita |

### ADR-003 — Interface e runtime
Usar Wails para integrar Go e TypeScript; Vue 3 para UI, Tailwind para estilos e Monaco para edição JSON. Alternativas: Electron, Tauri e Avalonia. A escolha aproveita a stack definida e evita distribuir Chromium completo. Validar versão do Wails e requisitos do WebView antes da implementação.

### ADR-004 — Autenticação

**Status:** aceita em 2026-12-26. Ver [especificação da etapa 2](specs/02-connections.md).

Selecionar arquivo JSON de Service Account pelo diálogo nativo. Ler e validar no backend Go, identificar project_id, permitir confirmar o projeto e informar database ID (padrão `(default)`). Testar acesso com uma operação real de leitura; criar o cliente sozinho não comprova autorização. Não enviar o conteúdo das credenciais ao frontend. Usar SDK oficial e credenciais explicitamente selecionadas; não aceitar configurações arbitrárias de autenticação sem validação. ADC e OAuth ficam para avaliação futura. Chaves de Service Account são sensíveis e podem ser proibidas por políticas organizacionais; preferir credenciais de curta duração quando disponíveis.

### ADR-005 — Configuração local

**Status:** aceita em 2026-12-26. Ver [especificação da etapa 2](specs/02-connections.md).

Guardar metadados e caminho do arquivo original no diretório de configuração do usuário, obtido por `os.UserConfigDir()`. Não armazenar private_key, tokens ou o JSON de credenciais nesse arquivo. Permitir conexão temporária sem salvar perfil. Validar caminhos e tratar arquivos removidos. Gravar configurações atomicamente e restringir acesso conforme o sistema operacional. SQLite fica adiado até existir necessidade concreta.

```json
{
  "version": 1,
  "connections": [
    {
      "id": "dev-01",
      "name": "Desenvolvimento",
      "projectId": "meu-projeto-dev",
      "databaseId": "(default)",
      "authType": "serviceAccount",
      "credentialsPath": "C:/credentials/dev.json",
      "environment": "development",
      "readOnly": true
    }
  ]
}
```

### ADR-006 — Arquitetura
Frontend Vue/TypeScript → bindings Wails → serviços Go → SDK `cloud.google.com/go/firestore` → Firestore. Sem API REST própria ou backend hospedado. Serviços sugeridos: ConnectionService, CollectionService, DocumentService, ConfigService e FirestoreCodec. Encerrar clientes ao desconectar; aplicar timeout e cancelamento. Não registrar segredos ou conteúdo de documentos em logs por padrão.

### ADR-007 — Navegação e representação
Listar coleções raiz e documentos paginados; usar cursor, limite e ordenação estável. Subcoleções integram o MVP conforme ADR-017. JSON comum não preserva todos os tipos: timestamp, referência, geopoint, bytes e distinção inteiro/double. Usar `json.Decoder.UseNumber` e conversão explícita com validação de limites; definir representação tipada antes de habilitar edição de documentos existentes. Não converter silenciosamente tipos desconhecidos. Firestore cobra operações conforme seu modelo de preços.

### ADR-008 — Segurança de escrita
Aplicar política de leitura e escrita conforme ADR-010, também no backend. SDK de servidor usa IAM, não Firebase Security Rules. Usar menor privilégio. A criação individual usa Create com ambos os modos de ID e falha se o caminho já estiver ocupado. Para o modo automático, o Go gera o ID antes do envio. Edição no MVP com proposta de precondição de versão/LastUpdateTime para evitar perda de atualização. Confirmar operações destrutivas e destacar projeto/banco/ambiente. Não versionar credenciais; incluir padrões apropriados no .gitignore sem excluir exemplos seguros.

### ADR-009 — Gerenciamento de conexões
**Status:** aceita em 2026-12-21.

**Contexto:** o usuário precisa alternar entre projetos e ambientes sem configurar novamente as credenciais a cada uso.

**Alternativas:** uma única conexão cadastrada; múltiplos perfis com uma conexão ativa; múltiplas conexões simultâneas.

**Decisão:** permitir múltiplos perfis cadastrados, mantendo apenas uma conexão ativa por vez no MVP. Conexões simultâneas ficam fora do escopo inicial.

**Consequências:** menor complexidade de gerenciamento de clientes e menor risco de operar no ambiente incorreto, ao custo de não permitir comparação simultânea entre projetos.

**Detalhamento aprovado em 2026-12-26:** cadastrar, editar, remover e testar perfis; conectar, desconectar e alternar; exibir projeto, banco e ambiente ativos; cancelar operações pendentes e encerrar o cliente anterior na troca; limpar a seleção e os dados da conexão anterior; impedir que respostas antigas ou escritas pendentes sejam direcionadas à nova conexão. A ADR-005 define a persistência dos perfis.

### ADR-010 — Segurança dos ambientes
**Status:** aceita em 2026-12-21.

**Contexto:** reduzir o risco de alterações acidentais em produção.

**Alternativas:** permissões totalmente configuráveis pelo usuário; política padrão por ambiente com autorização temporária em produção.

**Decisão:** desenvolvimento (verde) e homologação (amarelo) permitem leitura e escrita por padrão; produção (vermelho) inicia somente leitura. Escrita em produção exige habilitação explícita, válida apenas na conexão atual. Desconectar ou trocar de projeto revoga essa habilitação. Frontend e backend devem aplicar a política; o backend valida toda operação de escrita. IAM permanece obrigatório e prevalece sobre permissões locais.

**Consequências:** menor risco de escrita acidental, com uma etapa adicional para alterações em produção. A classificação local do ambiente não substitui controles IAM.

**Detalhamento aprovado em 2026-12-26:** confirmação com identificação do projeto e banco; indicador persistente do modo de escrita; autorização mantida apenas em memória, nunca no perfil salvo. Ambientes não classificados ficam em somente leitura até classificação explícita. A opção do perfil **Sempre somente leitura** prevalece sobre o ambiente.

### ADR-011 — Inserção de documentos via JSON
**Status:** escopo central aceito em 2026-12-21; detalhes técnicos abaixo propostos para validação.

**Contexto:** reduzir o trabalho manual de inserção no console Firestore, principal motivação do FireGo.

**Decisão:** incluir no MVP inserção com ID automático, ID personalizado e inserção em lote por array JSON. Validar JSON antes da escrita, oferecer formatação e destaque de sintaxe, e não sobrescrever silenciosamente documentos existentes.

**Criação individual aprovada em 2026-12-27.** Usar Create com ID informado ou gerado antes do envio. Se a confirmação se perder, exibir destino e ID para conferência. Ver a [especificação da etapa 4](specs/04-create-document.md).

**Detalhamento aprovado para lote em 2026-12-27:** validar todos os itens antes de enviar; usar um lote atômico por operação conforme ADR-012, com limite conservador de 100 documentos e respeito aos limites de tamanho do Firestore. Rejeitar lotes maiores no MVP em vez de dividir silenciosamente. Usar WriteBatch.Create com referências geradas para IDs automáticos. Não repetir automaticamente uma operação de resultado incerto com novos IDs. Exibir destino, quantidade, resultado e IDs gerados. Aplicar ADR-010 no backend. Formato de IDs conforme ADR-013; representação de tipos nativos conforme ADR-014.

**Consequências:** menos operações manuais e maior produtividade; exige validação, controle de limites e tratamento explícito de falhas e resultados incertos.

### ADR-012 — Atomicidade na inserção em lote
**Status:** aceita em 2026-12-21.

**Contexto:** evitar inserções incompletas e duplicidades.

**Alternativas:** lote atômico ou inserção parcial.

**Decisão:** utilizar um único WriteBatch por operação, com até 100 documentos, respeitando também os limites de tamanho do Firestore. Validar todos os itens antes do commit; utilizar Create para impedir sobrescrita; rejeitar IDs repetidos no lote e conflitos com documentos existentes. Não dividir lotes silenciosamente. Inserção parcial fica fora do MVP. Em caso de resultado desconhecido, informar o usuário e não repetir automaticamente a operação com novos IDs.

**Consequências:** consistência de tudo ou nada para commits confirmados; lotes maiores serão rejeitados. Falhas de transporte podem deixar o resultado desconhecido.

**Detalhamento aprovado em 2026-12-27:** preservar os IDs gerados antes do commit para facilitar a conferência posterior. O formato de IDs personalizados em lote é definido na ADR-013.

### ADR-013 — Formatos de inserção em lote
**Status:** aceita em 2026-12-21.

**Contexto:** permitir IDs automáticos e personalizados sem confundir metadados com campos do documento.

**Alternativas:** formatos explícitos, detecção automática ou mapeamento de campo arbitrário.

**Decisão:** o usuário seleciona explicitamente um dos dois formatos. IDs automáticos: array de objetos, cada objeto armazenado integralmente. IDs personalizados: array de objetos com `id` (identificador) e `data` (objeto armazenado). Não inferir formato nem mapear campos arbitrários no MVP. Aplicar atomicidade, limite de 100 documentos e proteção contra sobrescrita da ADR-012.

Exemplo automático:
```json
[{"name":"Camera 01","active":true}]
```

Exemplo personalizado:
```json
[{"id":"device-001","data":{"name":"Camera 01","active":true}}]
```

**Consequências:** contrato previsível e ausência de conflito com campos `id` dentro dos dados.

**Detalhamento aprovado em 2026-12-27:** validar IDs segundo as restrições do Firestore, rejeitar envelopes inválidos e informar a posição do item com erro antes do commit. Ver a [especificação da etapa 5](specs/05-batch-insert.md).

### ADR-014 — FireGo Extended JSON
**Status:** aceita em 2026-12-21.

**Contexto:** facilitar a edição manual preservando tipos nativos.

**Alternativas:** formato REST oficial, formato próprio ou ambos.

**Decisão:** aceitar JSON convencional com extensões próprias no MVP. Adiar formato REST. Não inferir datas a partir de strings; validar tipos antes de escrever.

**Detalhamento aprovado em 2026-12-25.** A [especificação do FireGo Extended JSON, versão 0.1](EXTENDED_JSON.md) define a gramática, os seis marcadores, o escape de chaves, a precisão numérica e os limites. O codec Go recebe texto e rejeita tipos sem representação segura, incluindo vetores.

**Consequências:** edição simples, responsabilidade própria pela conversão e testes de ida e volta.

### ADR-015 — CRUD básico de documentos
**Status:** aceita em 2026-12-21 quanto ao CRUD; detalhes técnicos propostos.

**Contexto:** corrigir ou excluir documentos sem recorrer ao console do Firestore.

**Alternativas:** MVP restrito a leitura e inserção ou CRUD completo.

**Decisão:** incluir criação, leitura, atualização e exclusão individual no MVP, preservando a inserção atômica em lote e as regras de segurança das ADRs anteriores.

**Detalhamento proposto:** copiar e duplicar documentos via Extended JSON; edição conforme ADR-016; usar precondição LastUpdateTime para impedir alterações concorrentes silenciosas. Confirmar exclusão com identificação do projeto e caminho do documento. Exclusão de documento não exclui automaticamente suas subcoleções. Não oferecer exclusão recursiva ou atualização/exclusão em lote no MVP.

**Consequências:** maior autonomia do usuário; necessidade de testes de concorrência, preservação de tipos e operações destrutivas.

### ADR-016 — Atualização e exclusão de documentos
**Status:** aceita em 2026-12-21 quanto às duas modalidades de atualização; proteções e detalhes técnicos propostos.

**Contexto:** permitir editar documentos existentes sem remover campos inadvertidamente.

**Decisão:** oferecer seleção explícita entre atualização parcial (preserva campos omitidos) e substituição completa (remove campos omitidos). Ambas preservam o ID, utilizam Extended JSON e não criam documentos inexistentes.

**Detalhamento proposto:** definir semântica de mapas aninhados e caminhos de campos; aplicar concorrência otimista com UpdateTime/LastUpdateTime. Para substituição integral, usar transação que confira a versão antes de Set, pois Set não aceita diretamente essa precondição no SDK Go. Em conflito, solicitar recarga. Confirmar exclusão com projeto e caminho do documento; aplicar precondição de versão e preservar subcoleções. Respeitar ADR-010 em todas as escritas.

**Consequências:** flexibilidade na edição, com necessidade de testes de conflitos, campos omitidos e documentos inexistentes.

### ADR-017 — Navegação hierárquica
**Status:** aceita em 2026-12-21.

**Contexto:** permitir CRUD em toda a hierarquia do Firestore sem carregar todos os documentos.

**Decisão:** suportar coleções raiz e subcoleções, com lazy loading, paginação inicial de 50 documentos, breadcrumb com caminho completo e refresh manual. Permitir CRUD em qualquer nível e criação de coleção pela inserção de documento. Respeitar os limites do Firestore. Listeners em tempo real ficam fora do MVP.

**Detalhamento aprovado em 2026-12-26:** usar cursores com ordenação estável e preservar o caminho completo. Para acessar subcoleções de um pai inexistente, informar seu ID na coleção atual e listar as coleções filhas pelo caminho do pai. Ver a [especificação da etapa 3](specs/03-explorer.md).

**Consequências:** menor volume de dados carregados inicialmente; necessidade de testes de caminhos aninhados, paginação e troca de conexão.

### ADR-018 — Consultas e filtros básicos
**Status:** aceita em 2026-12-21.

**Contexto:** localizar documentos sem percorrer toda a coleção.

**Decisão:** buscar por ID exato, filtrar por um campo e valor, ordenar por campo e executar consultas diretamente no Firestore com paginação. Múltiplos filtros, Collection Group e editor avançado ficam fora do MVP.

**Detalhamento técnico proposto:** operadores `==`, `!=`, `>`, `>=`, `<`, `<=`; valores interpretados pelo Extended JSON; cursores com ordenação estável; informar erros de índices ausentes sem criá-los automaticamente. Respeitar restrições de combinação de filtros e ordenação do Firestore.

**Consequências:** pesquisa sobre toda a coleção, sujeita a índices, permissões e custos de leitura.

### ADR-019 — Stack tecnológica, plataforma e documentação
**Status:** aceita em 2026-12-21.

**Decisão:** Go, Wails, Vue 3, TypeScript, Tailwind CSS, Monaco Editor, SDK oficial Firestore, persistência local JSON, Firestore Emulator e Git/GitHub. Windows é a plataforma inicial; Linux e macOS ficam para evolução. Organizar a documentação em `docs/DECISIONS.md`, `ARCHITECTURE.md`, `REQUIREMENTS.md`, `EXTENDED_JSON.md` e `ROADMAP.md`.

**Contexto e consequências:** aproveitar familiaridade com Vue e Go, sem distribuir Chromium completo; validar WebView2 e requisitos de build Windows. Alternativas de frontend mais enxutas foram consideradas, mas Vue foi escolhido.

**Propostas técnicas:** Vite, Composition API e script setup; evitar Nuxt, Axios e bibliotecas completas de componentes; usar composables, adiar Pinia até necessidade concreta e carregar Monaco sob demanda. Monólito modular desktop, sem servidor intermediário; detalhar arquitetura antes da implementação. As versões e os requisitos de build foram aprovados em 25/12/2026 e estão em [WINDOWS.md](WINDOWS.md).

### ADR-020 — Organização da documentação
**Status:** aceita; detalha a ADR-019.

**Decisão:** separar decisões, arquitetura, requisitos, especificação Extended JSON e roadmap nos cinco arquivos previstos na ADR-019.

### ADR-021 — Arquitetura modular simplificada
**Status:** aceita em 2026-12-21.

**Contexto:** resolver um problema de produtividade com uma aplicação desktop simples e testável.

**Decisão:** monólito modular Go, comunicação direta por Wails, composição e responsabilidades separadas. Não adotar Clean Architecture completa, repositórios genéricos, CQRS, microsserviços, API REST intermediária ou frameworks de injeção de dependências.

**Diretrizes técnicas propostas:** injeção manual, interfaces apenas quando necessárias, testes unitários e de integração, KISS, YAGNI, DRY e segurança desde o início. Organização inicial por pacotes em `internal/`: connection, collection, document, query, config, security, codec e firestore. Frontend Vue organizado por funcionalidades, componentes e composables. Criar pacotes conforme necessidade; evitar dependências circulares.

**Consequências:** menor complexidade inicial; abstrações adicionais exigem justificativa concreta. A ADR-023 detalha a organização aprovada em [ARCHITECTURE.md](ARCHITECTURE.md).

### ADR-022 — Nome do pacote explorer

**Status:** aceita em 2026-12-23.

**Contexto:** o nome deve comunicar a finalidade das operações sobre coleções e documentos.

**Alternativas:** explorer ou firestore.

**Decisão:** manter o nome `internal/explorer`. A analogia com o explorador de arquivos de um sistema operacional inclui tanto navegar pela hierarquia quanto gerenciar documentos.

**Consequências:** o nome descreve a função do pacote e evita confusão com o SDK `firestore`. A divisão interna das operações pode evoluir conforme a necessidade.

### ADR-023 — Arquitetura inicial do MVP

**Status:** aceita em 2026-12-25.

**Contexto:** a ADR-021 definiu o monólito modular. Faltava estabelecer as responsabilidades dos pacotes e os contratos entre Vue e Go.

**Alternativas:** separar coleções, documentos, consultas e segurança em pacotes próprios desde o início ou agrupar operações que compartilham dependências.

**Decisão:** adotar a [arquitetura do MVP](ARCHITECTURE.md). O pacote `connection` controla a sessão e a autorização local de escrita, `config` cuida dos perfis, `codec` converte valores e `explorer` reúne navegação, consultas e CRUD. A aplicação compõe as dependências manualmente e expõe os contratos ao Vue pelo Wails.

**Consequências:** as operações compartilham o cliente e o contexto da sessão sem depender de estado global. Novos pacotes e interfaces exigem uma necessidade concreta. As assinaturas dos bindings são ilustrativas e os pontos explicitamente reservados para validação continuam em aberto.

### ADR-024 — Contador estimado de operações por sessão

**Status:** aceita em 2026-12-25.

**Contexto:** até navegar em modo somente leitura pode gerar custos.

**Alternativas:** oferecer apenas o guia de custos ou também mostrar o consumo durante o uso.

**Decisão:** incluir no MVP um contador visível de leituras, escritas e exclusões estimadas por sessão. O [guia de custos](COSTS.md) explica como interpretar os valores.

**Consequências:** o usuário acompanha o impacto das operações sem consultas adicionais ao banco. A estimativa não substitui o faturamento do projeto.

## 3. Escopo do MVP

- Exibir a estimativa de leituras, escritas e exclusões da sessão ativa.
- Selecionar credenciais, testar conexão e desconectar.
- Salvar, listar, editar e remover perfis locais (sem remover credenciais originais), conforme estratégia de persistência a validar.
- Alternar entre perfis, mantendo no máximo uma conexão ativa.
- Listar coleções raiz, subcoleções e documentos paginados, com CRUD em qualquer nível e refresh manual.
- Buscar por ID exato, filtrar por um campo e valor e ordenar resultados no Firestore, com paginação.
- Aceitar JSON convencional e FireGo Extended JSON conforme ADR-014.
- Visualizar documentos e inserir JSON validado com ID automático ou explícito, individualmente ou em lote.
- Exibir erros de autenticação, permissão, rede, validação e conflito.
- Indicar projeto, banco, ambiente e modo somente leitura.
- Aplicar política de segurança por ambiente e habilitação temporária de escrita em produção.

Edição parcial e substituição completa, além de exclusão individual, integram o MVP. Copiar e duplicar documentos são propostas complementares. Atualização e exclusão em lote, importação de arquivos em lote, exportação, consultas avançadas, listeners em tempo real e múltiplas conexões simultâneas ficam para fases posteriores.

## 4. Critérios de aceite

- O contador separa operações por sessão sem consultas adicionais (RF-20).
- Credencial válida permite leitura autorizada; inválida ou sem permissão gera erro compreensível.
- Nenhum segredo é persistido pelo FireGo ou exposto pelos bindings.
- Perfis sobrevivem à reinicialização; arquivo ausente solicita nova seleção.
- A troca de perfil encerra a conexão anterior e não reutiliza seus dados ou operações na nova conexão.
- Listagem não carrega toda a coleção; navegação usa lazy loading e paginação inicial de 50 documentos.
- Navegação em subcoleções exibe o caminho completo e permite CRUD em qualquer nível; criação de coleção ocorre pela inserção de documento.
- Busca por ID exato, filtro simples e ordenação consultam o Firestore, não apenas os documentos da página atual; resultados são paginados.
- Critério técnico proposto: índices ausentes geram mensagem compreensível sem criação automática.
- Refresh manual atualiza os dados; não há listeners em tempo real.
- Acessar subcoleções de documentos pais inexistentes pelo ID do pai, sem recriá-los.
- JSON inválido ou tipo não suportado é rejeitado antes de escrever.
- Tipos suportados preservam valor e tipo na leitura e escrita; strings de data não são convertidas implicitamente.
- Inserção com ID existente não sobrescreve dados.
- Um array JSON válido permite inserir múltiplos documentos; itens inválidos são rejeitados antes da escrita.
- Ambos os formatos da ADR-013 funcionam conforme seleção explícita; no formato personalizado somente `data` é armazenado.
- Lote atômico de até 100 documentos, sem divisão silenciosa; conflitos rejeitam todo o lote; falhas e resultados incertos são informados.
- É possível editar e excluir individualmente documentos existentes, respeitando permissões e tipos suportados.
- Atualização parcial preserva campos omitidos; substituição completa os remove. Nenhuma modalidade altera o ID ou cria documento inexistente.
- Critérios técnicos propostos: conflitos de versão impedem sobrescrita ou exclusão silenciosa; exclusão exige confirmação e não remove subcoleções.
- Modo somente leitura bloqueia escrita no backend.
- Produção inicia somente leitura mesmo após uma sessão anterior com escrita habilitada.
- Escrita em produção exige habilitação explícita; desconexão e troca de projeto revogam a autorização.
- A habilitação local nunca contorna uma negativa de IAM.
- Testes unitários de configuração e codec; testes de integração com Firestore Emulator, sem credenciais reais; teste controlado de IAM em projeto de desenvolvimento.

## 5. Questões em aberto
- Confirmar semântica de mapas aninhados na atualização parcial, precondições e confirmação de exclusão.
- Definir a estratégia de ADC/OAuth.
- Definir licença open source e política de distribuição.

## 6. Evolução deste documento
Manter este arquivo em `docs/DECISIONS.md`. Novas decisões devem registrar contexto, alternativas, decisão, consequências e status (proposta, aceita ou substituída). Não considerar propostas como requisitos aprovados até validação explícita.
