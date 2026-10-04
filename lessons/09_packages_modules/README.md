<!-- TOC -->

- [Lição 09 - Pacotes e módulos](#lição-09---pacotes-e-módulos)
  - [Visão geral](#visão-geral)
  - [O que você vai aprender](#o-que-você-vai-aprender)
  - [Analogia](#analogia)
  - [Conceitos](#conceitos)
    - [Módulo, pacote e caminho de importação](#módulo-pacote-e-caminho-de-importação)
    - [Exportado ou não](#exportado-ou-não)
    - [`internal/`](#internal)
    - [Dependências externas](#dependências-externas)
  - [Código](#código)
  - [Executar](#executar)
  - [Testes](#testes)
  - [Exercícios](#exercícios)
  - [Erros comuns](#erros-comuns)
  - [Referências](#referências)

<!-- TOC -->

# Lição 09 - Pacotes e módulos

<img src="../../docs/images/gopher-pkg.png" alt="Gopher carregando uma caixa" width="70" align="right">

## Visão geral

Conforme o código cresce, você o divide em **pacotes** (pastas com
arquivos `.go` que compartilham um `package`). Um conjunto de pacotes
versionados juntos forma um **módulo**, descrito pelo arquivo `go.mod`.
Esta lição mostra como importar um pacote seu, o que fica visível para
fora (nomes **exportados**) e como uma pasta `internal/` protege código que
não deve ser usado por outros.

## O que você vai aprender

- A relação **módulo → pacote → arquivo**.
- O caminho de importação: `caminho-do-módulo/pasta`.
- Exportado (`Inventory`, `Add`) x não exportado (`hosts`): a regra da letra maiúscula.
- Pacotes `internal/` e quem pode importá-los.
- Testes no mesmo pacote x pacote de teste externo (`package naming_test`).
- `go.mod`, `go.sum`, `go get`, `go mod tidy`, `go list` e `go doc`.

## Analogia

- **Módulo** = um **prédio** com endereço próprio
  (`github.com/aeciopires/go_mysamples/lessons`). O `go.mod` é a **placa na
  portaria** com o endereço e a lista de fornecedores (dependências) que o
  prédio usa. O `go.sum` é o **livro de recibos** que prova que cada
  fornecedor entregou exatamente o que foi combinado (hashes).
- **Pacote** = um **apartamento** (uma pasta). Todos os arquivos da pasta
  são cômodos do mesmo apartamento.
- **Nome exportado** (maiúscula) = a **porta da frente**: visitantes de
  outros apartamentos podem usar. **Não exportado** (minúscula) = os cômodos
  internos: só quem mora ali entra.
- **`internal/`** = a **área de serviço do condomínio**: só os moradores
  daquela parte do prédio (a pasta pai e as de baixo) têm a chave.

## Conceitos

```mermaid
flowchart TB
    mod["módulo: github.com/aeciopires/go_mysamples/lessons<br/>(lessons/go.mod)"]
    mod --> cmd["pacote main<br/>09_packages_modules"]
    mod --> inv["pacote inventory<br/>09_packages_modules/inventory"]
    mod --> nam["pacote naming<br/>09_packages_modules/internal/naming"]
    cmd -->|"import .../inventory"| inv
    inv -->|"import .../internal/naming<br/>(permitido: está sob 09_packages_modules/)"| nam
    other["pacote de outra lição<br/>ex.: 14_cli_tool"] -. "import .../internal/naming<br/>proibido pelo go tool" .-> nam
```

### Módulo, pacote e caminho de importação

O `go.mod` declara o caminho do módulo:

```text
module github.com/aeciopires/go_mysamples/lessons

go 1.27.1

require (...)
```

Cada pasta é um pacote, importado pelo caminho do módulo + a pasta:
`github.com/aeciopires/go_mysamples/lessons/09_packages_modules/inventory`.
O **nome** do pacote (a palavra depois de `package`) é o que você usa no
código: `inventory.Inventory`. Por convenção é curto, minúsculo e igual ao
nome da pasta ([Effective Go - Package names](https://go.dev/doc/effective_go#package-names)).

### Exportado ou não

Um identificador que começa com **letra maiúscula** é exportado
([spec - Exported identifiers](https://go.dev/ref/spec#Exported_identifiers)).
`Inventory` é exportado, mas o campo `hosts` não - quem usa o pacote só
mexe nos hosts pelos métodos `Add`, `ByRole` e `Len`. Isso é
**encapsulamento** sem precisar de `private`/`public`.

### `internal/`

O `go` só permite importar um pacote que está dentro de uma pasta
`internal` a partir da árvore que começa no **pai** dessa pasta
([go command - Internal packages](https://pkg.go.dev/cmd/go#hdr-Internal_packages)).
Aqui, só o código sob `09_packages_modules/` pode importar `naming`.

### Dependências externas

```bash
go get go.yaml.in/yaml/v3@v3.0.5   # adiciona ao go.mod e ao go.sum (usado na lição 15)
go mod tidy                        # remove o que não é usado, adiciona o que falta
go list -m all                     # lista o módulo e todas as dependências
```

As versões seguem o [versionamento semântico](https://go.dev/ref/mod#versions)
(`vMAJOR.MINOR.PATCH`) e são baixadas pelo proxy público
`proxy.golang.org` por padrão ([Go Modules Reference](https://go.dev/ref/mod)).

## Código

- [`main.go`](main.go) - importa `inventory` e monta um resumo.
- [`inventory/inventory.go`](inventory/inventory.go) - tipo exportado com
  campo não exportado; importa o pacote `internal/naming`.
- [`internal/naming/naming.go`](internal/naming/naming.go) - `Normalize`.
- Testes: [`main_test.go`](main_test.go),
  [`inventory/inventory_test.go`](inventory/inventory_test.go) (mesmo
  pacote: enxerga `hosts`) e
  [`internal/naming/naming_test.go`](internal/naming/naming_test.go)
  (pacote externo `naming_test`: só enxerga o que é exportado, como um
  usuário real).

## Executar

```bash
cd lessons
go run ./09_packages_modules           # 3 hosts; web: web-01,web-02
go list ./09_packages_modules/...      # os 3 pacotes desta lição
go doc ./09_packages_modules/inventory # a documentação gerada dos comentários
go doc ./09_packages_modules/inventory Inventory.Add
```

## Testes

```bash
cd lessons
go test ./09_packages_modules/...      # o "..." inclui todos os subpacotes
```

## Exercícios

1. Tente usar `inv.hosts` no `main.go` e leia o erro do compilador.
2. Copie o import de `.../09_packages_modules/internal/naming` para o
   `14_cli_tool/main.go`, rode `go vet ./14_cli_tool` e veja o erro
   `use of internal package ... not allowed`. Desfaça depois.
3. Adicione `Remove(name string) bool` ao `Inventory`, com teste no mesmo
   pacote e um `Example` no pacote externo.

## Erros comuns

| Mensagem | Causa | Correção |
|---|---|---|
| `inv.hosts undefined (cannot refer to unexported field hosts)` | acessou um nome não exportado de outro pacote | use um método exportado |
| `use of internal package ... not allowed` | importou um `internal/` de fora da árvore permitida | mova o código ou exporte-o de um pacote não interno |
| `no required module provides package ...` | o pacote externo não está no `go.mod` | `go get <módulo>@<versão>` e `go mod tidy` |
| `missing go.sum entry for module providing package ...` | o `go.sum` está desatualizado | `go mod tidy` |

## Referências

- [How to Write Go Code](https://go.dev/doc/code)
- [Tutorial: Create a Go module](https://go.dev/doc/tutorial/create-module)
- [Organizing a Go module](https://go.dev/doc/modules/layout)
- [Go Modules Reference](https://go.dev/ref/mod)
- [go command - Internal packages](https://pkg.go.dev/cmd/go#hdr-Internal_packages)
- [Especificação: Exported identifiers](https://go.dev/ref/spec#Exported_identifiers)
- Ilustração do gopher: Renée French, licença [CC BY 4.0](https://go.dev/doc/faq#gopher)
