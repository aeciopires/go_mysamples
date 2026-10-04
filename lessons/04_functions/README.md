<!-- TOC -->

- [Lição 04 - Funções, closures e defer](#lição-04---funções-closures-e-defer)
  - [Visão geral](#visão-geral)
  - [O que você vai aprender](#o-que-você-vai-aprender)
  - [Analogia](#analogia)
  - [Conceitos](#conceitos)
    - [Múltiplos retornos](#múltiplos-retornos)
    - [Funções variádicas](#funções-variádicas)
    - [Funções como valores e closures](#funções-como-valores-e-closures)
    - [`defer`](#defer)
  - [Código](#código)
  - [Executar](#executar)
  - [Testes](#testes)
  - [Exercícios](#exercícios)
  - [Erros comuns](#erros-comuns)
  - [Referências](#referências)

<!-- TOC -->

# Lição 04 - Funções, closures e defer

## Visão geral

Funções são o bloco básico de organização em Go. Três características
deixam Go diferente de muitas linguagens: funções podem **retornar vários
valores** (é assim que erros são devolvidos), funções são **valores**
(podem ser passadas como parâmetro e guardadas em variáveis) e o `defer`
garante que uma limpeza aconteça ao sair da função - como fechar um
arquivo ou uma conexão.

## O que você vai aprender

- Declarar funções com parâmetros e **múltiplos retornos** (inclusive nomeados).
- O identificador vazio `_` para descartar retornos.
- Funções **variádicas** (`...int`) e como "espalhar" um slice (`valores...`).
- Funções como valores, funções anônimas e **closures**.
- `defer` e a ordem LIFO (último a entrar, primeiro a sair).

## Analogia

- **Função** = uma **máquina de venda automática**: você coloca entradas
  (parâmetros), aperta o botão e recebe saídas. Em Go a máquina pode
  devolver **o produto e um recibo** ao mesmo tempo (`valor, err`).
- **Closure** = um **crachá com memória**: a função "lembra" das variáveis
  do lugar onde foi criada. Cada `Counter()` gera um crachá novo, com a sua
  própria contagem.
- **`defer`** = a **pilha de pratos** do restaurante: o último prato
  colocado é o primeiro a ser lavado. Ou ainda: a placa "**apague a luz ao
  sair**" - você escreve a instrução logo na entrada (perto de onde acendeu)
  e ela é executada quando você sai, aconteça o que acontecer.

## Conceitos

```mermaid
sequenceDiagram
    participant C as "função chamadora"
    participant F as "função com defer"
    C->>F: chama
    F->>F: record("open connection")
    F->>F: defer record("close connection")
    F->>F: defer record("flush buffer")
    F->>F: record("send data")
    Note over F: a função retorna:<br/>defers rodam em ordem inversa
    F->>F: record("flush buffer")
    F->>F: record("close connection")
    F-->>C: retorno
```

O diagrama reproduz a função `Steps` de [`main.go`](main.go); o teste
`TestStepsDeferOrder` confirma a ordem.

### Múltiplos retornos

```go
func SplitHostPort(address string) (host, port string, ok bool)
host, port, ok := SplitHostPort("db.internal:5432")
_, _, ok = SplitHostPort("no-port") // _ descarta o que não interessa
```

O par `(resultado, error)` ou `(resultado, ok bool)` é o idioma mais comum
de Go ([Effective Go - Multiple return values](https://go.dev/doc/effective_go#multiple-returns)).

### Funções variádicas

`func Sum(values ...int) int` recebe zero ou mais `int`, que chegam como um
slice `[]int`. Para passar um slice existente, "espalhe" com `...`:
`Sum(replicas...)`.

### Funções como valores e closures

`Apply(names, strings.ToUpper)` passa uma função como parâmetro. Uma
**closure** é uma função anônima que captura variáveis de fora:

```go
func Counter() func() int {
	count := 0
	return func() int { count++; return count }
}
```

### `defer`

Os argumentos de um `defer` são avaliados na hora do `defer`, mas a chamada
só acontece quando a função retorna - mesmo se ela retornar mais cedo ou
entrar em `panic` ([blog: Defer, Panic, and Recover](https://go.dev/blog/defer-panic-and-recover)).
O uso clássico: `f, err := os.Open(p)` seguido de `defer f.Close()`.

## Código

- [`main.go`](main.go) - `SplitHostPort` (vários retornos, usa
  `strings.Cut`), `Sum` (variádica), `Apply` (função como parâmetro),
  `Counter` (closure) e `Steps` (ordem do `defer`).
- [`main_test.go`](main_test.go) - inclusive `TestCounterIsIndependent`,
  que prova que cada closure tem seu próprio estado.

## Executar

```bash
cd lessons
go run ./04_functions
```

```text
db.internal 5432 true
valid: false
sum: 0 6
sum of slice: 10
[WEB API]
[web-svc api-svc]
counter: 3
open connection -> send data -> flush buffer -> close connection
```

## Testes

```bash
cd lessons
go test -v ./04_functions
```

## Exercícios

1. Escreva `Retry(attempts int, fn func() error) error`, que chame `fn` até
   ela retornar `nil` ou acabar as tentativas. Teste com uma closure que
   falha nas duas primeiras chamadas.
2. Crie `Timer(name string) func()` para usar como
   `defer Timer("deploy")()`: a função retornada imprime quanto tempo passou.
   Por que são necessários os **dois** pares de parênteses?
3. Faça `Max(values ...int) (int, bool)` que retorne `false` quando nenhum
   valor for passado.

## Erros comuns

| Mensagem ou sintoma | Causa | Correção |
|---|---|---|
| `assignment mismatch: 1 variable but f returns 2 values` | a função retorna dois valores e você recebeu um | receba ambos (`v, err := f()`) ou descarte com `_` |
| `missing return` | algum caminho termina sem `return` | retorne em todos os caminhos |
| `defer` dentro de um laço longo | os `defer` só rodam no fim da **função**, não de cada volta | extraia o corpo do laço para uma função |
| closure em goroutine lendo variável "errada" | em Go anterior a 1.22 a variável do `for` era compartilhada | desde o Go 1.22 cada iteração tem sua própria variável ([Go 1.22](https://go.dev/doc/go1.22#language)) |

## Referências

- [A Tour of Go - Functions](https://go.dev/tour/basics/4) e [Function closures](https://go.dev/tour/moretypes/25)
- [Effective Go - Functions](https://go.dev/doc/effective_go#functions)
- [Especificação: Defer statements](https://go.dev/ref/spec#Defer_statements)
- [Blog: Defer, Panic, and Recover](https://go.dev/blog/defer-panic-and-recover)
- [Pacote `strings`](https://pkg.go.dev/strings) (`Cut`, `ToUpper`, `Join`)
