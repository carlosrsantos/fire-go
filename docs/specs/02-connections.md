# FireGo — Etapa 2 · Perfis e segurança da sessão

**Versão 0.1 · Aprovada em 26/12/2026**

## 1. Entrega e escopo

Cadastrar, testar, editar e remover perfis de conexão. Conectar com um perfil salvo ou temporário e mostrar o projeto, o banco, o ambiente, o modo de escrita e a estimativa de operações da sessão ativa.

A etapa cobre RF-01 a RF-05, RF-19, RF-20 e RNF-02 a RNF-05. A janela de diagnóstico da etapa 1 continua disponível para testes locais. Nesta etapa, o bloqueio de escrita será exercitado por testes no Go. As telas que gravam documentos entram a partir da etapa 4. Navegação, ADC e OAuth ficam fora desta entrega.

[Roteiro](../ROADMAP.md#2-perfis-e-segurança-da-sessão) · [Requisitos](../REQUIREMENTS.md) · [Arquitetura](../ARCHITECTURE.md)

## 2. Decisões aprovadas

| Tema | Decisão |
|---|---|
| Credenciais (ADR-004) | Usar arquivo JSON de conta de serviço do Google Cloud, escolhido no diálogo nativo. Mostrar o projeto extraído de `project_id` para confirmação. O destino desta etapa é o próprio projeto da credencial. Informar o ID do banco ou usar `(default)`. |
| Perfis (ADR-005) | Salvar metadados e o caminho do arquivo original em `connections.json`. Permitir conexão temporária com os mesmos campos, mantidos em memória durante o uso. |
| Verificação de acesso (ADR-004) | Ler uma página de IDs de coleções raiz com tamanho 1 pelo SDK oficial. Uma página vazia confirma acesso. A operação verifica a permissão de listagem naquele banco. |
| Ambientes (ADR-010) | Iniciar novos perfis como **Não classificado**, em somente leitura. Para permitir escrita, classificar o destino primeiro. Oferecer uma opção explícita **Sempre somente leitura** por perfil, com precedência sobre o ambiente. |
| Autorização em produção (ADR-010) | Usar uma confirmação que exibe o projeto e o banco ativos. A autorização vale até ser revogada, desconectar, trocar de perfil ou reconectar. |

As decisões foram registradas nas ADRs 004, 005, 009 e 010 do [DECISIONS.md](../DECISIONS.md).

## 3. Fluxos da interface

- **Cadastrar ou editar.** Informar nome, banco, ambiente e restrição de escrita. Selecionar a credencial no diálogo nativo e confirmar o projeto exibido. Cancelar o diálogo mantém a seleção anterior. Salvar o perfil é uma operação local. Se a credencial estiver ausente, solicitar nova seleção.
- **Testar acesso.** Mostrar o destino, avisar que haverá uma leitura e executar o teste com um cliente temporário. Exibir o resultado no formulário e fechar o cliente. O teste de um perfil avulso preserva a conexão ativa e fica fora do contador dela.
- **Conectar.** Usar o perfil salvo ou escolher **Conectar sem salvar**. Validar localmente a configuração antes de iniciar uma troca. Quando a troca começar, limpar o estado anterior, mostrar **Conectando** e publicar a nova sessão após a leitura de acesso. Se essa tentativa falhar, mostrar **Desconectado** e o erro.
- **Gerenciar sessão.** Exibir projeto e banco sempre que houver sessão ativa. Usar rótulo e cor para o ambiente. Desenvolvimento é verde, homologação é amarelo, produção é vermelho e não classificado é neutro. Mostrar **Somente leitura** ou **Escrita habilitada** ao lado do ambiente.
- **Editar ou remover o perfil ativo.** Informar que uma alteração salva ou remoção encerra a sessão. Se gravar o arquivo local falhar, manter o perfil e a sessão anteriores. Remover um perfil preserva o arquivo de credenciais no disco.
- **Habilitar ou revogar em produção.** Mostrar ação explícita no indicador de sessão. Na confirmação, apresentar projeto e banco. Revalidar no Go o ID da sessão e a política antes de habilitar. A opção **Sempre somente leitura** impede habilitação.

## 4. Credenciais e persistência

O Go abre o seletor, lê e valida o arquivo. Validar novamente ao testar ou conectar, pois o arquivo pode ter mudado. Se `project_id` divergir do destino confirmado, solicitar nova seleção e confirmação. O frontend recebe o projeto e um identificador opaco de seleção. O Go mantém apenas os caminhos das seleções vigentes e os descarta ao concluir ou cancelar o formulário.

Aceitar somente `type: service_account`, verificar os campos exigidos e limitar a leitura a um arquivo local regular de tamanho compatível com uma credencial. Construir a configuração repassada ao SDK a partir dos campos esperados, com endpoint de token do Google e universo padrão. Rejeitar configurações que indiquem outros endpoints ou universos. Usar `firestore.NewClientWithDatabase` com `option.WithAuthCredentialsJSON(option.ServiceAccount, dadosValidados)`. A biblioteca oficial gerencia a autenticação. As credenciais ficam no Go, sem retornar JSON, chave, token ou caminho completo nos bindings ou logs.

Manter o modo de emulador explícito e separado. A abertura de um cliente real deve recusar a operação se `FIRESTORE_EMULATOR_HOST` estiver definido, pois o SDK usa essa variável para redirecionar conexões. A interface orienta reabrir o aplicativo sem a variável para usar uma conta de serviço. O diagnóstico local continua limitado a `demo-firego` em `127.0.0.1:8080`, sem credenciais. Nenhum dos fluxos tenta o outro destino em caso de falha.

Persistir em `FireGo/connections.json` dentro de `os.UserConfigDir()`. Usar a versão 1 da ADR-005 com `id`, `name`, `projectId`, `databaseId`, `authType`, `credentialsPath`, `environment` e `readOnly`. O ID é criado pelo Go e mantido após editar. `readOnly` representa a restrição do perfil, enquanto a autorização temporária pertence à sessão. Arquivo ausente significa lista vazia. Se o arquivo estiver corrompido ou usar versão desconhecida, mostrar a falha e preservar seu conteúdo.

Serializar alterações na configuração. Gravar em arquivo temporário no mesmo diretório e substituir o arquivo anterior com uma operação de substituição compatível com Windows. Conservar o arquivo anterior caso a substituição falhe. Usar as permissões de acesso da pasta de configuração do usuário. Persistir somente os campos previstos, sem conteúdo da credencial ou estado transitório.

## 5. Sessão, autorização e estimativa

- **Identidade.** Cada conexão recebe um novo ID, inclusive ao reconectar ao mesmo perfil. O Go associa ao ID o cliente, o contexto cancelável, uma cópia dos dados do perfil e a autorização. O cliente só fica disponível para operações após o teste de acesso.
- **Troca.** Invalidar a sessão anterior, revogar a autorização, cancelar as chamadas e fechar o cliente antes de ativar outro. Serializar as transições de conexão e as alterações de perfil que afetem o destino ativo ou em abertura. Desconectar ou fechar a aplicação durante uma tentativa cancela a abertura, impede sua publicação e fecha qualquer cliente criado.
- **Operações.** Conferir o ID atual e capturar o cliente e o contexto da mesma sessão sob trava curta. Liberar a trava antes de chamar o SDK. Usar prazo finito para teste e conexão. O Vue ignora retornos associados a tentativas substituídas ou sessões antigas. Uma chamada anterior nunca usa o cliente da sessão nova.
- **Escrita.** Antes de entregar um cliente para escrita, o Go verifica o ID da sessão e o modo efetivo. Desenvolvimento e homologação permitem escrita por padrão, salvo restrição do perfil. Produção exige autorização em memória. Não classificado e **Sempre somente leitura** bloqueiam escrita. O IAM continua determinando o acesso no servidor.
- **Contador.** Exibir leituras, escritas e exclusões estimadas. Iniciar os totais em zero antes do teste de acesso de uma nova conexão. A verificação bem-sucedida de uma página inicial soma uma leitura à sessão nova, inclusive com banco vazio. Nesta etapa, os totais de escritas e exclusões ficam em zero. Não consultar o banco para atualizar o contador. Respostas tardias podem afetar somente a própria sessão. Avisar que o teste avulso também pode gerar cobrança, mesmo fora do contador da conexão ativa. [Guia de custos](../COSTS.md) · [Cobrança do Firestore](https://firebase.google.com/docs/firestore/pricing)

## 6. Organização e contratos

- `internal/config` mantém o esquema versionado, lê e grava os perfis.
- `internal/connection` valida a credencial, abre o cliente, testa acesso e controla a sessão e a política de escrita.
- `app.go` coordena os pacotes e traduz resultados. O diálogo nativo fica na camada Wails.
- `frontend/src/connections/` contém a lista e o formulário de perfis, o indicador da sessão e a confirmação de escrita em produção.

| Operação | Entrada | Resposta segura |
|---|---|---|
| Listar perfis | — | ID, nome, projeto, banco, ambiente e restrição de escrita |
| Selecionar credencial | — | Estado da seleção, referência opaca e projeto identificado |
| Salvar ou remover perfil | Dados do formulário com referência opaca ou ID do perfil | Perfil atualizado ou confirmação |
| Testar perfil | ID salvo ou dados temporários | Confirmação de leitura ou erro categorizado |
| Conectar | ID salvo ou dados temporários | ID da sessão, destino, ambiente, modo efetivo e totais |
| Desconectar | ID da sessão | Confirmação |
| Habilitar ou revogar escrita | ID da sessão e confirmação quando aplicável | Modo efetivo da sessão |

Distinguir credencial ausente ou inválida, falha de autenticação, permissão negada, problema de rede ou prazo, erro de configuração e sessão encerrada. Retornar código estável e orientação em português. Usar os códigos do SDK quando disponíveis e evitar repassar mensagens brutas.

## 7. Critérios de conclusão

- [ ] **Perfis.** Criar e editar dois perfis, reiniciar e conferir a lista. Conectar sem salvar e confirmar que o perfil temporário desaparece ao reiniciar. Remover um perfil preservando o arquivo original. Renomear a credencial e conferir a orientação para selecionar outra. Simular falha de persistência e verificar que o arquivo anterior continua legível.
- [ ] **Destino e autenticação.** Rejeitar JSON inválido, credencial de tipo diferente, token endpoint inesperado e mudança de projeto após seleção. Confirmar que o fluxo real recusa o modo emulador. Testar a leitura com destino controlado, incluindo banco vazio, e distinguir falha de autenticação, permissão negada e rede. Conferir que bindings, logs e perfis não contêm segredos.
- [ ] **Isolamento.** Trocar de perfil durante uma leitura atrasada e provocar falha na próxima conexão. Confirmar cancelamento, encerramento do cliente, descarte da resposta antiga e estado desconectado. Exercitar reconexão, prazo excedido e fechamento da aplicação durante uma tentativa.
- [ ] **Política.** Testar no Go os quatro ambientes, a opção **Sempre somente leitura**, a habilitação e revogação por sessão e a recusa de um ID antigo. Conferir no Windows os indicadores e o diálogo de produção. Confirmar a negativa de IAM em projeto de desenvolvimento controlado quando houver uma operação de escrita disponível para teste.
- [ ] **Estimativa.** Em banco vazio e com dados, confirmar uma leitura estimada após conectar. Testar um perfil avulso sem alterar o contador. Trocar e reconectar para verificar que totais anteriores e respostas atrasadas ficam fora da sessão nova.
- [x] **Regressão.** Executar `wails build`, `go test ./...` e os testes de integração via emulador. Manter o diagnóstico local da etapa 1 funcional. Usar testes no Go e o emulador para validar ciclo de vida e política local. Reservar a validação de autenticação e IAM reais ao projeto de desenvolvimento controlado.

## Referências técnicas

- [Credenciais fornecidas por fontes externas](https://docs.cloud.google.com/docs/authentication/client-libraries).
- [Listagem de IDs de coleções e paginação](https://docs.cloud.google.com/firestore/docs/reference/rest/v1/projects.databases.documents/listCollectionIds).

## 8. Validação em 26/12/2026

- `wails build`, `go test -count=1 ./...` e `go vet ./...` passaram no Windows. Os testes Go cobriram persistência e reabertura de perfis, validação de credenciais, política de escrita, reconexão e cancelamento.
- Os testes de integração passaram com o Firestore Emulator. A verificação de acesso aceitou tanto a listagem vazia quanto a listagem com uma coleção. A leitura de diagnóstico da etapa 1 continuou funcionando.
- No executável, foi conferida a abertura da tela de conexões, a leitura de um perfil fictício em uma pasta de configuração isolada, o bloqueio da conexão à nuvem em modo emulador e a presença da aba **Emulador local**.
- Em projeto de desenvolvimento, o usuário confirmou a leitura com a chave JSON da conta de serviço e o papel Cloud Datastore Viewer, seguida de acesso negado após remover o papel. Esse teste cobre a permissão de listar coleções (`datastore.entities.list`). Os testes de escrita no Firestore real ficam para uma etapa com operações de escrita disponíveis.
