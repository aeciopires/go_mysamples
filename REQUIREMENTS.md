<!-- TOC -->

- [Requisitos](#requisitos)
  - [0. Do zero à primeira lição](#0-do-zero-à-primeira-lição)
  - [1. Sistemas operacionais suportados](#1-sistemas-operacionais-suportados)
  - [2. Hardware recomendado](#2-hardware-recomendado)
  - [3. Software necessário](#3-software-necessário)
    - [3.1 - Ubuntu (e WSL2)](#31---ubuntu-e-wsl2)
    - [3.2 - macOS](#32---macos)
    - [3.3 - Gerenciando versões com mise](#33---gerenciando-versões-com-mise)
    - [3.4 - `make check`](#34---make-check)
  - [4. Estrutura e configuração do projeto](#4-estrutura-e-configuração-do-projeto)
  - [5. Atalhos do Makefile](#5-atalhos-do-makefile)
  - [6. Docker e floci (lições 21 e 22)](#6-docker-e-floci-lições-21-e-22)
  - [7. Referências](#7-referências)

<!-- TOC -->

# Requisitos

Este documento lista o software e o hardware necessários para seguir a
trilha em [`docs/LEARNING-PATH.md`](docs/LEARNING-PATH.md). **Nunca usou Go,
mise ou make? Comece pela seção 0.** O resto é material de referência.

## 0. Do zero à primeira lição

Alguns conceitos antes:

- **Go** é a linguagem e também o comando `go`, que compila, executa,
  testa e baixa dependências - não é preciso instalar mais nada para
  programar.
- **mise** instala as versões exatas das ferramentas que este repositório
  usa (Go, golangci-lint, Node.js), definidas em [`mise.toml`](mise.toml).
- **make** executa os atalhos do [`Makefile`](Makefile) (`make test`,
  `make run LESSON=01`...).
- **Docker** só é necessário nas lições 21 (emulador da AWS) e 22 (imagem
  de container).

```mermaid
flowchart LR
    s1["1. instalar git, make, curl<br/>e um compilador C"] --> s2["2. instalar o mise<br/>e ativar no shell"]
    s2 --> s3["3. git clone"] --> s4["4. mise trust<br/>mise install"]
    s4 --> s5["5. make check"] --> s6["6. make test"] --> s7(["7. lição 01"])
```

1. **Instale os pacotes do sistema** ([3.1](#31---ubuntu-e-wsl2) Ubuntu/WSL2,
   [3.2](#32---macos) macOS).
2. **Instale e ative o mise** ([seção 3.3](#33---gerenciando-versões-com-mise)).
3. **Obtenha o código**:
   ```bash
   git clone https://github.com/aeciopires/go_mysamples.git
   cd go_mysamples
   ```
4. **Instale as ferramentas fixadas** (Go 1.27, golangci-lint 2.14,
   Node.js 26):
   ```bash
   mise trust && mise install
   ```
5. **Confira a máquina** ([seção 3.4](#34---make-check)):
   ```bash
   make check
   ```
6. **Rode todos os testes** (baixa as dependências na primeira vez):
   ```bash
   make test
   ```
7. **Siga as lições em ordem**, começando por
   [`lessons/01_hello_world/README.md`](lessons/01_hello_world/README.md).

## 1. Sistemas operacionais suportados

| Sistema | Arquitetura | Situação |
|---|---|---|
| Ubuntu 22.04 / 24.04 / 26.04 LTS | `amd64` (`x86_64`) | suportado |
| macOS 13 (Ventura) ou mais novo | `arm64` (Apple Silicon) e `amd64` (Intel) | suportado |
| Windows 10/11 | - | via **WSL2 com Ubuntu** (siga a seção 3.1 dentro do WSL2) |

- O Go 1.27 **exige macOS 13 Ventura ou mais novo** - segundo as
  [release notes do Go 1.27](https://go.dev/doc/go1.27), o suporte a
  versões anteriores foi encerrado.
- O Go roda nativamente no Windows, mas o `Makefile` e os scripts deste
  repositório usam `bash`; por isso o caminho suportado no Windows é o
  [WSL2](https://learn.microsoft.com/windows/wsl/install).
- Outras distribuições Linux e arquiteturas (`arm64`) devem funcionar, mas
  não foram testadas; o `make check` avisa.

## 2. Hardware recomendado

| Recurso | Mínimo | Observação |
|---|---|---|
| RAM livre | 4 GB | o `go test -race` usa bem mais memória que um teste normal |
| Disco livre | 3 GB | Go 1.27.1 instalado ocupa ~282 MB; as dependências de `lessons/` ~62 MB no cache de módulos; com Docker, some as imagens `floci/floci` (~240 MB) e `golang:1.27.1-trixie` (~885 MB depois de baixada, amd64) - medido em outubro de 2026 |
| CPU | 2 vCPU | o fuzzing (lição 10) usa todos os núcleos disponíveis |
| Rede | - | na primeira vez, para baixar o Go, as dependências (`proxy.golang.org`) e as imagens Docker; a lição 19 consulta sites públicos ao **executar** (os testes não usam rede) |

## 3. Software necessário

| Software | Versão | Obrigatório? | Para quê |
|---|---|---|---|
| [Go](https://go.dev/dl/) | 1.27 (testado com 1.27.1) | sim | tudo; fixado em `mise.toml` e nos `go.mod` |
| git | 2.x | sim | clonar o repositório |
| make | qualquer | sim | atalhos do `Makefile` |
| curl | qualquer | sim | testar as lições HTTP (16, 20) |
| [mise](https://mise.jdx.dev) | mais recente | recomendado | instala Go, golangci-lint e Node.js nas versões fixadas - [3.3](#33---gerenciando-versões-com-mise) |
| [golangci-lint](https://golangci-lint.run) | 2.x (testado com 2.14.0) | recomendado | `make lint` |
| compilador C (`gcc`) | qualquer | recomendado (Linux) | `make race` - o detector de corridas precisa de cgo e, fora do macOS, de um compilador C ([Data Race Detector](https://go.dev/doc/articles/race_detector)) |
| Docker Engine / Docker Desktop, ou [Colima](https://github.com/abiosoft/colima) | 24+ | opcional | lições 21 (floci) e 22 (imagem) |
| Node.js | 26 | opcional | `make diagrams` (renderiza os diagramas Mermaid com `npx`) |
| AWS CLI | v2 | opcional | conferir o que a lição 21 criou |
| `jq` | 1.6+ | opcional | filtrar JSON nas lições 18 e 21 |

> **Guardrail:** as versões acima (Go 1.27.1, golangci-lint 2.14.0,
> `go.yaml.in/yaml/v3` v3.0.5, `prometheus/client_golang` v1.24.1,
> `aws-sdk-go-v2/service/s3` v1.114.0, `golang.org/x/sync` v0.23.0, a imagem
> `golang:1.27.1-trixie` e o floci 2.1.0) eram as mais recentes quando este
> material foi escrito (outubro de 2026). Confira [go.dev/dl](https://go.dev/dl/),
> [pkg.go.dev](https://pkg.go.dev) e o Docker Hub antes de confiar nelas -
> elas mudam com frequência.

### 3.1 - Ubuntu (e WSL2)

```bash
# git, make, curl, jq e o compilador C (para go test -race)
sudo apt-get update && sudo apt-get install -y git make curl jq build-essential

# mise (recomendado - seção 3.3)
curl https://mise.run | sh
echo 'eval "$(~/.local/bin/mise activate bash)"' >> ~/.bashrc
# abra um terminal novo e, na raiz do repositório:
mise trust && mise install

# Docker (opcional - lições 21 e 22)
curl -fsSL https://get.docker.com | sh
sudo usermod -aG docker "$USER"   # faça logout/login depois
```

No **Windows**, instale o WSL2 com Ubuntu (`wsl --install` em um PowerShell
como administrador, conforme a
[documentação da Microsoft](https://learn.microsoft.com/windows/wsl/install))
e rode os comandos acima **dentro** do Ubuntu. Para o Docker, o
[Docker Desktop com o backend WSL2](https://docs.docker.com/desktop/features/wsl/)
é a opção documentada pela Docker.

### 3.2 - macOS

```bash
xcode-select --install          # git, make e o compilador C da Apple
brew install mise jq            # requer o Homebrew: https://brew.sh
echo 'eval "$(mise activate zsh)"' >> ~/.zshrc   # Zsh é o shell padrão do macOS
# abra um terminal novo e, na raiz do repositório:
mise trust && mise install

brew install --cask docker      # opcional - Docker Desktop (abra o app uma vez)
```

**Colima em vez do Docker Desktop** (opcional):
`brew install colima docker` e `colima start` - veja o
[README do Colima](https://github.com/abiosoft/colima#usage).

### 3.3 - Gerenciando versões com mise

O [mise](https://mise.jdx.dev) instala versões exatas de ferramentas por
projeto e as ativa quando você entra na pasta. Este repositório fixa três
em [`mise.toml`](mise.toml):

```toml
[tools]
go = "1.27"
golangci-lint = "2.14"
node = "26"
```

Ative o mise no seu shell uma vez por máquina
([referência do `mise activate`](https://mise.jdx.dev/cli/activate.html)):

| Shell | Arquivo | Linha |
|---|---|---|
| Bash | `~/.bashrc` | `eval "$(~/.local/bin/mise activate bash)"` |
| Zsh | `~/.zshrc` | `eval "$(~/.local/bin/mise activate zsh)"` (ou `eval "$(mise activate zsh)"` se instalado pelo Homebrew) |
| Fish | `~/.config/fish/config.fish` | `~/.local/bin/mise activate fish \| source` |

Depois, na raiz do repositório: `mise trust && mise install`. Confira com
`mise ls` e `go version` (deve mostrar `go1.27.x`). O `mise trust` é
pedido porque o mise só lê arquivos de configuração que você aprovou.

**Sem mise**: instale o Go pelo [guia oficial](https://go.dev/doc/install)
(no Linux, extrair o `.tar.gz` em `/usr/local` e adicionar
`/usr/local/go/bin` ao `PATH`) e o golangci-lint pelo
[guia de instalação](https://golangci-lint.run/docs/welcome/install/).

**Toolchain automática do Go**: se você tiver um Go 1.21+ mais antigo que
o exigido pelo `go.mod`, o comando `go` pode baixar sozinho a versão
necessária (comportamento padrão `GOTOOLCHAIN=auto`, documentado em
[Go Toolchains](https://go.dev/doc/toolchain)). Com `GOTOOLCHAIN=local`
ele falha com `go: go.mod requires go >= 1.27.1 (running go 1.26.5; GOTOOLCHAIN=local)`.

### 3.4 - `make check`

```bash
make check
```

roda [`scripts/check-deps.sh`](scripts/check-deps.sh), que confere o
sistema ([seção 1](#1-sistemas-operacionais-suportados)) e cada ferramenta
da [seção 3](#3-software-necessário), uma por linha:

| Marcador | Significado |
|---|---|
| `[ OK ]` | encontrado e na versão esperada |
| `[WARN]` | ferramenta recomendada/opcional ausente, ou versão antiga |
| `[FAIL]` | ferramenta obrigatória ausente ou sistema não suportado - corrija antes de continuar |

Sai com código `0` quando nada obrigatório falhou. **Nunca instala nada.**

## 4. Estrutura e configuração do projeto

- As lições formam o módulo Go em [`lessons/`](lessons/) e o validador de
  documentação, o módulo em [`tools/`](tools/). Os comandos `go` rodam
  **dentro** dessas pastas (na raiz não há `go.mod`) - detalhes em
  [`docs/ARCHITECTURE.md`](docs/ARCHITECTURE.md).
- Dependências: `go mod download` (ou `make setup`) baixa tudo; o `go test`
  e o `go run` também baixam sob demanda.
- A pasta [`src/`](src/) é o material legado do repositório e não faz
  parte da trilha.
- Editor: qualquer um serve. No VS Code, a extensão
  [Go](https://marketplace.visualstudio.com/items?itemName=golang.Go) usa o
  [gopls](https://go.dev/gopls/) para autocompletar, navegar e mostrar
  erros. Abra a pasta `lessons/` (ou configure um workspace) para o gopls
  encontrar o `go.mod`.

## 5. Atalhos do Makefile

Os alvos do `Makefile` são **atalhos** para comandos `go` documentados nas
lições. Aprenda a forma longa primeiro (`cd lessons && go test ./...`).
`make` (ou `make help`) lista tudo:

| Alvo | O que faz |
|---|---|
| `make check` | confere SO e ferramentas |
| `make setup` | `mise install` + download das dependências |
| `make run LESSON=01 ARGS="Gopher"` | executa uma lição |
| `make run-all` | executa todas as lições em ordem (pula 16 e 20, que são servidores, e 21, que precisa de AWS/floci) |
| `make test` / `make test-short` | todos os testes |
| `make test-lesson LESSON=10` | testes de uma lição, com `-v` |
| `make race` | testes com o detector de corridas |
| `make coverage` | cobertura; falha abaixo de 80% (`COVERAGE_MIN`) e gera `coverage.html` |
| `make bench [LESSON=10]` | benchmarks |
| `make fuzz LESSON=10 FUZZTIME=30s` | fuzzing de cada alvo `Fuzz*` da lição |
| `make fmt` / `make fmt-check` / `make vet` / `make lint` | formatação e análise estática |
| `make vulncheck` | `govulncheck` em todos os módulos |
| `make build` | compila todas as lições em `bin/` |
| `make cross VERSION=1.0.0` | cross-compila a lição 22 para Linux, macOS e Windows |
| `make docker-build` / `make docker-run` | imagem da lição 22 |
| `make docs-check` / `make docs-toc` | valida / regenera os sumários e links da documentação |
| `make diagrams` | renderiza os diagramas Mermaid (precisa de Node.js) |
| `make ci` | tudo o que um pull request precisa passar |
| `make clean` | remove `bin/`, relatórios de cobertura e diagramas renderizados |

## 6. Docker e floci (lições 21 e 22)

- **Lição 21** usa o [floci](https://floci.io), um emulador local da AWS
  (testado com a versão 2.1.0), para usar o S3 sem conta e sem custo:
  `docker run --rm -d --name learning-go-floci -p 4566:4566 floci/floci:latest`.
  Passo a passo e diferenças em relação à AWS real no
  [README da lição](lessons/21_aws_sdk_s3/README.md#executar).
- **Lição 22** constrói uma imagem a partir de `golang:1.27.1-trixie` e
  `gcr.io/distroless/static-debian13:nonroot`.
- O Docker Hub limita downloads anônimos; se atingir o limite, faça
  `docker login` - veja [Docker Hub usage and limits](https://docs.docker.com/docker-hub/usage/).

## 7. Referências

- [Download and install Go](https://go.dev/doc/install) e [downloads](https://go.dev/dl/)
- [Go 1.27 Release Notes](https://go.dev/doc/go1.27)
- [Go Toolchains](https://go.dev/doc/toolchain)
- [Release history e política de suporte do Go](https://go.dev/doc/devel/release)
- [mise - Getting started](https://mise.jdx.dev/getting-started.html)
- [golangci-lint](https://golangci-lint.run)
- [Data Race Detector](https://go.dev/doc/articles/race_detector)
- [Install WSL](https://learn.microsoft.com/windows/wsl/install)
- [Docker Engine install](https://docs.docker.com/engine/install/)
