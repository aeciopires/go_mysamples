<!-- TOC -->

- [Lição 05 - Arrays, slices e maps](#lição-05---arrays-slices-e-maps)
  - [Visão geral](#visão-geral)
  - [O que você vai aprender](#o-que-você-vai-aprender)
  - [Analogia](#analogia)
  - [Conceitos](#conceitos)
    - [Slices: `len`, `cap` e `append`](#slices-len-cap-e-append)
    - [Maps](#maps)
  - [Código](#código)
  - [Executar](#executar)
  - [Testes](#testes)
  - [Exercícios](#exercícios)
  - [Erros comuns](#erros-comuns)
  - [Referências](#referências)

<!-- TOC -->

# Lição 05 - Arrays, slices e maps

## Visão geral

Quase todo programa de infraestrutura trabalha com listas (servidores,
regiões, portas) e dicionários (tags, labels, contagens). Em Go isso é
feito com três tipos embutidos: **arrays** (tamanho fixo, raramente usados
diretamente), **slices** (listas que crescem - os mais usados) e **maps**
(chave → valor). Entender como um slice "enxerga" o array por baixo evita
bugs sutis.

## O que você vai aprender

- A diferença entre array (`[3]string`) e slice (`[]string`).
- Como um slice compartilha memória com o array por baixo (`all[1:3]`).
- `append`, `len` e `cap`, e por que **sempre** se faz `s = append(s, v)`.
- Maps: criar, ler, o idioma "comma ok", apagar e contar.
- Os pacotes [`slices`](https://pkg.go.dev/slices) e [`maps`](https://pkg.go.dev/maps) da biblioteca padrão.
- Por que a ordem de iteração de um map não é garantida.

## Analogia

- **Array** = uma **caixa de ovos**: sempre 12 lugares, nem mais nem menos.
  O tamanho faz parte do tipo: `[12]Ovo` e `[6]Ovo` são tipos diferentes.
- **Slice** = uma **janela** (ou uma régua) apoiada sobre uma prateleira
  (o array). Ela mostra só uma parte da prateleira; se você muda um item
  pela janela, ele muda na prateleira - e em qualquer outra janela que
  mostre o mesmo lugar.
  Quando a prateleira enche, o `append` **compra uma prateleira maior** e
  muda tudo de lugar - por isso você precisa guardar o slice que o `append`
  devolve.
- **Map** = uma **agenda de contatos**: você procura pelo nome (chave) e
  acha o telefone (valor). A agenda não guarda nenhuma ordem.

## Conceitos

```mermaid
flowchart TB
    subgraph arr["array por baixo (4 posições)"]
        direction LR
        a0["[0] a"] ~~~ a1["[1] B"] ~~~ a2["[2] c"] ~~~ a3["[3] d"]
    end
    all["all := []string{a,b,c,d}<br/>len 4, cap 4"] --> a0
    win["window := all[1:3]<br/>len 2, cap 3"] --> a1
    note["window[0] = 'B'<br/>também muda all[1]"] -.-> a1
```

Esse é exatamente o resultado de `SliceSharesArray` em [`main.go`](main.go):
`all = [a B c d]` e `window = [B c]`.

### Slices: `len`, `cap` e `append`

- `len(s)` é quantos elementos o slice mostra; `cap(s)` é quanto cabe até o
  fim do array por baixo.
- Quando `len == cap`, `append` aloca um array novo, copia os elementos e
  devolve um slice apontando para ele.
- **Quanto** a capacidade cresce é detalhe de implementação do runtime e
  pode mudar entre versões. Esta lição viu isso na prática: o mesmo
  `GrowWithAppend(5)` deu capacidades `[4 4 4 4 8]` em um build normal e
  `[1 2 4 4 8]` com `go test -race` (Go 1.27.1, linux/amd64). Por isso os
  testes só verificam `cap >= len`.
- Um slice `nil` (`var s []int`) tem `len` 0 e aceita `append` normalmente.

Fonte: [Go Slices: usage and internals](https://go.dev/blog/slices-intro).

### Maps

```go
counts := make(map[string]int) // ou map[string]int{}
counts["Running"]++            // chave ausente lê o valor zero (0)
v, ok := tags["Team"]          // "comma ok": ok=false se a chave não existe
delete(tags, "Team")
```

- Escrever em um map `nil` (`var m map[string]int`) causa **panic**; crie
  com `make` ou com um literal.
- A ordem do `for k, v := range m` **não é especificada**; quando a ordem
  importa (relatórios, testes), ordene as chaves:
  `slices.Sorted(maps.Keys(m))`.
- Maps **não** são seguros para escrita concorrente - veja a
  [lição 13](../13_sync_context/README.md).

Fonte: [Go maps in action](https://go.dev/blog/maps).

## Código

- [`main.go`](main.go) - `ArrayIsCopied`, `SliceSharesArray`,
  `GrowWithAppend`, `CountByStatus` (contagem com map), `Lookup` (comma ok)
  e `SortedKeys`.
- [`main_test.go`](main_test.go) - usa `slices.Equal` e `maps.Equal` para
  comparar resultados.

## Executar

```bash
cd lessons
go run ./05_collections
```

```text
array original: [us-east-1 sa-east-1 eu-west-1] copy: [changed sa-east-1 eu-west-1]
slice all: [a B c d] window: [B c]
len: [1 2 3 4 5] cap >= len: true
contains sa-east-1: true
sorted: [eu-west-1 sa-east-1 us-east-1] original: [us-east-1 sa-east-1 eu-west-1]
Failed   1
Pending  1
Running  3
Team exists with value ""
Team after delete: false
us-east-1,sa-east-1,eu-west-1
```

## Testes

```bash
cd lessons
go test -v ./05_collections
go test -race ./05_collections   # compare: o resultado é o mesmo, a capacidade interna não
```

## Exercícios

1. Escreva `Unique(items []string) []string` que remova duplicados
   mantendo a ordem da primeira ocorrência (dica: um `map[string]bool` de
   "já vistos").
2. Escreva `GroupByRegion(instances map[string]string) map[string][]string`
   que receba `id -> região` e devolva `região -> ids ordenados`.
3. Use `slices.Index`, `slices.Reverse` e `slices.Max` em `regions` e
   confira na documentação do pacote [`slices`](https://pkg.go.dev/slices).

## Erros comuns

| Mensagem ou sintoma | Causa | Correção |
|---|---|---|
| `panic: assignment to entry in nil map` | escreveu em um map declarado com `var m map[K]V` | `m := make(map[K]V)` |
| `panic: runtime error: index out of range [5] with length 1` | acessou uma posição que não existe | verifique `len(s)` antes |
| `append` "não funcionou" | chamou `append(s, v)` sem guardar o resultado | `s = append(s, v)` |
| mudança em um slice aparece em outro | os dois apontam para o mesmo array | copie com `slices.Clone(s)` antes de alterar |
| relatório sai em ordem diferente a cada execução | iterou um map diretamente | ordene as chaves com `slices.Sorted(maps.Keys(m))` |

## Referências

- [A Tour of Go - Arrays](https://go.dev/tour/moretypes/6) até [Maps](https://go.dev/tour/moretypes/19)
- [Blog: Go Slices: usage and internals](https://go.dev/blog/slices-intro)
- [Blog: Go maps in action](https://go.dev/blog/maps)
- [Pacote `slices`](https://pkg.go.dev/slices) e [pacote `maps`](https://pkg.go.dev/maps)
- [Especificação: Appending to and copying slices](https://go.dev/ref/spec#Appending_and_copying_slices)
