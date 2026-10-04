<!-- TOC -->

- [Lição 22 - Build, cross-compilação e containers](#lição-22---build-cross-compilação-e-containers)
  - [Visão geral](#visão-geral)
  - [O que você vai aprender](#o-que-você-vai-aprender)
  - [Analogia](#analogia)
  - [Conceitos](#conceitos)
    - [Injetando a versão](#injetando-a-versão)
    - [Informações de build gravadas pelo Go](#informações-de-build-gravadas-pelo-go)
    - [Cross-compilação](#cross-compilação)
  - [Código](#código)
  - [Executar](#executar)
  - [Uso no dia a dia](#uso-no-dia-a-dia)
  - [Testes](#testes)
  - [Exercícios](#exercícios)
  - [Erros comuns](#erros-comuns)
  - [Referências](#referências)

<!-- TOC -->

# Lição 22 - Build, cross-compilação e containers

## Visão geral

Um dos maiores motivos para usar Go em infraestrutura: o resultado do
`go build` é **um único binário**, que pode ser **estaticamente ligado**
(sem depender da libc do servidor) e **compilado para outro sistema** a
partir da sua máquina - Linux ARM para um Graviton, macOS para o notebook
do time, Windows para um servidor legado. Nesta lição você injeta a versão
no binário, lê as informações de build, compila para várias plataformas e
empacota em uma imagem de container mínima.

## O que você vai aprender

- Injetar valores em tempo de build com `-ldflags "-X main.version=..."`.
- Ler as informações que o Go grava no binário (`runtime/debug.ReadBuildInfo`, `go version -m`).
- Cross-compilação com `GOOS` e `GOARCH`.
- `CGO_ENABLED=0`, `-trimpath` e `-s -w`: o que cada um faz.
- Dockerfile **multi-stage**: compilar na imagem `golang`, rodar na `distroless/static`.
- Por que o `go run` não grava a revisão do git, mas o `go build` grava.

## Analogia

- **`go build`** é uma **fábrica de móveis prontos**: em vez de mandar as
  peças e um manual (código-fonte + interpretador + bibliotecas), você
  entrega o **móvel montado**. Quem recebe não precisa de ferramentas.
- **Cross-compilação** é a fábrica produzir, no mesmo galpão, a versão do
  móvel com **tomada americana, europeia e brasileira** (`linux/amd64`,
  `darwin/arm64`, `windows/amd64`) - basta trocar a configuração da linha
  de produção (`GOOS`/`GOARCH`).
- **`-ldflags -X`** é a **etiqueta com número de série** colada no móvel na
  saída da fábrica: o mesmo projeto, mas cada lote sai com a sua versão.
- **Multi-stage build** é **montar o móvel na oficina** (imagem `golang`,
  cheia de ferramentas, ~centenas de MB) e **entregar só o móvel** em uma
  caixa pequena (imagem `distroless`, sem shell, sem gerenciador de
  pacotes). A oficina não vai junto para a casa do cliente.

## Conceitos

```mermaid
flowchart LR
    subgraph build["estágio 1: golang:1.27.1-trixie"]
        mod["COPY go.mod go.sum<br/>go mod download<br/>(camada em cache)"] --> src["COPY . ."]
        src --> gb["CGO_ENABLED=0 go build<br/>-trimpath -ldflags '-s -w -X main.version=...'"]
    end
    subgraph runtime["estágio 2: gcr.io/distroless/static-debian13:nonroot"]
        app["/app<br/>(usuário não root, uid 65532)"]
    end
    gb -->|"COPY --from=build /out/app /app"| app
    app --> img["imagem final: ~4 MB<br/>(medido nesta lição)"]
```

### Injetando a versão

```go
var version = "dev" // variável de pacote (não constante)
```

```bash
go build -ldflags "-X main.version=1.2.3" -o ../bin/build_distribute ./22_build_distribute
```

O *linker* substitui o valor da variável string `main.version`
([`cmd/link`](https://pkg.go.dev/cmd/link), flag `-X importpath.name=value`).
O `Makefile` usa `git describe --tags --always --dirty` como versão
padrão.

### Informações de build gravadas pelo Go

`go version -m <binário>` e `debug.ReadBuildInfo()` mostram a versão do Go,
o módulo, as dependências e, quando o build acontece dentro de um
repositório git, `vcs.revision` e `vcs.modified`
([`runtime/debug`](https://pkg.go.dev/runtime/debug#ReadBuildInfo)).
Observado nesta lição: com `go build` a revisão aparece; com `go run` ela
sai `unknown`; dentro do Docker também sai `unknown`, porque o contexto
do build (`lessons/`) não contém a pasta `.git`.

### Cross-compilação

```bash
GOOS=darwin GOARCH=arm64 go build -o ../bin/build_distribute-darwin-arm64 ./22_build_distribute
go tool dist list    # todas as combinações GOOS/GOARCH suportadas pelo seu Go
```

Com `CGO_ENABLED=0` o binário não depende de bibliotecas C, então a
cross-compilação não precisa de um compilador C do sistema de destino.
Lista oficial de valores: [Installing Go from source - Environment](https://go.dev/doc/install/source#environment).

| Flag | Efeito |
|---|---|
| `CGO_ENABLED=0` | desliga o cgo: binário estático, roda em `scratch`/`distroless/static` |
| `-trimpath` | remove os caminhos da sua máquina do binário (builds reproduzíveis) |
| `-ldflags "-s -w"` | remove tabela de símbolos e informações de depuração (binário menor) |
| `-ldflags "-X pkg.var=valor"` | injeta um valor em uma variável string |

## Código

- [`main.go`](main.go) - `version`, `Info`, `ReadInfo` (recebe a função de
  leitura como parâmetro, para o teste injetar um *fake*) e `Print`.
- [`main_test.go`](main_test.go) - testa `ReadInfo` com dados falsos e, em
  `TestLdflagsVersion`, **compila o binário de verdade** com `-X` e confere
  a versão (pulado com `go test -short`).
- [`Dockerfile`](Dockerfile) - build multi-stage comentado linha a linha.

## Executar

```bash
cd lessons
go run ./22_build_distribute
# version:    dev
# go:         go1.27.1
# platform:   linux/amd64
# revision:   unknown (modified: false)

go build -ldflags "-X main.version=1.2.3" -o ../bin/build_distribute ./22_build_distribute
../bin/build_distribute
# version:    1.2.3
# ...
# revision:   b7b6b32e96d2... (modified: true)
go version -m ../bin/build_distribute | head -3
```

Cross-compilação e imagem (na raiz do repositório):

```bash
make cross VERSION=1.0.0      # bin/build_distribute-{linux,darwin,windows}-{amd64,arm64}
file bin/build_distribute-darwin-arm64
# bin/build_distribute-darwin-arm64: Mach-O 64-bit arm64 executable, ...

make docker-build VERSION=1.0.0
make docker-run VERSION=1.0.0
# version:    1.0.0
# go:         go1.27.1
# platform:   linux/amd64
# revision:   unknown (modified: false)
```

O `make docker-build` executa:

```bash
docker build -f lessons/22_build_distribute/Dockerfile --build-arg VERSION=1.0.0 \
  -t learning-go/build-distribute:1.0.0 lessons
```

A imagem final ficou com **3.93MB** (`docker image ls`), e não tem shell:
`docker run --rm --entrypoint id learning-go/build-distribute:1.0.0` falha
com `exec: "id": executable file not found in $PATH`.

## Uso no dia a dia

- **Distribuir ferramentas internas** para o time como binários para Linux
  e macOS (Intel e Apple Silicon), anexados a uma *release* do repositório.
- **Imagens mínimas** para serviços e jobs: menos pacotes significa menos
  vulnerabilidades para corrigir e downloads mais rápidos.
- **Rastreabilidade**: com a versão e a revisão no binário, um
  `mytool --version` responde "qual commit está em produção?".
- **Segurança da cadeia**: rode `make vulncheck`
  ([govulncheck](https://go.dev/doc/tutorial/govulncheck)) no pipeline para
  verificar vulnerabilidades conhecidas nas dependências.

## Testes

```bash
cd lessons
go test -v ./22_build_distribute          # inclui o build real com -ldflags
go test -short -v ./22_build_distribute   # pula o build real
```

## Exercícios

1. Injete também a data do build (`-X main.buildDate=$(date -u +%Y-%m-%dT%H:%M:%SZ)`)
   e mostre-a no `Print`.
2. Troque a imagem final por `scratch` e descubra o que deixa de funcionar
   em um programa que faz HTTPS (dica: certificados de CA; a
   `distroless/static` os inclui, segundo o
   [README do distroless](https://github.com/GoogleContainerTools/distroless)).
3. Construa a imagem para `linux/arm64` com
   `docker buildx build --platform linux/arm64 ...` e compare com a
   cross-compilação do Go (`GOARCH=arm64` dentro do Dockerfile).

## Erros comuns

| Mensagem ou sintoma | Causa | Correção |
|---|---|---|
| a versão continua `dev` | caminho errado no `-X` (precisa ser `importpath.nome`; para o pacote `main`, `main.version`) ou variável não é `string` de pacote | `-X main.version=...` em uma `var` string |
| `exec /app: no such file or directory` em imagem `scratch`/`distroless/static` | binário compilado com cgo (dinâmico) | `CGO_ENABLED=0` |
| `exec format error` | binário de outra arquitetura (ex.: arm64 em amd64) | confira `GOARCH` e a plataforma da imagem |
| `x509: certificate signed by unknown authority` em `scratch` | a imagem não tem certificados de CA | use `distroless/static` ou copie os certificados |

## Referências

- [`go build`](https://pkg.go.dev/cmd/go#hdr-Compile_packages_and_dependencies) e [`cmd/link`](https://pkg.go.dev/cmd/link)
- [`runtime/debug.ReadBuildInfo`](https://pkg.go.dev/runtime/debug#ReadBuildInfo)
- [Installing Go from source - Environment (GOOS/GOARCH)](https://go.dev/doc/install/source#environment)
- [Docker: Multi-stage builds](https://docs.docker.com/build/building/multi-stage/)
- [Imagem oficial `golang` no Docker Hub](https://hub.docker.com/_/golang)
- [GoogleContainerTools/distroless](https://github.com/GoogleContainerTools/distroless)
- [Tutorial: Find and fix vulnerable dependencies with govulncheck](https://go.dev/doc/tutorial/govulncheck)
