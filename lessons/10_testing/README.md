<!-- TOC -->

- [Lição 10 - Testes: tabela, subtestes, benchmark e fuzzing](#lição-10---testes-tabela-subtestes-benchmark-e-fuzzing)
  - [Visão geral](#visão-geral)
  - [O que você vai aprender](#o-que-você-vai-aprender)
  - [Analogia](#analogia)
  - [Conceitos](#conceitos)
    - [Testes de tabela e subtestes](#testes-de-tabela-e-subtestes)
    - [`t.Errorf`, `t.Fatalf` e `t.Helper`](#terrorf-tfatalf-e-thelper)
    - [Benchmarks com `b.Loop`](#benchmarks-com-bloop)
    - [Fuzzing](#fuzzing)
    - [A `main` testável](#a-main-testável)
  - [Código](#código)
  - [Executar](#executar)
  - [Testes](#testes)
  - [Exercícios](#exercícios)
  - [Erros comuns](#erros-comuns)
  - [Referências](#referências)

<!-- TOC -->

# Lição 10 - Testes: tabela, subtestes, benchmark e fuzzing

## Visão geral

Go traz um framework de testes na biblioteca padrão
([`testing`](https://pkg.go.dev/testing)) e no comando `go test` - sem
instalar nada. Nesta lição você testa uma função que converte quantidades
de memória no formato do Kubernetes (`512Mi`, `2Gi`) para bytes, usando as
quatro ferramentas que vai repetir no resto do repositório: **testes de
tabela com subtestes**, **benchmarks**, **fuzzing** e **exemplos**.

## O que você vai aprender

- Escrever testes de tabela (*table-driven tests*) com `t.Run`.
- `t.Errorf` x `t.Fatalf`, `t.Helper()` e `t.Parallel()`.
- Rodar só alguns testes com `-run` e medir cobertura com `-cover`.
- Benchmarks com `b.Loop()` (Go 1.24+).
- Fuzzing com `f.Fuzz` (Go 1.18+).
- O padrão `run(args, stdout, stderr) int` que torna a `main` testável.

## Analogia

- **Teste de tabela** = um **checklist de pré-voo**: a mesma inspeção
  repetida para cada item da lista, e cada item tem nome - quando algo
  falha você sabe exatamente qual.
- **Benchmark** = o **cronômetro** no teste de desempenho de um carro: roda
  a mesma volta muitas vezes para ter uma média confiável.
- **Fuzzing** = um **macaco digitando** no teclado: o Go gera entradas
  estranhas a partir das que você deu de exemplo, procurando a combinação
  que faz o código entrar em *panic* ou violar uma regra.
- **Exemplo** = o **manual com foto**: mostra como usar e, ao mesmo tempo,
  o `go test` confere se a foto ainda é verdadeira.

## Conceitos

```mermaid
flowchart LR
    gt["go test ./10_testing"] --> compile["compila main.go + main_test.go<br/>em um binário de teste"]
    compile --> t["Test*<br/>(sempre)"]
    compile --> ex["Example*<br/>(compara a saída com // Output:)"]
    compile --> fz["Fuzz*<br/>(só as sementes do f.Add)"]
    gt2["go test -bench ."] --> b["Benchmark*"]
    gt3["go test -fuzz FuzzParseMemory"] --> fz2["Fuzz* gerando<br/>entradas novas"]
    fz2 -->|"achou uma falha"| corpus["salva a entrada em<br/>testdata/fuzz/FuzzParseMemory/"]
```

### Testes de tabela e subtestes

```go
tests := []struct {
	name    string
	input   string
	want    int64
	wantErr bool
}{
	{name: "mebibytes", input: "512Mi", want: 512 * 1024 * 1024},
	{name: "negative", input: "-1Gi", wantErr: true},
}
for _, tt := range tests {
	t.Run(tt.name, func(t *testing.T) { /* ... */ })
}
```

Cada `t.Run` cria um subteste com nome próprio, que pode ser rodado sozinho:
`go test -run 'TestParseMemory/gibibytes'`
([blog: Using Subtests and Sub-benchmarks](https://go.dev/blog/subtests),
[wiki: TableDrivenTests](https://go.dev/wiki/TableDrivenTests)).

### `t.Errorf`, `t.Fatalf` e `t.Helper`

| Função | Efeito |
|---|---|
| `t.Errorf` | registra a falha e **continua** o teste |
| `t.Fatalf` | registra a falha e **para** o teste atual (use quando não faz sentido continuar) |
| `t.Helper()` | numa função auxiliar, faz a falha apontar a linha de **quem chamou** |
| `t.Parallel()` | permite que o subteste rode em paralelo com outros |
| `t.TempDir()`, `t.Context()`, `t.Setenv()` | diretório temporário, contexto cancelado no fim do teste e variável de ambiente restaurada no fim |

### Benchmarks com `b.Loop`

```go
func BenchmarkParseMemory(b *testing.B) {
	for b.Loop() {
		ParseMemory("512Mi")
	}
}
```

`b.Loop()` (Go 1.24+) repete o corpo quantas vezes for preciso para uma
medida estável ([`testing.B.Loop`](https://pkg.go.dev/testing#B.Loop)).
Neste computador (Intel i7-13650HX) o resultado foi da ordem de 17 ns por
chamada e 0 alocações - o seu número vai ser outro.

### Fuzzing

Sem `-fuzz`, o `go test` roda só as sementes (`f.Add`). Com
`-fuzz FuzzParseMemory`, o Go gera entradas novas até o tempo acabar
(`-fuzztime 10s`). O corpo do fuzz verifica **propriedades** que valem para
qualquer entrada: "nunca devolve tamanho negativo" e "um número puro volta
igual". Se achar uma falha, salva a entrada em `testdata/fuzz/` e ela vira
um teste permanente ([tutorial: Getting started with fuzzing](https://go.dev/doc/tutorial/fuzz)).

### A `main` testável

```go
func main() { os.Exit(run(os.Args[1:], os.Stdout, os.Stderr)) }

func run(args []string, stdout, stderr io.Writer) int { /* ... */ }
```

`run` recebe os argumentos e escreve em um `io.Writer` (lição 07). No teste,
um `bytes.Buffer` captura a saída e o código de saída é só um `int`. Esse
padrão se repete nas lições 14 a 22.

## Código

- [`main.go`](main.go) - `ParseMemory` (sufixos binários `Ki`/`Mi`/`Gi` e
  decimais `k`/`M`/`G`, conforme a
  [documentação de quantidades do Kubernetes](https://kubernetes.io/docs/reference/kubernetes-api/common-definitions/quantity/))
  e a `main` testável.
- [`main_test.go`](main_test.go) - tabela com 15 casos, helper, benchmark,
  fuzz, exemplo e teste da `run`.

## Executar

```bash
cd lessons
go run ./10_testing 512Mi 2Gi 1.5G
# 512Mi = 536870912 bytes
# 2Gi = 2147483648 bytes
# error: invalid quantity: "1.5G"
```

## Testes

```bash
cd lessons
go test -v ./10_testing                               # tudo, com nomes
go test -run 'TestParseMemory/gibibytes' -v ./10_testing
go test -cover ./10_testing                           # coverage: 95.2% of statements
go test -run '^$' -bench . -benchmem ./10_testing     # só benchmarks
go test -run '^$' -fuzz FuzzParseMemory -fuzztime 10s ./10_testing
```

Atalhos na raiz: `make test-lesson LESSON=10`, `make bench LESSON=10`,
`make fuzz LESSON=10 FUZZTIME=30s`, `make coverage`. Detalhes em
[`docs/TESTING.md`](../../docs/TESTING.md).

## Exercícios

1. Adicione o sufixo `Ti` (tebibytes) e os casos de teste. O teste de
   overflow ainda passa?
2. Escreva `FormatMemory(bytes int64) string` (o inverso: `536870912` →
   `512Mi`) e um fuzz que verifique `ParseMemory(FormatMemory(n)) == n`.
3. Quebre `ParseMemory` de propósito (aceite números negativos) e veja o
   fuzz e a tabela falharem.

## Erros comuns

| Sintoma | Causa | Correção |
|---|---|---|
| `testing: warning: no tests to run` (com `-v`) ou `[no tests to run]` | o padrão do `-run` não casou com nenhum nome | confira o nome (é uma expressão regular) |
| benchmark não aparece | faltou `-bench .` (ou o `-run` filtrou) | `go test -run '^$' -bench .` |
| `testing: will not fuzz, -fuzz matches more than one fuzz test` | o padrão casou com mais de um `Fuzz*` | use o nome exato: `-fuzz '^FuzzParseMemory$'` |
| subteste paralelo usa o valor errado de `tt` | Go anterior a 1.22 compartilhava a variável do laço | desde o Go 1.22 cada iteração tem a sua; este repositório usa 1.27 |

## Referências

- [Pacote `testing`](https://pkg.go.dev/testing)
- [Tutorial: Add a test](https://go.dev/doc/tutorial/add-a-test)
- [Tutorial: Getting started with fuzzing](https://go.dev/doc/tutorial/fuzz) e [Go Fuzzing](https://go.dev/doc/security/fuzz/)
- [Blog: Using Subtests and Sub-benchmarks](https://go.dev/blog/subtests)
- [Go Wiki: TableDrivenTests](https://go.dev/wiki/TableDrivenTests)
- [`testing.B.Loop`](https://pkg.go.dev/testing#B.Loop)
- [Kubernetes: Quantity](https://kubernetes.io/docs/reference/kubernetes-api/common-definitions/quantity/)
