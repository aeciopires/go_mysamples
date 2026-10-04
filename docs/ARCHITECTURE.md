<!-- TOC -->

- [Arquitetura do repositório](#arquitetura-do-repositório)
  - [Visão geral](#visão-geral)
  - [Por que dois módulos Go](#por-que-dois-módulos-go)
  - [Uma lição por dentro](#uma-lição-por-dentro)
  - [Ferramentas do repositório](#ferramentas-do-repositório)
  - [Fluxo de validação](#fluxo-de-validação)

<!-- TOC -->

# Arquitetura do repositório

## Visão geral

O repositório tem três partes independentes:

```mermaid
flowchart TB
    root["go_mysamples/"]
    root --> lessons["lessons/<br/>módulo Go das 22 lições<br/>(lessons/go.mod)"]
    root --> tools["tools/<br/>módulo Go do validador de docs<br/>(tools/go.mod)"]
    root --> src["src/<br/>material legado<br/>(vários go.mod próprios)"]
    root --> docs["docs/ + README.md + REQUIREMENTS.md ..."]
    root --> make["Makefile + mise.toml + scripts/"]
    make -->|"cd lessons && go test ./..."| lessons
    make -->|"cd tools && go run ./checkdocs"| tools
    tools -->|"valida"| docs
    tools -->|"valida"| lessons
```

## Por que dois módulos Go

- **`lessons/`** contém o código didático e as dependências externas que
  ele usa (YAML, Prometheus, AWS SDK, errgroup).
- **`tools/`** contém só ferramentas do próprio repositório
  (`checkdocs`), sem dependências externas.

Separados, um `go mod tidy` em um não mexe no outro, e quem estuda as
lições não precisa olhar para as ferramentas. Não há `go.work` na raiz: os
comandos sempre rodam dentro do módulo (`cd lessons`). A pasta `src/`
guarda os primeiros códigos do repositório, cada um com seu próprio
`go.mod` ou nenhum; ela não é compilada nem testada pelo `Makefile`.

## Uma lição por dentro

```mermaid
flowchart LR
    readme["README.md<br/>(pt-BR)"] -.->|"explica"| code["main.go<br/>(código e comentários em en-US)"]
    test["main_test.go"] -->|"testa"| code
    code -->|"importa"| std["biblioteca padrão"]
    code -->|"importa (lições 15, 19-21)"| ext["dependências em lessons/go.mod"]
    td["testdata/ (opcional)"] -.->|"lido pelos testes"| test
```

- Toda lição é um `package main` executável: `go run ./NN_topico`.
- A lógica fica em funções exportadas e testáveis; a `main` só monta as
  peças (nas lições 10 e 14 a 22, ela chama `run(...)`).
- A lição 09 tem subpacotes (`inventory/`, `internal/naming/`) para mostrar
  a organização de pacotes.
- A lição 22 tem um `Dockerfile`, construído a partir de `lessons/`.

## Ferramentas do repositório

| Arquivo | Para quê | Atalho |
|---|---|---|
| [`mise.toml`](../mise.toml) | versões de Go, golangci-lint e Node.js | `make setup` |
| [`Makefile`](../Makefile) | atalhos para testes, lint, build, cobertura... | `make help` |
| [`scripts/check-deps.sh`](../scripts/check-deps.sh) | confere sistema operacional e ferramentas | `make check` |
| [`scripts/run-all.sh`](../scripts/run-all.sh) | executa todas as lições em sequência | `make run-all` |
| [`scripts/render-mermaid.sh`](../scripts/render-mermaid.sh) | renderiza todos os diagramas Mermaid | `make diagrams` |
| [`scripts/pre-commit.sh`](../scripts/pre-commit.sh) | hook de git: `gofmt`, `go vet`, testes curtos, docs | [`CONTRIBUTING.md`](../CONTRIBUTING.md) |
| [`tools/checkdocs`](../tools/checkdocs/main.go) | sumários, âncoras, links relativos e seções das lições | `make docs-check`, `make docs-toc` |
| `lessons/.golangci.yml`, `tools/.golangci.yml` | configuração do golangci-lint v2 | `make lint` |

## Fluxo de validação

```mermaid
flowchart LR
    pc["git commit<br/>(hook opcional)"] --> fast["gofmt + vet + test -short + docs-check"]
    pr["pull request"] --> ci["make ci"]
    ci --> a["fmt-check"] --> b["vet"] --> c["lint"] --> d["test"] --> e["race"] --> f["coverage >= 80%"] --> g["docs-check"]
```

Ainda não há um pipeline de CI configurado (GitHub Actions etc.); `make ci`
é o que um pipeline deveria rodar.
