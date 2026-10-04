<!-- TOC -->

- [Lição 03 - Controle de fluxo](#lição-03---controle-de-fluxo)
  - [Visão geral](#visão-geral)
  - [O que você vai aprender](#o-que-você-vai-aprender)
  - [Analogia](#analogia)
  - [Conceitos](#conceitos)
    - [As formas do `for`](#as-formas-do-for)
    - [`if` com declaração curta](#if-com-declaração-curta)
  - [Código](#código)
  - [Executar](#executar)
  - [Testes](#testes)
  - [Exercícios](#exercícios)
  - [Erros comuns](#erros-comuns)
  - [Referências](#referências)

<!-- TOC -->

# Lição 03 - Controle de fluxo

## Visão geral

Programas tomam decisões e repetem tarefas. Em Go isso é feito com poucas
construções: `if`, `switch` e **um único laço**, o `for` - que também faz o
papel de `while` e de "laço infinito" de outras linguagens. Menos formas de
escrever a mesma coisa significa código mais fácil de ler por qualquer
pessoa do time.

## O que você vai aprender

- `if` / `else`, incluindo o `if` com declaração curta (`if v := f(); v > 0`).
- `switch` com expressão e `switch` sem expressão (substitui cadeias de `if/else if`).
- As quatro formas do `for`: clássico, só condição ("while"), infinito e `range`.
- `range` sobre slices e sobre inteiros (`for i := range n`, Go 1.22+).
- `break`, `continue` e retorno antecipado.

## Analogia

Controle de fluxo é o **runbook** de um plantão (on-call):

- `if` - "**se** o disco passar de 90%, abra um incidente".
- `switch` - a **tabela de severidade**: o valor cai em exatamente uma
  linha (`critical`, `warning`, `ok`). Diferente de C/Java, em Go a
  execução **não "escorrega"** para a linha de baixo: cada `case` termina
  sozinho.
- `for` com condição - "**enquanto** o serviço não estiver pronto, consulte
  o health check de novo" (até um limite de tentativas!).
- `range` - "**para cada** servidor do inventário, verifique o status".
- `continue` - "este servidor está ok, pule para o próximo"; `return`
  antecipado - "achei o problema, pare de procurar".

## Conceitos

```mermaid
flowchart TD
    start(["uso do disco (%)"]) --> inv{"menor que 0<br/>ou maior que 100?"}
    inv -->|"sim"| r1["invalid"]
    inv -->|"não"| crit{">= 90?"}
    crit -->|"sim"| r2["critical"]
    crit -->|"não"| warnq{">= 75?"}
    warnq -->|"sim"| r3["warning"]
    warnq -->|"não"| r4["ok"]
```

O diagrama é exatamente a função `Classify` de [`main.go`](main.go): um
`switch` sem expressão, avaliado de cima para baixo; o primeiro `case`
verdadeiro vence.

### As formas do `for`

| Forma | Código | Equivale a |
|---|---|---|
| Clássico | `for i := 1; i <= n; i++ { }` | `for` de C/Java |
| Só condição | `for polls < maxPolls { }` | `while` |
| Infinito | `for { }` (sai com `break` ou `return`) | `while (true)` |
| `range` em slice | `for i, v := range slice { }` | "for each" |
| `range` em inteiro | `for i := range 3 { }` (i = 0, 1, 2) | Go 1.22+ |

Fonte: [especificação - For statements](https://go.dev/ref/spec#For_statements).

### `if` com declaração curta

```go
if status := Classify(usage); status != "ok" {
	fmt.Println(status)
} // status não existe mais aqui fora
```

A variável vive só dentro do `if`/`else`. Isso evita "vazar" variáveis
temporárias e é muito usado com erros: `if err := f(); err != nil { ... }`.

## Código

- [`main.go`](main.go) - `Classify` (switch sem expressão), `DefaultPort`
  (switch com vários valores por `case`), `SumUpTo` (for clássico),
  `Retries` (range sobre inteiro), `FirstFailed` (range, `continue`,
  retorno antecipado) e `WaitUntil` (for como "while", o padrão de
  *polling* com limite).
- [`main_test.go`](main_test.go) - um teste por função, com os valores de
  borda (74/75, 89/90...).

## Executar

```bash
cd lessons
go run ./03_control_flow
```

```text
disk  10% -> fine
disk  80% -> warning
disk  95% -> critical
disk 150% -> invalid
https port: 443
sum 1..10: 55
attempts: [1 2 3]
first failed: 2
ready after 3 polls: true
```

## Testes

```bash
cd lessons
go test -v -run 'TestClassify|TestWaitUntil' ./03_control_flow
```

`-run` recebe uma expressão regular com os nomes dos testes que você quer
rodar - útil quando um pacote tem muitos testes.

## Exercícios

1. Mude `WaitUntil` para esperar um intervalo entre as tentativas
   (`time.Sleep`) e retornar quanto tempo levou. Como testar isso sem deixar
   o teste lento? (Dica: receba o intervalo como parâmetro e use
   `time.Millisecond` no teste.)
2. Escreva `Backoff(attempts int) []int` que retorne `[1 2 4 8 ...]`
   segundos (backoff exponencial), usando `for i := range attempts`.
3. Adicione `"mysql": 3306` e `"redis": 6379` a `DefaultPort` e aos testes.

## Erros comuns

| Mensagem ou sintoma | Causa | Correção |
|---|---|---|
| `non-boolean condition in if statement` | `if x {` com `x` inteiro | Go não converte número em bool: `if x != 0 {` |
| `missing return` | a função pode terminar sem `return` | garanta um `return` em todos os caminhos (por exemplo, depois do `switch`) |
| laço que nunca termina | `for` só com condição que nunca fica falsa | sempre limite tentativas (`maxPolls`) em laços de polling |
| `case` "não executa o próximo" | esperava *fallthrough* como em C | em Go cada `case` termina sozinho; liste valores: `case "a", "b":` |

## Referências

- [A Tour of Go - Flow control](https://go.dev/tour/flowcontrol/1)
- [Especificação: For statements](https://go.dev/ref/spec#For_statements)
- [Especificação: Switch statements](https://go.dev/ref/spec#Switch_statements)
- [Especificação: If statements](https://go.dev/ref/spec#If_statements)
- [Go 1.22 release notes - range over integers](https://go.dev/doc/go1.22#language)
