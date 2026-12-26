# FireGo — Desenvolvimento no Windows

**Etapa 1 · Aprovado · 25/12/2026**

Para executar o aplicativo compilado, a referência aprovada é Windows 11 x64 com Microsoft Edge WebView2 Runtime Evergreen. Para desenvolver, instalar também Git, Go, Node.js com npm e a CLI do Wails. O JDK e a CLI do Firebase entram apenas nos testes com o emulador.

O protótipo em `prototype/index.html` continua independente dessas ferramentas. O emulador está configurado em `firebase.json`. O projeto Wails fica na raiz do repositório.

## 1. Versões de referência

| Componente | Versão aprovada | Uso |
|---|---|---|
| Windows | 11 x64 em versão com suporte | Ambiente de referência para build e execução |
| WebView2 Runtime | Evergreen atualizado | Renderização da interface. Verificar a presença do runtime mesmo com Edge instalado |
| Git para Windows | 2.x | Controle de versão |
| Go | 1.26.12 | Compilação e testes. Wails e Firestore declaram Go 1.26.0 como mínimo |
| Wails | 2.17.4 | Mesma versão para CLI e módulo Go |
| SDK Firestore para Go | 1.30.0 | Acesso ao banco e ao emulador |
| Node.js e npm | 24.19.0 e 12.0.2 | Referência local para o build da interface |
| Vue e TypeScript | 3.5.48 e 7.1.2 | Interface e tipos dos bindings |
| Vite e `@vitejs/plugin-vue` | 8.4.6 e 6.1.2 | Servidor de desenvolvimento e build |
| Tailwind CSS e `@tailwindcss/vite` | 4.3.5 para ambos | Estilos |
| Monaco Editor | 0.58.0 | Adicionar na etapa 3, quando houver editor |
| JDK | 25 LTS | Execução local do Firestore Emulator |
| `firebase-tools` | 16.0.1 | Iniciar o emulador pelo npm, sem instalação global |

Manter a linha Go 1.26 com as correções disponíveis e aproveitar o Node 24 já instalado. Os plugins Vue e Tailwind declaram suporte ao Vite 8. As versões atendem aos requisitos declarados consultados, mas a combinação ainda precisa passar pelo primeiro build, pela verificação de tipos e pelo teste no WebView2.

Windows 10 22H2 x64 pode servir para o primeiro teste de compatibilidade com dados fictícios. O suporte regular do Windows 10 Home terminou em outubro de 2025. O teste local não estabelece suporte oficial do FireGo a essa plataforma.

## 2. Preparar e conferir o ambiente

Para usar as ferramentas locais do FireGo, execute `.\scripts\dev.ps1` na raiz do repositório a cada novo terminal PowerShell. O script seleciona o Go 1.26.12 pelo gerenciador do Go e prioriza os binários de `.tools/bin` e o JDK extraído em `.tools/java/jdk-25*`, quando disponíveis. A ativação vale somente para o terminal atual. A pasta `.tools` não é versionada.

Usar o PowerShell na raiz do repositório. Instalar as ferramentas ausentes pelos canais oficiais de [Git](https://git-scm.com/downloads/win), [Go](https://go.dev/dl/), [Node.js](https://nodejs.org/en/download), [WebView2 Evergreen](https://developer.microsoft.com/microsoft-edge/webview2/) e [JDK 25](https://adoptium.net/temurin/releases/?version=25). Reabrir o terminal após mudanças no PATH.

```powershell
git --version
go version
go env GOOS GOARCH
node --version
npm.cmd --version
java -version
javac -version
```

Para instalar a CLI do Wails localmente, executar o bloco abaixo em um terminal dedicado na raiz do repositório. Se o comando não estiver no PATH, incluir o diretório indicado por `go env GOBIN` ou, se vazio, a pasta `bin` de `go env GOPATH`.

```powershell
$env:GOBIN = Join-Path $PWD ".tools\bin"
$env:GOTOOLCHAIN = "go1.26.12"
go install github.com/wailsapp/wails/v2/cmd/wails@v2.17.4
.\scripts\dev.ps1
wails version
wails doctor
npx.cmd --yes firebase-tools@16.0.1 --version
```

O primeiro uso do npm e do emulador pode baixar dependências. O diagnóstico deve reconhecer o WebView2 e as ferramentas de build. Corrigir falhas antes de gerar o executável.

## 3. Primeiro build e leitura isolada

Para testar o ambiente sem compilar o projeto Wails, execute `.\scripts\dev.ps1` e depois o comando abaixo com a porta 8080 livre. Ele inicia o emulador, grava e lê um documento fictício via HTTP local e encerra o processo. O teste pela interface Go/Vue continua pendente.

```powershell
npx.cmd --yes firebase-tools@16.0.1 emulators:exec --only firestore --project demo-firego "node scripts/check-emulator.cjs"
```

Para reproduzir o build, manter versionados `go.mod`, `go.sum`, `frontend/package.json`, `frontend/package-lock.json`, `wails.json` e `firebase.json`. O primeiro `wails build` gera os bindings usados pelo TypeScript, instala as dependências com `npm ci` e compila o frontend.

O emulador está configurado para escutar em `127.0.0.1:8080`. No primeiro terminal, iniciar somente o Firestore com o projeto fictício `demo-firego`.

```powershell
npx.cmd --yes firebase-tools@16.0.1 emulators:start --only firestore --project demo-firego
```

No segundo terminal, definir o endereço sem protocolo antes de iniciar o processo Go.

```powershell
$env:FIRESTORE_EMULATOR_HOST = '127.0.0.1:8080'
.\scripts\dev.ps1
wails build
go test ./...
node scripts/check-emulator.cjs
go test -tags=integration -count=1 ./...
.\build\bin\FireGo.exe
```

O modo de teste deve conferir o host local e usar o mesmo projeto `demo-firego` antes de criar o cliente. Se a variável estiver ausente ou apontar para outro destino, interromper o teste. Não usar credenciais reais nem tentar conexão alternativa.

Para validar a [etapa 1](ROADMAP.md), preparar um registro conhecido no emulador, por exemplo `diagnostico/conexao` com `{"status":"ok"}`. Abrir o executável de `build/bin` no terminal configurado e confirmar a leitura pela interface. Parar o emulador e repetir a leitura. A operação deve terminar com erro compreensível e sem acesso a um projeto real. Repetir o build em checkout limpo antes de concluir a etapa.

## 4. Fontes para revisão

- [Instalação do Wails v2](https://v2.wails.io/docs/gettingstarted/installation/), [módulo Wails](https://proxy.golang.org/github.com/wailsapp/wails/v2/@v/v2.17.4.mod), [módulo Firestore](https://proxy.golang.org/cloud.google.com/go/firestore/@v/v1.30.0.mod) e [versões do Go](https://go.dev/doc/devel/release).
- [Distribuição do WebView2](https://learn.microsoft.com/en-us/microsoft-edge/webview2/concepts/distribution) e [ciclo de vida do Windows 10](https://learn.microsoft.com/en-us/lifecycle/products/windows-10-home-and-pro).
- [Configuração do emulador](https://firebase.google.com/docs/emulator-suite/install_and_configure) e [conexão ao Firestore Emulator](https://firebase.google.com/docs/emulator-suite/connect_firestore).
- [Registro npm](https://www.npmjs.com/), [plugin Vue](https://registry.npmjs.org/@vitejs/plugin-vue/6.1.2) e [plugin Tailwind](https://registry.npmjs.org/@tailwindcss/vite/4.3.5).
