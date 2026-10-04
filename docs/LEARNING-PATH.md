<!-- TOC -->

- [Trilha de aprendizado](#trilha-de-aprendizado)
  - [Como usar esta trilha](#como-usar-esta-trilha)
  - [As fases](#as-fases)
    - [Fase 1 - Fundamentos](#fase-1---fundamentos)
    - [Fase 2 - Organização e qualidade](#fase-2---organização-e-qualidade)
    - [Fase 3 - Concorrência](#fase-3---concorrência)
    - [Fase 4 - Go no dia a dia de DevOps/Cloud](#fase-4---go-no-dia-a-dia-de-devopscloud)
  - [Depois da trilha](#depois-da-trilha)

<!-- TOC -->

# Trilha de aprendizado

## Como usar esta trilha

As 22 lições ficam em [`lessons/`](../lessons/), uma pasta por lição
(`NN_topico/`), e devem ser feitas **em ordem**: cada uma usa o que as
anteriores ensinaram. Todas têm o mesmo formato:

| Arquivo | Conteúdo |
|---|---|
| `README.md` | visão geral, o que você vai aprender, **analogia**, conceitos com **diagrama**, como executar e testar, exercícios, erros comuns e referências oficiais |
| `main.go` | o código, comentado em inglês, com as fontes oficiais no topo |
| `main_test.go` | os testes - leia junto com o código: eles mostram o comportamento esperado |

O ciclo de cada lição:

```mermaid
flowchart LR
    r["1. ler o README<br/>(analogia + diagrama)"] --> c["2. ler main.go<br/>e main_test.go"]
    c --> run["3. go run ./NN_topico"]
    run --> t["4. go test -v ./NN_topico"]
    t --> e["5. exercícios<br/>(mude o código, quebre um teste)"]
    e --> n(["próxima lição"])
```

Todos os comandos rodam a partir da pasta `lessons/` (onde está o
`go.mod`). Os atalhos equivalentes do `Makefile` rodam a partir da raiz -
veja [`REQUIREMENTS.md`, seção 5](../REQUIREMENTS.md#5-atalhos-do-makefile).

## As fases

```mermaid
flowchart TB
    f1["Fase 1 - Fundamentos<br/>01 a 08"] --> f2["Fase 2 - Organização e qualidade<br/>09 a 11"]
    f2 --> f3["Fase 3 - Concorrência<br/>12 e 13"]
    f3 --> f4["Fase 4 - Go no dia a dia de DevOps/Cloud<br/>14 a 22"]
```

### Fase 1 - Fundamentos

| # | Lição | Você vai aprender |
|---|---|---|
| 01 | [Olá, mundo](../lessons/01_hello_world/README.md) | `package main`, `go run`, `go build`, o primeiro teste |
| 02 | [Variáveis, constantes e tipos](../lessons/02_variables_types/README.md) | tipos básicos, valor zero, `iota`, conversões, `strconv` |
| 03 | [Controle de fluxo](../lessons/03_control_flow/README.md) | `if`, `switch`, as formas do `for`, `range` sobre inteiros |
| 04 | [Funções, closures e defer](../lessons/04_functions/README.md) | múltiplos retornos, variádicas, closures, `defer` |
| 05 | [Arrays, slices e maps](../lessons/05_collections/README.md) | como slices compartilham memória, `append`, maps, pacotes `slices`/`maps` |
| 06 | [Structs, métodos e ponteiros](../lessons/06_structs_methods/README.md) | receptor por valor x ponteiro, construtores, embedding |
| 07 | [Interfaces](../lessons/07_interfaces/README.md) | satisfação implícita, fakes para testes, type switch |
| 08 | [Tratamento de erros](../lessons/08_errors/README.md) | `%w`, `errors.Is`/`As`/`Join`, `panic`/`recover` |

### Fase 2 - Organização e qualidade

| # | Lição | Você vai aprender |
|---|---|---|
| 09 | [Pacotes e módulos](../lessons/09_packages_modules/README.md) | `go.mod`, exportado x não exportado, `internal/`, dependências |
| 10 | [Testes](../lessons/10_testing/README.md) | testes de tabela, subtestes, benchmark, fuzzing, `main` testável |
| 11 | [Generics](../lessons/11_generics/README.md) | parâmetros de tipo, restrições, métodos genéricos (Go 1.27) |

### Fase 3 - Concorrência

| # | Lição | Você vai aprender |
|---|---|---|
| 12 | [Goroutines e channels](../lessons/12_goroutines_channels/README.md) | `WaitGroup.Go`, channels, `select`, pipeline, worker pool, `-race` |
| 13 | [Sincronização e context](../lessons/13_sync_context/README.md) | `Mutex`, `atomic`, `Once`, cancelamento e timeout com `context` |

### Fase 4 - Go no dia a dia de DevOps/Cloud

Visão geral e receitas desta fase: [`DEVOPS-CLOUD.md`](DEVOPS-CLOUD.md).

| # | Lição | Você vai aprender |
|---|---|---|
| 14 | [Ferramenta de linha de comando](../lessons/14_cli_tool/README.md) | `flag`, flag > env > padrão, stdout x stderr, códigos de saída |
| 15 | [Arquivos, YAML e JSON](../lessons/15_files_config/README.md) | struct tags, YAML, gravação atômica, `WalkDir` |
| 16 | [Servidor e cliente HTTP](../lessons/16_http_server_client/README.md) | liveness/readiness, JSON, desligamento gracioso, cliente com timeout |
| 17 | [Executando comandos do sistema](../lessons/17_exec_commands/README.md) | `os/exec` com timeout, código de saída, sem shell injection |
| 18 | [Logs estruturados com slog](../lessons/18_structured_logging/README.md) | JSON/texto, níveis, atributos, configuração por ambiente |
| 19 | [Verificador de saúde concorrente](../lessons/19_concurrent_health_checker/README.md) | `errgroup.SetLimit`, tabela com `tabwriter`, uso em pipelines |
| 20 | [Exporter para o Prometheus](../lessons/20_prometheus_exporter/README.md) | `prometheus.Collector`, nomes de métricas, `testutil` |
| 21 | [AWS SDK for Go v2 (S3)](../lessons/21_aws_sdk_s3/README.md) | credenciais, paginação, emulador local (floci), fakes |
| 22 | [Build, cross-compilação e containers](../lessons/22_build_distribute/README.md) | `-ldflags -X`, `GOOS`/`GOARCH`, Dockerfile multi-stage, distroless |

## Depois da trilha

- [A Tour of Go](https://go.dev/tour/) - para revisar a linguagem de forma interativa.
- [Effective Go](https://go.dev/doc/effective_go) e [Go Code Review Comments](https://go.dev/wiki/CodeReviewComments) - o estilo idiomático.
- [Go by Example](https://gobyexample.com/) - exemplos curtos por tema (site da comunidade).
- Os exercícios de cada lição e os desafios da seção [Desafios](../README.md#desafios) do README.
- O material legado em [`src/`](../src/) - os primeiros códigos deste repositório, mantidos como estavam.
