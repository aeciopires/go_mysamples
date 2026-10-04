<!-- TOC -->

- [Lição 07 - Interfaces](#lição-07---interfaces)
  - [Visão geral](#visão-geral)
  - [O que você vai aprender](#o-que-você-vai-aprender)
  - [Analogia](#analogia)
  - [Conceitos](#conceitos)
    - [Satisfação implícita](#satisfação-implícita)
    - [Interfaces pequenas](#interfaces-pequenas)
    - [`any`, type switch e type assertion](#any-type-switch-e-type-assertion)
  - [Código](#código)
  - [Executar](#executar)
  - [Testes](#testes)
  - [Exercícios](#exercícios)
  - [Erros comuns](#erros-comuns)
  - [Referências](#referências)

<!-- TOC -->

# Lição 07 - Interfaces

## Visão geral

Uma **interface** descreve um comportamento: "qualquer coisa que tenha o
método `Notify(string) error`". Em Go um tipo satisfaz uma interface
**automaticamente**, só por ter os métodos - não existe a palavra
`implements`. Essa é a ferramenta mais importante para escrever código
**desacoplado e testável**: nas lições de DevOps você vai trocar o Slack, a
AWS ou o sistema de arquivos por *fakes* nos testes graças a interfaces.

## O que você vai aprender

- Declarar uma interface e satisfazê-la implicitamente.
- Escrever funções que dependem de interfaces, não de tipos concretos.
- Criar um *fake* (dublê de teste) para uma interface.
- A interface vazia `any` e o *type switch*.
- *Type assertion* com "comma ok" para recuperar o tipo concreto.
- `fmt.Stringer`, a interface que controla como `fmt` imprime um valor.

## Analogia

Uma interface é uma **tomada elétrica padrão**:

- A tomada (interface `Notifier`) só define o **formato do encaixe**
  (`Notify(message string) error`).
- Qualquer aparelho com o plugue certo funciona: Slack, e-mail, PagerDuty,
  ou um **aparelho de teste** que só registra o que recebeu (o
  `fakeNotifier` dos testes).
- Quem instala a tomada (a função `Broadcast`) **não precisa conhecer** os
  aparelhos que vão ser ligados nela.
- Em Go o aparelho não precisa de um selo "compatível com a tomada X": se o
  plugue encaixa, funciona (satisfação implícita).

## Conceitos

```mermaid
flowchart LR
    b["Broadcast(notifiers []Notifier, msg)"] --> i{{"interface Notifier<br/>Notify(message string) error"}}
    i -.->|"satisfeita por"| s["*SlackNotifier"]
    i -.->|"satisfeita por"| e["*EmailNotifier"]
    i -.->|"satisfeita por (nos testes)"| f["*fakeNotifier"]
```

`Broadcast` só conhece a interface. Por isso o teste `TestBroadcast` usa
um `fakeNotifier` que pode simular falhas sem enviar nada para lugar
nenhum.

### Satisfação implícita

> "A Go type implements an interface by implementing the methods of that
> interface, nothing more." - [Go FAQ](https://go.dev/doc/faq#implements_interface)

Para garantir em tempo de compilação que um tipo satisfaz uma interface,
use a linha (presente em [`main_test.go`](main_test.go)):

```go
var _ Notifier = (*SlackNotifier)(nil)
```

### Interfaces pequenas

A biblioteca padrão prefere interfaces de **um ou dois métodos**:
[`io.Reader`](https://pkg.go.dev/io#Reader), [`io.Writer`](https://pkg.go.dev/io#Writer),
[`fmt.Stringer`](https://pkg.go.dev/fmt#Stringer), [`error`](https://go.dev/ref/spec#Errors).
Quanto menor a interface, mais tipos a satisfazem. Você vai usar
`io.Writer` nas lições 14 a 22 para capturar a saída dos programas nos
testes.

### `any`, type switch e type assertion

- `any` (apelido de `interface{}`) aceita qualquer valor.
- *Type switch*: `switch v := value.(type) { case int: ... case string: ... }`.
- *Type assertion*: `slack, ok := n.(*SlackNotifier)` - com o `ok` não há
  *panic* se o tipo for outro.

## Código

- [`main.go`](main.go) - `Notifier`, `SlackNotifier`, `EmailNotifier`,
  `Broadcast`, `Severity` (um `fmt.Stringer`), `Describe` (type switch) e
  `ChannelOf` (type assertion).
- [`main_test.go`](main_test.go) - o `fakeNotifier`, as verificações em
  tempo de compilação e os testes.

## Executar

```bash
cd lessons
go run ./07_interfaces
```

```text
failed: 1
[#alerts: disk usage at 91%] [oncall@example.com: disk usage at 91%]
severity: CRITICAL
int 42
string "pod"
stringer WARNING
other float64
nil
slack channel: alerts
email is slack? false
```

## Testes

```bash
cd lessons
go test -v -run TestBroadcast ./07_interfaces
```

## Exercícios

1. Crie um `WebhookNotifier` com um campo `URL` que só registra a mensagem
   (sem rede ainda - a rede chega na lição 16) e inclua-o no `Broadcast`.
2. Faça `Broadcast` retornar **quais** notificadores falharam usando
   `errors.Join` (lição 08).
3. Implemente `String()` para `*SlackNotifier` e veja o que
   `fmt.Println(slack)` passa a imprimir.

## Erros comuns

| Mensagem ou sintoma | Causa | Correção |
|---|---|---|
| `cannot use S{} (value of struct type S) as N value in variable declaration: S does not implement N (method Notify has pointer receiver)` | o método tem receptor `*S`, mas você passou um `S` | passe o ponteiro: `&S{}` |
| `panic: interface conversion: interface {} is string, not int` | *type assertion* sem `ok` com o tipo errado | use `v, ok := x.(int)` |
| interfaces enormes, difíceis de "fakear" | uma interface com tudo o que o tipo concreto faz | declare a interface **onde ela é usada**, só com os métodos necessários |

## Referências

- [A Tour of Go - Interfaces](https://go.dev/tour/methods/9) até [Stringers](https://go.dev/tour/methods/17)
- [Effective Go - Interfaces](https://go.dev/doc/effective_go#interfaces)
- [Especificação: Type assertions](https://go.dev/ref/spec#Type_assertions) e [Type switches](https://go.dev/ref/spec#Type_switches)
- [Go FAQ - Why doesn't Go have "implements" declarations?](https://go.dev/doc/faq#implements_interface)
- [Pacote `io`](https://pkg.go.dev/io) e [`fmt.Stringer`](https://pkg.go.dev/fmt#Stringer)
