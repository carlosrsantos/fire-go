# FireGo — Arquitetura do MVP

**Arquitetura aprovada em 25/12/2026 · ADR-023**

O FireGo é uma aplicação desktop para Windows. A interface Vue 3 chama funções Go pelos bindings do Wails. O Go acessa o Firestore pelo SDK oficial e mantém os perfis em JSON local. Tudo é distribuído como uma única aplicação, sem servidor intermediário.

As [decisões arquiteturais](DECISIONS.md) definem o escopo e o status de cada ADR. As ADRs 019 a 021 estabelecem a stack e o monólito modular. A ADR-022 confirma o nome `internal/explorer`. A ADR-023 aprova a organização dos pacotes, as dependências, os contratos e os fluxos do MVP. As questões listadas em [Pontos para validação](#pontos-para-validação) permanecem abertas.

## Organização e dependências

Começar com uma estrutura pequena e criar cada arquivo quando houver código para ele.

```text
main.go                    Inicialização do Wails e composição das dependências
app.go                     Métodos expostos ao Vue e coordenação das operações
internal/
  connection/              Sessão ativa, cliente Firestore e permissão de escrita
  config/                  Leitura e gravação dos perfis locais
  codec/                   Conversão entre Extended JSON e valores do SDK
  explorer/                Coleções, consultas, documentos e lotes
frontend/src/
  connections/             Perfis, conexão e indicador de ambiente
  explorer/                Navegação, filtros e paginação
  editor/                  Monaco, modos de edição e confirmação de escritas
```

- **main.go** cria as dependências explicitamente e registra a aplicação no Wails. Ao encerrar, usa o mesmo fluxo de desconexão da interface.
- **App** recebe os dados dos bindings, obtém a sessão adequada, chama a operação e traduz o resultado para a interface. Apenas o Go decide qual cliente usar.
- **connection** controla a vida útil do cliente. **explorer** recebe o cliente e o contexto da operação por parâmetro. Nunca procura uma conexão global. Pode começar com arquivos separados para navegação, consultas e escritas no mesmo pacote.
- **explorer** usa **codec** para ler e gravar valores e interpretar filtros. O codec não abre conexões nem faz consultas. **config** conhece apenas o formato do arquivo local. Nenhum pacote interno importa a aplicação ou o Wails.
- **Vue** mantém seleção, páginas e rascunhos. Componentes usam composables quando precisam compartilhar comportamento. Tailwind cuida dos estilos e Monaco edita o texto JSON.

Usar o SDK diretamente. Uma interface pequena só se justifica quando um consumidor precisar de outra implementação ou de um substituto em teste. Separar consultas de **explorer**, por exemplo, quando tiverem regras e dependências próprias que dificultem testar o restante do pacote.

## Contratos entre Vue e Go

Os nomes abaixo ilustram os dados que atravessam os bindings. As assinaturas finais dependem da versão do Wails. Clientes, contextos, snapshots e credenciais permanecem em Go.

| Operação | Entrada | Resultado |
|---|---|---|
| Conectar | Perfil salvo ou configuração temporária | ID da sessão, projeto, banco, ambiente e modo de escrita |
| Habilitar escrita em produção | ID da sessão e confirmação explícita | Modo de escrita efetivo |
| Listar coleções | Sessão e caminho do documento pai, vazio na raiz | Caminhos das coleções |
| Consultar documentos | Sessão, caminho da coleção, filtro e ordenação opcionais, cursor opcional | Resumos com ID e caminho, próximo cursor se houver |
| Ler por ID | Sessão e caminho completo do documento | Texto Extended JSON e versão opaca |
| Criar | Sessão, coleção, texto JSON, formato e ID quando aplicável | IDs dos documentos criados |
| Atualizar | Sessão, caminho, versão lida, modo parcial ou completo e texto JSON | Nova versão após confirmação |
| Excluir | Sessão, caminho e versão lida | Confirmação da exclusão |
| Desconectar | ID da sessão | Confirmação do encerramento |

Os caminhos são relativos ao banco ativo, como `lojas/sp/produtos/p1`. O Go valida se o destino é uma coleção ou um documento conforme a operação. A versão identifica a revisão lida. O ID da sessão identifica a conexão, inclusive quando o usuário reconecta ao mesmo perfil.

O conteúdo do editor atravessa os bindings como **texto**. Assim, um inteiro como `9007199254740993` chega intacto ao Go. A formatação também deve preservar os números. O codec segue a [especificação do FireGo Extended JSON](EXTENDED_JSON.md) e usa `UseNumber`, valida limites e preserva os tipos na ida e na volta. Strings de data continuam strings. Tipos sem representação segura impedem a gravação (ADR-014).

Em caso de erro, devolver uma categoria estável e uma mensagem segura. Distinguir validação, autenticação, permissão, rede, conflito e resultado desconhecido. Incluir a posição do item inválido quando aplicável. Omitir segredos e conteúdo de documentos dos logs e evitar repassar erros brutos do SDK.

### Estimativa de operações por sessão

A ADR-024 inclui o contador no MVP. A proposta é manter três totais em memória na sessão Go e exibir uma cópia na interface. Iniciar em zero antes das leituras de conexão. Ignorar respostas de sessões anteriores e impedir que respostas fora de ordem reduzam os totais.

Contar buscas individuais, requisições de listagem de IDs, documentos retornados por consulta (mínimo de um por consulta) e documentos com escrita ou exclusão confirmada. Reutilizar os resultados sem chamadas adicionais. Em resultado incerto, sinalizar que a estimativa pode estar incompleta e contabilizar as leituras de conferência. Ver [guia de custos](COSTS.md).

## Fluxos críticos

### Conectar e trocar de perfil

1. Pela proposta das ADRs 004 e 005, o Go abre o seletor nativo, valida a Service Account e apresenta projeto e banco para confirmação. Testa o acesso com uma leitura real. O perfil opcional em `connections.json` guarda metadados e o caminho original. Remover o perfil preserva o arquivo de credenciais.
2. Ao trocar de perfil, invalidar a sessão anterior, revogar a escrita temporária, cancelar operações e fechar o cliente antes de ativar o próximo. Limpar seleção, páginas e editor. Se a nova conexão falhar, permanecer desconectado.
3. A cada operação, conferir o ID e capturar o cliente e o contexto da mesma sessão sob uma trava curta. Liberar a trava antes da chamada de rede. Aplicar prazo de execução. O Vue descarta respostas de sessões antigas.

Cancelar uma chamada não garante que o Firestore desfez uma escrita já enviada. Se faltar confirmação, informar o destino original e o resultado incerto. Nunca reenviar a operação pela nova conexão.

### Navegar e consultar

Carregar coleções e subcoleções sob demanda, com caminho completo visível. Começar com 50 documentos por página. Buscar por ID diretamente no banco. Aplicar filtro simples e ordenação no Firestore antes de paginar (ADRs 017 e 018).

Usar ordenação estável com desempate pelo caminho do documento. Vincular o cursor à sessão, coleção, filtro e ordem. Descartá-lo quando qualquer um mudar ou ao atualizar manualmente. A interface ignora respostas de consultas anteriores mesmo dentro da mesma sessão.

### Gravar com segurança

Antes de qualquer escrita, inclusive em lote, o Go confere a sessão e a política da ADR-010. Desenvolvimento e homologação permitem escrita por padrão. Produção começa em somente leitura e exige habilitação explícita em memória para aquela sessão. A interface mostra projeto, banco, ambiente e permissão efetiva. O IAM continua determinando o acesso ao Firestore.

- **Criação individual** usa ID gerado ou informado e falha se o destino já existir. A primeira inserção cria a coleção.
- **Lote** exige seleção explícita entre objetos integrais com IDs automáticos e envelopes `{id, data}` com IDs personalizados. Validar todos os itens, IDs repetidos, tamanho e limite de 100 documentos antes do envio. Gerar e guardar os IDs para conferência. Executar um único `WriteBatch` com `Create`. Um conflito rejeita o lote inteiro. Se o resultado for desconhecido, mostrar os IDs e evitar repetição automática com novos IDs (ADRs 011 a 013).
- **Atualização** preserva o ID e exige documento existente. O modo parcial mantém campos omitidos e a substituição completa os remove. Propõe-se verificar a versão com precondição na atualização parcial e, na substituição, ler e conferir a versão dentro de uma transação antes de gravar. Em conflito, pedir recarga.
- **Exclusão individual** deve indicar que as subcoleções permanecem. Propõe-se confirmar projeto e caminho e aplicar a mesma proteção de versão (ADRs 015 e 016).

## Como validar

| Onde | Cenários prioritários |
|---|---|
| Testes unitários em Go | Perfis sem segredos, revogação da escrita, sessão antiga, limites numéricos e ida e volta dos tipos |
| Firestore Emulator, sem credenciais reais | Paginação com valores empatados, subcoleções, lote com conflito sem gravação parcial, atualização concorrente e documento inexistente |
| Interface no Windows | WebView2, troca de perfil durante uma consulta, descarte de respostas atrasadas e preservação de inteiros no editor |
| Projeto de desenvolvimento controlado | Leitura autorizada e escrita negada por IAM mesmo com permissão local |

## Pontos para validação

Antes de implementar a conexão, confirmar versões e requisitos do Windows, autenticação, persistência dos perfis e tratamento de ambientes sem classificação. A opção conservadora é iniciar esses ambientes em somente leitura.

Antes de liberar a edição, definir a semântica de mapas aninhados na atualização parcial e as proteções de versão e exclusão. Registrar as decisões aprovadas em [DECISIONS.md](DECISIONS.md).
