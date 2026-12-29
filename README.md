# FireGo

Cliente desktop para Google Cloud Firestore, desenvolvido com Go, Wails, Vue e TypeScript. A tela **Conexões** gerencia perfis e testa acesso ao Firestore. O **Explorador** navega por coleções e subcoleções e permite visualizar e criar documentos em FireGo Extended JSON, individualmente ou em lote. A aba **Emulador local** oferece uma sessão de teste com dados fictícios.

## Preparar o ambiente

Abra o PowerShell na raiz do repositório. Para compilar, use Git, Go 1.26.12, Wails 2.17.4, Node.js 24 e npm 12. Para abrir a janela, instale o WebView2 Runtime. O emulador requer JDK 25. Consulte o [guia do Windows](docs/WINDOWS.md) para instalar as ferramentas.

Execute `.\scripts\dev.ps1` em cada novo terminal. O script ativa as ferramentas disponíveis para a sessão atual. Ele não instala o Wails nem o JDK.

## Compilar

O build pode ser feito com o emulador desligado.

```powershell
.\scripts\dev.ps1
wails doctor
wails build
```

O Wails gera os bindings, instala as dependências do frontend com `npm ci` quando necessário e compila a interface. O executável fica em `build\bin\FireGo.exe`. Em um checkout novo, faça o primeiro build antes de executar os testes Go ou compilar o frontend separadamente.

## Conectar ao Firestore

Abra o FireGo em um terminal sem a variável `FIRESTORE_EMULATOR_HOST`. Em **Conexões**, clique em **Novo perfil**, selecione o JSON de uma conta de serviço e confirme o projeto. Informe o banco e o ambiente, depois use **Testar acesso**, **Salvar perfil** ou **Conectar sem salvar**. Testar e conectar fazem uma leitura no banco escolhido. Produção inicia em somente leitura. Consulte a [especificação da etapa 2](docs/specs/02-connections.md).

## Executar e testar no emulador

**Terminal 1 — iniciar o emulador.** Deixe o processo em execução. A porta 8080 precisa estar livre.

```powershell
.\scripts\dev.ps1
npx.cmd --yes firebase-tools@16.0.1 emulators:start --only firestore --project demo-firego
```

**Terminal 2 — preparar o documento e abrir o FireGo.** Aguarde a inicialização do emulador antes de executar estes comandos.

```powershell
.\scripts\dev.ps1
$env:FIRESTORE_EMULATOR_HOST = '127.0.0.1:8080'
node scripts/check-emulator.cjs
.\build\bin\FireGo.exe
```

Abra a aba **Emulador local** e clique em **Testar leitura**. O resultado esperado é **Leitura concluída** e `status = ok`. Abra o executável pelo terminal configurado para que ele receba a variável de ambiente.

Para desenvolver com recarga automática, substitua a última linha por `wails dev`. Use `Ctrl+C` no terminal correspondente para encerrar o modo de desenvolvimento ou o emulador.

Se reiniciar o emulador, execute novamente `node scripts/check-emulator.cjs`. O script grava e confere o documento fictício no projeto `demo-firego`. A janela permite repetir a leitura sem reiniciar o FireGo.

## Testar o explorador no emulador

Com o Firestore Emulator ativo no primeiro terminal, prepare os dados fictícios e abra o executável atualizado em outro PowerShell na raiz do projeto.

```powershell
.\scripts\dev.ps1
$env:FIRESTORE_EMULATOR_HOST = '127.0.0.1:8080'
node scripts/seed-explorer.cjs
.\build\bin\FireGo.exe
```

1. Abra **Emulador local → Conectar ao emulador local**. O FireGo abre o **Explorador**.
2. Selecione a coleção `explorador`. Passe para **Próxima** e confira `doc-051`. Volte com **Anterior**.
3. Abra `doc-001` e clique em **Formatar JSON**. Confira `9007199254740993`, `42` e `42.0`. A formatação não incrementa o contador.
4. Em **Abrir subcoleções por ID**, digite `pai-ausente`. Selecione **detalhes** na árvore e abra `filho`.

O script prepara esses caminhos apenas no emulador local do projeto fictício `demo-firego`. Para testar uma sessão de desenvolvimento do Firestore, inicie o FireGo em um terminal sem `FIRESTORE_EMULATOR_HOST`, conecte usando seu perfil e abra **Explorador**. As leituras na nuvem podem gerar cobrança.

## Testar a criação individual

Mantenha o emulador em execução, como no teste anterior. No segundo PowerShell, abra o FireGo atualizado com o host local.

```powershell
.\scripts\dev.ps1
$env:FIRESTORE_EMULATOR_HOST = '127.0.0.1:8080'
.\build\bin\FireGo.exe
```

1. Abra **Emulador local → Conectar ao emulador para testar escrita**. Em **Explorador**, selecione **Novo documento**.
2. Informe a coleção `etapa4_teste`, escolha **ID personalizado** e digite `primeiro`. Cole este exemplo no Monaco.

   ```json
   {"nome":"Teste local","exato":9007199254740993,"valor":42.0,"criado":{"$timestamp":"2026-12-25T13:30:00Z"}}
   ```

3. Use **Validar** e **Formatar JSON**. A contagem de operações deve permanecer igual. Clique em **Criar documento** e confira uma escrita confirmada. Use **Abrir documento criado** e confirme que o inteiro e o double foram preservados.
4. Repita a criação com a mesma coleção e o mesmo ID, alterando `nome`. Confira o aviso de ID ocupado e use **Conferir documento** para ver o valor original.
5. Para testar ID automático, crie outro documento em `etapa4_teste/primeiro/filhos`. Para testar somente leitura, reconecte com **Conectar ao emulador local** e confira que a ação **Novo documento** desaparece.

Para validar IAM no projeto de desenvolvimento da etapa 2, abra o FireGo em um terminal sem `FIRESTORE_EMULATOR_HOST`. Conecte com a conta que tem somente **Cloud Datastore Viewer**, configure o perfil como **Desenvolvimento** sem a restrição **Sempre somente leitura** e tente criar um documento de teste. A leitura deve funcionar e a criação deve retornar permissão negada. Esse teste usa o Firestore real.

## Testar a inserção em lote

Inicie o emulador e abra o FireGo como no [teste de criação individual](#testar-a-criação-individual). Em **Emulador local**, escolha **Conectar ao emulador para testar escrita**.

1. No **Explorador**, clique em **Novo lote**, informe a coleção `etapa5_teste` e escolha **IDs personalizados**. Cole o array abaixo.

   ```json
   [
     {"id":"camera-01","data":{"nome":"Câmera","serie":9007199254740993}},
     {"id":"sensor-01","data":{"nome":"Sensor","ganho":42.0}}
   ]
   ```

2. Clique em **Validar lote** e confira dois documentos válidos. Clique em **Criar lote** e confira os dois IDs, na ordem da entrada, e o acréscimo de duas escritas.
3. Tente novamente no modo personalizado com `camera-01` e um ID novo. O lote deve ser rejeitado. Volte ao explorador, clique em **Atualizar** e confira que o novo ID não aparece e que o conteúdo de `camera-01` foi preservado.
4. Em **IDs automáticos**, teste o exemplo abaixo. Os dois documentos recebem IDs gerados. O campo `id` do primeiro item permanece no conteúdo do documento.

   ```json
   [
     {"id":"codigo-interno","data":{"origem":"teste"}},
     {"nome":"Outro sensor"}
   ]
   ```

O teste é local e dispensa credenciais reais. Consulte a [especificação da etapa 5](docs/specs/05-batch-insert.md).

## Testar busca, filtro e ordenação

Prepare a coleção `explorador` como no [teste do explorador](#testar-o-explorador-no-emulador).

1. Selecione `explorador` na primeira página e busque `doc-051` em **Buscar documento por ID exato**. O conteúdo abre no editor de leitura. Busque `inexistente` para conferir a mensagem de documento ausente.
2. Abra **Filtro e ordenação**. Informe `ordem`, operador `>=`, valor `45` e direção **Decrescente**. Aplique e confira `doc-051` até `doc-045`.
3. Use **Limpar**. Selecione direção **Decrescente**, deixe os campos vazios e aplique. Use **Próxima** para conferir `doc-001` na segunda página.

Veja os operadores e o comportamento dos índices na [especificação da etapa 6](docs/specs/06-query.md).

## Testar atualização e exclusão

Com os dados fictícios do mesmo teste, escolha **Emulador local → Conectar ao emulador para testar escrita**. Use `explorador/doc-001`, que tem a subcoleção `detalhes`.

1. Abra o documento, clique em **Editar** e selecione **Atualização parcial**. Envie `{"nome":"Atualização local"}`. Use **Reler documento** e confira que os outros campos permanecem.
2. Edite o mesmo documento no modo **Substituição completa** e envie `{"nome":"Substituição local"}`. Releia e confira que só resta `nome`. As duas edições somam duas escritas. A transação de substituição e as releituras somam leituras.
3. Para simular um conflito, abra o mesmo documento em duas janelas do FireGo antes de salvar. Salve na primeira e tente salvar ou excluir na segunda usando a versão já lida. Confira o aviso de conflito e use **Descartar e reler documento**.
4. Clique em **Excluir**, confira projeto, banco e caminho e confirme. O contador soma uma exclusão. Em **Abrir subcoleções por ID**, informe `doc-001`, selecione `detalhes` na árvore e confira que `filho` continua disponível.
5. Reconecte em **Conectar ao emulador local**, abra outro documento e confira o modo somente leitura.

Execute novamente `node scripts/seed-explorer.cjs` para restaurar os dados fictícios. Consulte a [especificação da etapa 7](docs/specs/07-document-mutations.md) e a [estimativa de custos](docs/COSTS.md).

## Verificar alterações

Após o primeiro build, execute os testes unitários, a análise estática e a compilação do frontend.

```powershell
go test ./...
go vet ./...
npm.cmd --prefix frontend run build
```

Com o emulador ativo, no terminal que contém `FIRESTORE_EMULATOR_HOST`, execute `go test -tags=integration -count=1 ./...`. Os testes alteram o documento de diagnóstico e restauram o valor esperado ao terminar.

## O que versionar

| Caminho | Orientação |
|---|---|
| `build/appicon.png` | Manter o ícone de origem do aplicativo. |
| `build/windows/icon.ico` | Manter o ícone usado no Windows. Ao alterar o PNG, atualizar também o ICO. O Wails só o recria automaticamente quando está ausente. |
| `build/windows/info.json` e `build/windows/wails.exe.manifest` | Manter os modelos de metadados e configuração do executável. |
| `go.mod`, `go.sum`, `wails.json`, `frontend/package.json` e `frontend/package-lock.json` | Manter as versões das dependências e a configuração do build. |
| `build/bin/`, `frontend/dist/`, `frontend/wailsjs/`, `frontend/node_modules/` e `.tools/` | Deixar fora do Git. São saídas de compilação, bindings, dependências ou ferramentas locais. |

Consulte o [roteiro do MVP](docs/ROADMAP.md), a [especificação da etapa 1](docs/specs/01-desktop-emulator.md) e as [diretrizes do repositório](AGENTS.md).
