<!-- TOC -->

- [Lição 02 - Variáveis, constantes e tipos](#lição-02---variáveis-constantes-e-tipos)
  - [Visão geral](#visão-geral)
  - [O que você vai aprender](#o-que-você-vai-aprender)
  - [Analogia](#analogia)
  - [Conceitos](#conceitos)
    - [Tipos básicos e valor zero](#tipos-básicos-e-valor-zero)
    - [`:=` versus `var`](#-versus-var)
    - [Constantes e `iota`](#constantes-e-iota)
    - [Conversões](#conversões)
  - [Código](#código)
  - [Executar](#executar)
  - [Testes](#testes)
  - [Exercícios](#exercícios)
  - [Erros comuns](#erros-comuns)
  - [Referências](#referências)

<!-- TOC -->

# Lição 02 - Variáveis, constantes e tipos

## Visão geral

Go é uma linguagem de **tipagem estática**: todo valor tem um tipo
conhecido na compilação, e o compilador recusa misturar tipos diferentes
sem uma conversão explícita. Isso parece burocrático no começo, mas evita
uma classe inteira de erros que só apareceriam em produção.

Nesta lição você declara variáveis e constantes, conhece os tipos básicos,
o conceito de **valor zero** e cria um "enum" com `iota` - o mesmo padrão
que vai usar para representar ambientes (`dev`, `stg`, `prd`).

## O que você vai aprender

- As formas de declarar variáveis: `var nome tipo = valor` e `nome := valor`.
- Os tipos básicos: `int`, `float64`, `bool`, `string` (e o verbo `%T` para ver o tipo).
- **Valor zero**: variáveis nunca ficam "indefinidas".
- Constantes com `const` e enumerações com `iota`.
- Conversões explícitas (`float64(x)`) e conversão de texto com `strconv`.
- Como dar comportamento a um tipo próprio com o método `String()`.

## Analogia

Uma variável é uma **caixa etiquetada em um depósito**:

- A **etiqueta** é o nome (`replicas`).
- O **formato da caixa** é o tipo (`int`): uma caixa feita para números
  inteiros não aceita um texto, assim como uma caixa de ovos não guarda
  uma garrafa.
- Uma caixa nova **nunca vem com lixo dentro**: vem vazia de um jeito
  previsível (o valor zero) - `0` para números, `""` para textos, `false`
  para booleanos.
- Uma **constante** é uma placa pregada na parede: escrita uma vez, ninguém
  muda.
- **Converter** (`float64(total)`) é passar o conteúdo para outra caixa, de
  outro formato, de forma consciente - Go nunca faz isso escondido.

## Conceitos

```mermaid
flowchart TB
    decl["declaração"] --> v1["var replicas int<br/>(valor zero: 0)"]
    decl --> v2["var cluster string = 'learning'<br/>(tipo explícito)"]
    decl --> v3["replicas := 3<br/>(tipo inferido: int,<br/>só dentro de funções)"]
    decl --> c1["const MaxReplicas = 10<br/>(valor fixo, conhecido na compilação)"]
    v3 --> conv["float64(replicas)<br/>conversão explícita"]
    txt["'8080' (string)"] -->|"strconv.Atoi"| num["8080 (int) + error"]
```

### Tipos básicos e valor zero

| Tipo | Exemplo | Valor zero |
|---|---|---|
| `int` (e `int8`...`int64`, `uint`...) | `replicas := 3` | `0` |
| `float64` (e `float32`) | `ratio := 0.75` | `0` |
| `bool` | `healthy := true` | `false` |
| `string` | `cluster := "learning"` | `""` (texto vazio) |
| ponteiros, slices, maps, channels, funções, interfaces | - | `nil` |

Fonte: [The zero value](https://go.dev/ref/spec#The_zero_value) na
especificação da linguagem.

### `:=` versus `var`

- `:=` declara **e** atribui, inferindo o tipo. Só funciona **dentro** de
  funções.
- `var` funciona em qualquer lugar (inclusive no nível do pacote) e permite
  declarar sem valor inicial.
- Go **não compila** se você declarar uma variável local e não usá-la.

### Constantes e `iota`

`iota` vale 0 na primeira linha de um bloco `const` e aumenta 1 a cada
linha ([spec: Iota](https://go.dev/ref/spec#Iota)). Com um tipo nomeado
(`type Environment int`) e um método `String()`, você tem um "enum"
legível:

```go
type Environment int

const (
	Dev Environment = iota // 0
	Stg                    // 1
	Prd                    // 2
)
```

Como `Environment` tem o método `String() string`, ele satisfaz a interface
`fmt.Stringer` e o `fmt.Println(Prd)` imprime `prd` em vez de `2`. Você vai
entender interfaces a fundo na [lição 07](../07_interfaces/README.md).

### Conversões

Go nunca converte tipos numéricos sozinho: `int / float64` é erro de
compilação. Converta explicitamente com `float64(x)`, `int(y)`. Para texto
use o pacote [`strconv`](https://pkg.go.dev/strconv): `strconv.Atoi("8080")`
retorna o número **e um erro** - nunca "quebra" o programa com uma entrada
inválida.

## Código

- [`main.go`](main.go) - `Environment` + `iota`, `ZeroValues`, `ParsePort`
  (valida uma porta lida como texto, como de uma variável de ambiente) e
  `AverageCPU` (conversão `int` para `float64`).
- [`main_test.go`](main_test.go) - testes de cada função e um
  `Example_main` com a saída completa do programa.

## Executar

```bash
cd lessons
go run ./02_variables_types
```

Saída (o `Example_main` em `main_test.go` garante que ela continua igual):

```text
cluster=learning (string)
replicas=3 (int), max=10
ratio=0.75 (float64), healthy=true (bool)
zero values: int=0 float64=0 bool=false string=""
environments: dev stg prd
port: 8080 err: <nil>
err: invalid port "http": strconv.Atoi: parsing "http": invalid syntax
average CPU: 333.3m
```

## Testes

```bash
cd lessons
go test -v ./02_variables_types
```

`TestParsePort` testa os limites (`0`, `65536`, `-1`) além de entradas
inválidas (`""`, `"http"`): testar as bordas é onde a maioria dos bugs
aparece.

## Exercícios

1. Adicione o ambiente `Sandbox` ao bloco `const` e ao `String()`. O que
   acontece com o valor de `Prd` se você inserir `Sandbox` **antes** dele?
   Por que isso importa se o número for salvo em um banco de dados?
2. Escreva `ParseReplicas(text string) (int, error)` que aceite apenas
   valores de 1 a 10, com testes.
3. Use `fmt.Printf("%v %+v %#v %T\n", ...)` com um `Environment` e veja a
   diferença entre os verbos em [pkg.go.dev/fmt](https://pkg.go.dev/fmt).

## Erros comuns

| Mensagem | Causa | Correção |
|---|---|---|
| `declared and not used: x` | variável local declarada e não usada | use a variável ou remova; `_` descarta valores |
| `no new variables on left side of :=` | usou `:=` com uma variável que já existe | use `=` para atribuir de novo |
| `expected declaration, found x` | usou `x := 1` fora de uma função | no nível do pacote use `var x = 1` |
| `invalid operation: a / b (mismatched types int and float64)` | misturou tipos numéricos | converta: `float64(a) / b` |
| `cannot use n (variable of type int) as float64 value in argument to math.Sqrt` | passou um tipo diferente do esperado | `math.Sqrt(float64(n))` |
| `assignment mismatch: 1 variable but strconv.Atoi returns 2 values` | ignorou o segundo retorno (o erro) | `n, err := strconv.Atoi(s)` |

## Referências

- [A Tour of Go - Variables](https://go.dev/tour/basics/8) até [Numeric Constants](https://go.dev/tour/basics/16)
- [Especificação: declarações de variáveis](https://go.dev/ref/spec#Variable_declarations)
- [Especificação: valor zero](https://go.dev/ref/spec#The_zero_value)
- [Especificação: `iota`](https://go.dev/ref/spec#Iota)
- [Pacote `strconv`](https://pkg.go.dev/strconv)
- [Effective Go - Constants](https://go.dev/doc/effective_go#constants)
