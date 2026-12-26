# FireGo

Cliente desktop para Google Cloud Firestore, desenvolvido com Go, Wails, Vue e TypeScript. A tela **Conexões** gerencia perfis e testa acesso ao Firestore. A aba **Emulador local** oferece um diagnóstico com dados fictícios.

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
