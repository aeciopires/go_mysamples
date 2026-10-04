<!-- TOC -->

- [Testes](#testes)
  - [Por que testar desde a primeira lição](#por-que-testar-desde-a-primeira-lição)
  - [Como um teste roda](#como-um-teste-roda)
  - [Comandos](#comandos)
  - [Padrões usados no repositório](#padrões-usados-no-repositório)
  - [Como escrever um teste novo](#como-escrever-um-teste-novo)
  - [Quando um teste depende de tempo](#quando-um-teste-depende-de-tempo)

<!-- TOC -->

# Testes

## Por que testar desde a primeira lição

Todo código deste repositório tem testes, e eles rodam **sem rede, sem
Docker e sem credenciais de nuvem**: `make test` funciona em qualquer
máquina com Go instalado. Os testes também são documentação - quando o
README de uma lição diz "a função faz X", existe um teste provando.

A cobertura total das lições é verificada por `make coverage` e não pode
ficar abaixo de **80%** (hoje está em torno de 96%).

## Como um teste roda

```mermaid
sequenceDiagram
    participant D as "você"
    participant G as "go test ./10_testing"
    participant B as "binário de teste"
    D->>G: go test -v ./10_testing
    G->>B: compila main.go + main_test.go
    B->>B: TestXxx (em ordem, subtestes com t.Run)
    B->>B: ExampleXxx (compara a saída com // Output:)
    B->>B: FuzzXxx (só as sementes, sem -fuzz)
    B-->>G: PASS / FAIL por teste
    G-->>D: ok ou FAIL + mensagens got/want
```

Referência: [pacote `testing`](https://pkg.go.dev/testing) e
`go help test`.

## Comandos

Na pasta `lessons/` (ou `tools/`):

| Comando | O que faz |
|---|---|
| `go test ./...` | todos os pacotes do módulo |
| `go test -v ./10_testing` | um pacote, mostrando cada teste |
| `go test -run 'TestParseMemory/gibibytes' ./10_testing` | só os testes cujo nome casa com a expressão regular |
| `go test -short ./...` | pula testes que chamam `t.Skip` em modo curto (ex.: o build real da lição 22) |
| `go test -race ./...` | com o detector de corridas (precisa de cgo; no Linux, de um compilador C) |
| `go test -cover ./...` | percentual de cobertura por pacote |
| `go test -coverprofile=../coverage.out ./...` e `go tool cover -html=../coverage.out` | relatório linha a linha |
| `go test -run '^$' -bench . -benchmem ./10_testing` | só benchmarks |
| `go test -run '^$' -fuzz '^FuzzParseMemory$' -fuzztime 10s ./10_testing` | fuzzing por 10 segundos |
| `go test -count=1 ./...` | ignora o cache de resultados de testes |

Atalhos na raiz: `make test`, `make test-short`, `make race`,
`make coverage`, `make test-lesson LESSON=10`, `make bench`,
`make fuzz LESSON=10`, `make ci` (tudo o que um pull request precisa
passar).

## Padrões usados no repositório

| Padrão | Onde ver | Por quê |
|---|---|---|
| Teste de tabela + `t.Run` | lições 10, 14 | um caso por linha, cada um com nome |
| `Example_main` com `// Output:` | lições 01 a 09 e 11 a 13 | documenta e verifica a saída do programa inteiro |
| `run(args, stdout, stderr) int` | lições 10, 14 a 22 | testa a `main` (saída e código de saída) sem `os.Exit` |
| Injeção de dependências por função (`getenv`, `ReadBuildInfo`) | lições 14, 18, 22 | o teste não depende do ambiente da máquina |
| Interface pequena + *fake* | lições 07, 21 | testa código de rede/nuvem sem rede |
| `httptest.NewRecorder` / `NewServer` | lições 16, 19, 20 | testa handlers e clientes HTTP localmente |
| `t.TempDir()`, `t.Setenv()`, `t.Context()` | lições 08, 13, 15, 21 | recursos limpos automaticamente no fim do teste |
| `testdata/` | lições 15, 19 | arquivos de exemplo que o `go` ignora no build |
| `testutil.CollectAndCompare` | lição 20 | compara métricas no formato do Prometheus |

## Como escrever um teste novo

1. Crie (ou abra) o `main_test.go` da lição - mesmo pacote (`package main`).
2. Escreva `func TestNome(t *testing.T)` com uma tabela de casos, incluindo
   **bordas** e **entradas inválidas**.
3. Use mensagens no formato `Função(entrada) = obtido, want esperado`.
4. Rode `go test -v -run TestNome ./NN_topico`.
5. **Quebre o código de propósito** e confirme que o teste falha. Um teste
   que nunca falha não testa nada.
6. Rode `make ci` antes de abrir um pull request.

## Quando um teste depende de tempo

Testes com `time.Sleep` e limites de tempo podem falhar em máquinas lentas
ou com `-race`. Neste repositório:

- os testes verificam **propriedades** ("terminou antes de 2 s", "deu
  timeout") em vez de valores exatos;
- as saídas dos `Example_main` não dependem de tempo nem de detalhes do
  runtime (a lição 05 mostra por quê: a capacidade de um slice muda até
  entre um build normal e um build com `-race`).
