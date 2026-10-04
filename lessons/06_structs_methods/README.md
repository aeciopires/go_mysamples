<!-- TOC -->

- [Lição 06 - Structs, métodos e ponteiros](#lição-06---structs-métodos-e-ponteiros)
  - [Visão geral](#visão-geral)
  - [O que você vai aprender](#o-que-você-vai-aprender)
  - [Analogia](#analogia)
  - [Conceitos](#conceitos)
    - [Receptor por valor ou por ponteiro?](#receptor-por-valor-ou-por-ponteiro)
    - [`&` e `*`](#-e-)
    - [Embedding](#embedding)
  - [Código](#código)
  - [Executar](#executar)
  - [Testes](#testes)
  - [Exercícios](#exercícios)
  - [Erros comuns](#erros-comuns)
  - [Referências](#referências)

<!-- TOC -->

# Lição 06 - Structs, métodos e ponteiros

## Visão geral

Uma `struct` agrupa dados relacionados - como um servidor com nome, IP e
quantidade de CPUs. **Métodos** são funções ligadas a um tipo. E
**ponteiros** decidem se uma função trabalha com o valor original ou com
uma cópia. Go não tem classes nem herança: tem structs, métodos e
**composição** (embutir um tipo dentro de outro).

O [FAQ oficial](https://go.dev/doc/faq#Is_Go_an_object-oriented_language)
responde "Go é orientada a objetos?" com "sim e não": há tipos e métodos,
mas não há hierarquia de tipos.

## O que você vai aprender

- Declarar structs, criar valores com literais e campos nomeados.
- Campos exportados (`Name`) e não exportados (`running`).
- Métodos com **receptor por valor** e **receptor por ponteiro**.
- O que `&` e `*` fazem, e por que passar uma struct por valor cria uma cópia.
- "Construtores" por convenção (`NewServer`).
- **Embutir** (embedding) uma struct em outra e a promoção de campos e métodos.

## Analogia

- **Struct** = uma **ficha cadastral** com campos fixos (nome, IP, CPUs).
- **Ponteiro** = o **endereço da casa** escrito em um papel. Entregar uma
  **cópia da ficha** (valor) para alguém permite que a pessoa rabisque à
  vontade - a sua ficha original não muda. Entregar o **endereço**
  (ponteiro) permite que a pessoa vá até lá e mude a original.
- **Receptor por ponteiro** (`func (s *Server) Start()`) = o técnico que
  recebe o endereço do datacenter e liga **o servidor de verdade**.
  Receptor por valor (`func (s Server) Address()`) = o técnico que recebe
  uma **foto** do servidor - serve para ler, não para mudar.
- **Embedding** = uma ficha que **grampeia** outra ficha (os metadados):
  tudo o que está na ficha grampeada pode ser lido como se fosse da
  principal.

## Conceitos

```mermaid
flowchart LR
    subgraph caller["main"]
        web["web := NewServer(...)<br/>(*Server, um ponteiro)"]
    end
    orig[("Server original<br/>CPUs: 2")]
    web -->|"aponta para"| orig
    web -->|"ResizeCopy(*web, 8)"| copy[("cópia<br/>CPUs: 8")]
    web -->|"ResizePointer(web, 8)"| orig
    copy -.->|"descartada no fim da função"| gone["original continua com 2"]
```

O teste `TestValueVersusPointer` em [`main_test.go`](main_test.go) prova o
diagrama: depois de `ResizeCopy` o valor continua 2; depois de
`ResizePointer` vira 8.

### Receptor por valor ou por ponteiro?

| Use receptor por ponteiro (`*T`) quando... | Use receptor por valor (`T`) quando... |
|---|---|
| o método **altera** o valor (`Start`, `Restart`) | o método só lê e o tipo é pequeno (`Address`) |
| a struct é grande (evita copiar) | o tipo é um valor "imutável" (como `time.Time`) |
| a struct tem campos que não podem ser copiados (como `sync.Mutex`, lição 13) | - |

A recomendação oficial também diz para manter a **consistência**: se algum
método precisa de ponteiro, use ponteiro em todos
([FAQ - methods on values or pointers](https://go.dev/doc/faq#methods_on_values_or_pointers)).

### `&` e `*`

```go
replicas := 3
p := &replicas // p é um *int: o endereço de replicas
*p = 5         // muda replicas através do ponteiro
```

O valor zero de um ponteiro é `nil`; acessar um campo por um ponteiro
`nil` causa *panic*.

### Embedding

`Server` embute `Metadata` (sem nome de campo). Por isso `web.CreatedAt` e
`web.Tag("Environment")` funcionam direto - é composição, **não** herança:
`Server` não "é um" `Metadata`, ele "tem um"
([Effective Go - Embedding](https://go.dev/doc/effective_go#embedding)).

## Código

- [`main.go`](main.go) - `Metadata`, `Server`, `NewServer`, métodos com
  receptor por valor e por ponteiro, `ResizeCopy` x `ResizePointer`.
- [`main_test.go`](main_test.go) - testes do construtor, dos receptores,
  da promoção de métodos e do valor x ponteiro.

## Executar

```bash
cd lessons
go run ./06_structs_methods
```

```text
10.0.1.10:443
web-01 is stopped (restarts: 0)
web-01 is running (restarts: 1)
created: 2026-01-02 env: dev
after ResizeCopy: 2
after ResizePointer: 8
replicas: 5
{Metadata:{CreatedAt:0001-01-01 00:00:00 +0000 UTC Tags:map[]} Name:db-01 IP:10.0.2.20 CPUs:4 running:false restarts:0}
```

A última linha usa `%+v` (mostra os nomes dos campos). Repare no valor
zero de `time.Time` (`0001-01-01 ...`) e no map `nil` (`map[]`), porque
`db` foi criado com um literal, sem `NewServer`.

## Testes

```bash
cd lessons
go test -v ./06_structs_methods
```

## Exercícios

1. Adicione `Stop()` e `Uptime() time.Duration` ao `Server` (guarde o
   horário do `Start`). Qual receptor cada um precisa?
2. Crie `type Cluster struct { Name string; Servers []*Server }` com um
   método `Running() int` que conte os servidores ligados.
3. Tente chamar `ResizePointer(*web, 8)` - leia o erro do compilador e
   explique-o com a analogia do endereço.

## Erros comuns

| Mensagem ou sintoma | Causa | Correção |
|---|---|---|
| alteração "sumiu" depois de chamar um método | o método tem receptor por valor e alterou uma cópia | use receptor por ponteiro (`*T`) |
| `panic: runtime error: invalid memory address or nil pointer dereference` | usou um ponteiro `nil` (`var p *Server; p.Name = "x"`) | crie o valor (`&Server{}` ou `NewServer`) antes de usar |
| `p.running undefined (cannot refer to unexported field running)` | acessou um campo minúsculo de outro pacote | use um método exportado ou exporte o campo |
| `panic: assignment to entry in nil map` em um campo map | criou a struct com literal e o map ficou `nil` | inicialize no construtor (como `NewServer` faz com `Tags`) |

## Referências

- [A Tour of Go - Pointers](https://go.dev/tour/moretypes/1) até [Structs](https://go.dev/tour/moretypes/5)
- [A Tour of Go - Methods](https://go.dev/tour/methods/1)
- [Effective Go - Embedding](https://go.dev/doc/effective_go#embedding)
- [FAQ - Should I define methods on values or pointers?](https://go.dev/doc/faq#methods_on_values_or_pointers)
- [FAQ - Is Go an object-oriented language?](https://go.dev/doc/faq#Is_Go_an_object-oriented_language)
- [Pacote `time`](https://pkg.go.dev/time)
