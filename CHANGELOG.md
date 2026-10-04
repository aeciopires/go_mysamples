<!-- TOC -->

- [Changelog](#changelog)
  - [\[0.4.0\] - 2026-10-04](#040---2026-10-04)
    - [Added](#added)
    - [Changed](#changed)
    - [Removed](#removed)
  - [\[0.3.5\] - 2024-12-20](#035---2024-12-20)
    - [Added](#added-1)
  - [\[0.3.4\] - 2024-12-18](#034---2024-12-18)
    - [Added](#added-2)
  - [\[0.3.0\] a \[0.3.3\] - 2024-06-14 e 2024-06-15](#030-a-033---2024-06-14-e-2024-06-15)
    - [Added](#added-3)
  - [\[0.2.0\] - 2022-12-09](#020---2022-12-09)
    - [Added](#added-4)
  - [\[0.1.0\] - 2021-04-05](#010---2021-04-05)
    - [Added](#added-5)

<!-- TOC -->

# Changelog

Todas as mudanças relevantes deste projeto são documentadas neste arquivo.
O formato segue, de forma flexível, o [Keep a Changelog](https://keepachangelog.com/pt-BR/1.1.0/),
e as versões seguem o [Versionamento Semântico](https://semver.org/lang/pt-BR/).

## [0.4.0] - 2026-10-04

### Added

- **Trilha de aprendizado de Go para iniciantes, em pt-BR**, em
  [`lessons/`](lessons/) (módulo `github.com/aeciopires/go_mysamples/lessons`,
  Go 1.27): 22 lições, cada uma com `README.md` (visão geral, analogia,
  conceitos com diagrama Mermaid, como executar e testar, exercícios, erros
  comuns reproduzidos com Go 1.27.1 e referências oficiais), `main.go` e
  `main_test.go` (código e comentários em en-US):
  - Fundamentos: 01 olá mundo, 02 variáveis e tipos, 03 controle de fluxo,
    04 funções, 05 slices e maps, 06 structs e ponteiros, 07 interfaces,
    08 erros.
  - Organização e qualidade: 09 pacotes e módulos, 10 testes (tabela,
    benchmark com `b.Loop`, fuzzing), 11 generics (inclui métodos
    genéricos do Go 1.27).
  - Concorrência: 12 goroutines e channels, 13 `sync` e `context`.
  - **Go no dia a dia de DevOps/Cloud**: 14 CLI, 15 arquivos/YAML/JSON,
    16 servidor e cliente HTTP, 17 `os/exec`, 18 `log/slog`, 19 verificador
    de saúde concorrente, 20 exporter Prometheus, 21 AWS SDK for Go v2 com
    o emulador floci, 22 build, cross-compilação e Dockerfile multi-stage
    com distroless.
- Testes para todo o código novo: testes de tabela, `Example_main` com a
  saída de cada programa, benchmarks, fuzzing, `httptest`, fakes para o S3
  e `testutil` do Prometheus. Cobertura total das lições: ~96% (mínimo
  exigido: 80%). Nenhum teste precisa de rede, Docker ou credenciais.
- Dependências externas (versões mais recentes em outubro de 2026):
  `go.yaml.in/yaml/v3` v3.0.5, `golang.org/x/sync` v0.23.0,
  `github.com/prometheus/client_golang` v1.24.1,
  `github.com/aws/aws-sdk-go-v2/config` v1.33.6 e `service/s3` v1.114.0.
- [`tools/checkdocs`](tools/checkdocs/main.go) (módulo Go separado):
  valida sumários `<!-- TOC -->`, âncoras, links relativos e a ordem das
  seções dos READMEs das lições; `-fix-toc` regenera os sumários.
- [`mise.toml`](mise.toml) (Go 1.27, golangci-lint 2.14, Node.js 26) e
  configuração do golangci-lint v2 (`lessons/.golangci.yml`,
  `tools/.golangci.yml`).
- [`Makefile`](Makefile) com atalhos: `check`, `setup`, `run`, `run-all`,
  `test`, `test-short`, `test-lesson`, `race`, `coverage`, `bench`, `fuzz`,
  `fmt`, `fmt-check`, `vet`, `lint`, `vulncheck`, `build`, `cross`,
  `docker-build`, `docker-run`, `docs-check`, `docs-toc`, `diagrams`,
  `ci`, `clean`.
- Scripts: [`scripts/check-deps.sh`](scripts/check-deps.sh) (sistema e
  ferramentas), [`scripts/run-all.sh`](scripts/run-all.sh) e
  [`scripts/render-mermaid.sh`](scripts/render-mermaid.sh).
- Documentação: [`docs/LEARNING-PATH.md`](docs/LEARNING-PATH.md),
  [`docs/DEVOPS-CLOUD.md`](docs/DEVOPS-CLOUD.md),
  [`docs/TESTING.md`](docs/TESTING.md),
  [`docs/ARCHITECTURE.md`](docs/ARCHITECTURE.md),
  [`docs/TROUBLESHOOTING.md`](docs/TROUBLESHOOTING.md),
  [`docs/GLOSSARY.md`](docs/GLOSSARY.md), [`CLAUDE.md`](CLAUDE.md) (regras
  para quem mantém o repositório) e este `CHANGELOG.md`.
- Ilustrações oficiais do Go gopher em [`docs/images/`](docs/images/)
  (Renée French, licença CC BY 4.0).

### Changed

- [`README.md`](README.md), [`REQUIREMENTS.md`](REQUIREMENTS.md) e
  [`CONTRIBUTING.md`](CONTRIBUTING.md) reescritos em pt-BR. Sistemas
  suportados: Ubuntu 22.04/24.04/26.04 (amd64), macOS 13+ (arm64 e amd64)
  e Windows via WSL2. A instalação do Go passa a ser feita pelo `mise`
  (Go 1.27 em vez de 1.23.4).
- [`scripts/pre-commit.sh`](scripts/pre-commit.sh): formata `lessons/` e
  `tools/`, roda `go vet`, os testes curtos e o `docs-check`. A pasta
  legada `src/` não é mais reformatada pelo hook.
- `.gitignore`: binários em `bin/`, relatórios de cobertura e diagramas
  renderizados.

### Removed

- A recomendação de `go env -w GO111MODULE=off` do antigo
  `REQUIREMENTS.md`: todo o código novo usa módulos.

## [0.3.5] - 2024-12-20

### Added

- Novos desafios em `src/challenges/`.

## [0.3.4] - 2024-12-18

### Added

- Novos exercícios em `src/`.

## [0.3.0] a [0.3.3] - 2024-06-14 e 2024-06-15

### Added

- `src/generateIndexFiles/` e ajustes no `REQUIREMENTS.md`.

## [0.2.0] - 2022-12-09

### Added

- Novos exercícios em `src/`.

## [0.1.0] - 2021-04-05

### Added

- Primeiros códigos em Go (`src/`), exemplos de cliente/servidor com
  parâmetros (`src/params/`).
