<!-- TOC -->

- [Lição 11 - Generics](#lição-11---generics)
  - [Visão geral](#visão-geral)
  - [O que você vai aprender](#o-que-você-vai-aprender)
  - [Analogia](#analogia)
  - [Conceitos](#conceitos)
    - [Funções genéricas](#funções-genéricas)
    - [Restrições](#restrições)
    - [Métodos genéricos (Go 1.27+)](#métodos-genéricos-go-127)
    - [Quando não usar](#quando-não-usar)
  - [Código](#código)
  - [Executar](#executar)
  - [Testes](#testes)
  - [Exercícios](#exercícios)
  - [Erros comuns](#erros-comuns)
  - [Referências](#referências)

<!-- TOC -->

# Lição 11 - Generics

## Visão geral

Generics (parâmetros de tipo, desde o Go 1.18) permitem escrever **uma**
função ou tipo que funciona com vários tipos, sem perder a checagem do
compilador. Em vez de escrever `MapStrings`, `MapInts`, `MapPorts`... você
escreve `Map[T, U any]` uma vez. O Go 1.27 deu um passo a mais: **métodos
também podem ter seus próprios parâmetros de tipo**.

## O que você vai aprender

- Funções genéricas (`Map`, `Filter`) e inferência de tipos.
- **Restrições** (*constraints*): `any`, `comparable`, `cmp.Ordered`.
- Restrições próprias com união de tipos e o `~` (`~int | ~float64`).
- Tipos genéricos (`Cache[K comparable, V any]`).
- **Métodos genéricos** (Go 1.27+): `Transform[W any]`.
- Quando **não** usar generics.

## Analogia

Generics são como uma **fôrma ajustável de bolo**:

- Sem generics você precisaria de uma fôrma para bolo de chocolate, outra
  para bolo de cenoura... (`SumInts`, `SumFloats`).
- Com generics há **uma fôrma** com uma regulagem: você diz "hoje é
  `float64`" e ela se ajusta - e o compilador confere, antes de ir ao
  forno, que você não colocou sorvete (um tipo sem `+`) dentro.
- A **restrição** é a etiqueta da fôrma: "serve para massas que crescem"
  (`Number`: tipos que suportam `+`), "serve para qualquer coisa que dê
  para comparar" (`comparable`), "serve para qualquer coisa" (`any`).

## Conceitos

```mermaid
flowchart LR
    call["Sum([]Millicores{250, 500})"] --> infer["o compilador infere<br/>T = Millicores"]
    infer --> check{"Millicores satisfaz<br/>Number (~int | ~int64 | ~float64)?"}
    check -->|"sim: o tipo base é int"| ok["compila: total de tipo Millicores"]
    check -->|"não (ex.: string)"| ko["erro de compilação:<br/>string does not satisfy Number"]
```

### Funções genéricas

```go
func Map[T, U any](items []T, f func(T) U) []U
Map(ports, func(p int) string { return fmt.Sprintf(":%d", p) }) // T=int, U=string inferidos
```

### Restrições

| Restrição | Significa | Exemplo nesta lição |
|---|---|---|
| `any` | qualquer tipo | `Map`, `Filter`, valores do `Cache` |
| `comparable` | suporta `==` e `!=` (pode ser chave de map) | chaves do `Cache` |
| `cmp.Ordered` | suporta `<`, `>` (inteiros, floats, strings) | `Max` |
| `interface{ ~int \| ~int64 \| ~float64 }` | união de tipos; `~` inclui tipos nomeados com esse tipo base | `Number`, que aceita `Millicores` |

Fontes: [tutorial de generics](https://go.dev/doc/tutorial/generics),
[pacote `cmp`](https://pkg.go.dev/cmp#Ordered) e
[especificação - Type parameter declarations](https://go.dev/ref/spec#Type_parameter_declarations).

### Métodos genéricos (Go 1.27+)

Antes do Go 1.27 um método só podia usar os parâmetros de tipo do seu tipo
(`K`, `V`). Agora ele pode declarar os seus
([release notes do Go 1.27](https://go.dev/doc/go1.27#language)):

```go
func (c *Cache[K, V]) Transform[W any](f func(V) W) *Cache[K, W]
labels := replicas.Transform(func(n int) string { return fmt.Sprintf("%d pods", n) })
```

> Este recurso é novo. Se você usar uma versão de Go anterior à 1.27, o
> arquivo não compila - por isso o `go.mod` exige 1.27.

### Quando não usar

Comece com código concreto. Use generics quando você estiver
**repetindo a mesma lógica** para tipos diferentes (coleções, algoritmos).
Se o comportamento muda por tipo, uma **interface** (lição 07) costuma ser
a escolha certa ([blog: When To Use Generics](https://go.dev/blog/when-generics)).

## Código

- [`main.go`](main.go) - `Map`, `Filter`, `Max`, `Number` + `Sum`,
  `Millicores`, `Cache` e o método genérico `Transform`.
- [`main_test.go`](main_test.go) - testa cada função com mais de um tipo.

## Executar

```bash
cd lessons
go run ./11_generics
```

```text
[:80 :443 :8080 :9090]
[8080 9090]
9 web
0.75 750
web replicas: 3
api: 2 pods
```

## Testes

```bash
cd lessons
go test -v ./11_generics
```

## Exercícios

1. Escreva `Keys[K comparable, V any](m map[K]V) []K` e compare com
   `maps.Keys` + `slices.Collect` da biblioteca padrão.
2. Escreva `Reduce[T, A any](items []T, initial A, f func(A, T) A) A` e use
   para somar as portas e para concatenar nomes.
3. Tente chamar `Sum([]string{"a"})` e leia o erro do compilador.

## Erros comuns

| Mensagem | Causa | Correção |
|---|---|---|
| `string does not satisfy Number (string missing in ~int \| ~int64 \| ~float64)` | o tipo não está na restrição | use um tipo permitido ou amplie a restrição |
| `invalid operation: a < b (type parameter T cannot use operator <)` | usou `<` com a restrição `any` | use `cmp.Ordered` |
| `in call to Map, cannot infer U` | o compilador não tem informação para deduzir o tipo | informe explicitamente: `Map[int, string](...)` |
| `method must have no type parameters` | versão de Go anterior à 1.27 (mensagem observada no Go 1.26.5) | atualize para 1.27+ (`mise install`) |

## Referências

- [Tutorial: Getting started with generics](https://go.dev/doc/tutorial/generics)
- [Blog: An Introduction To Generics](https://go.dev/blog/intro-generics)
- [Blog: When To Use Generics](https://go.dev/blog/when-generics)
- [Especificação: Type parameter declarations](https://go.dev/ref/spec#Type_parameter_declarations)
- [Pacote `cmp`](https://pkg.go.dev/cmp)
- [Go 1.27 Release Notes](https://go.dev/doc/go1.27)
