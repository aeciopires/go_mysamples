<!-- TOC -->

- [Lição 01 - Olá, mundo](#lição-01---olá-mundo)
  - [Visão geral](#visão-geral)
  - [O que você vai aprender](#o-que-você-vai-aprender)
  - [Analogia](#analogia)
  - [Conceitos](#conceitos)
    - [Pacote, import e main](#pacote-import-e-main)
    - [Módulos](#módulos)
    - [Testes desde o primeiro dia](#testes-desde-o-primeiro-dia)
  - [Código](#código)
  - [Executar](#executar)
  - [Testes](#testes)
  - [Exercícios](#exercícios)
  - [Erros comuns](#erros-comuns)
  - [Referências](#referências)

<!-- TOC -->

# Lição 01 - Olá, mundo

<img src="../../docs/images/gopher-frontpage.png" alt="O Go gopher, mascote da linguagem" width="120" align="right">

## Visão geral

Seu primeiro programa em Go: imprimir uma saudação no terminal. Parece
pouco, mas aqui você conhece o ciclo completo que vai repetir em todas as
lições: **escrever** o código, **executar** com `go run`, **compilar** com
`go build` e **testar** com `go test`.

Go foi criado no Google por Robert Griesemer, Rob Pike e Ken Thompson (o
projeto começou em setembro de 2007), virou open source em 10 de novembro
de 2009 e teve a versão 1.0 lançada em 28 de março de 2012 - fontes no
[FAQ oficial](https://go.dev/doc/faq#history) e no
[anúncio do Go 1](https://go.dev/blog/go1). A ideia, segundo o FAQ, era
juntar a facilidade de uma linguagem interpretada com a eficiência e a
segurança de uma linguagem compilada e com tipos estáticos.

## O que você vai aprender

- A estrutura mínima de um programa Go: `package main`, `import` e `func main()`.
- A diferença entre `go run` (compila e executa na hora) e `go build` (gera um binário).
- Como ler argumentos da linha de comando com `os.Args`.
- Por que separar a lógica em funções (como `Greeting`) torna o código testável.
- Seus primeiros testes: uma função `TestXxx` e uma função `ExampleXxx`.

## Analogia

Pense em um programa Go como uma **receita de bolo**:

| Receita | Programa Go |
|---|---|
| O nome do livro de receitas | `package main` - o pacote `main` é o único que vira um programa executável |
| A lista de ingredientes que você pega no armário | `import "fmt"` - os pacotes da biblioteca padrão que você vai usar |
| O "modo de preparo", que começa sempre no passo 1 | `func main()` - onde a execução começa |
| Assar o bolo (`go build`) | transforma o texto em um binário que roda sem o Go instalado |
| Provar o bolo antes de servir (`go test`) | confere automaticamente se o resultado é o esperado |

`go run` é como fazer o bolo e comê-lo na hora; `go build` é fazer o bolo,
embalar e poder levar para qualquer lugar (outro servidor, um container).

## Conceitos

```mermaid
flowchart LR
    src["main.go<br/>(texto)"] -->|"go run ."| tmp["compila em uma pasta temporária<br/>e executa"]
    src -->|"go build -o hello ."| bin["binário 'hello'<br/>(roda sem o Go instalado)"]
    src -->|"go test ."| test["compila main.go + main_test.go<br/>e executa os testes"]
    tmp --> out["Hello, World!"]
    bin -->|"./hello"| out
    test --> res["ok / FAIL"]
```

### Pacote, import e main

- Todo arquivo `.go` começa com `package <nome>`. Arquivos da mesma pasta
  pertencem ao mesmo pacote.
- `package main` + `func main()` = programa executável
  ([Getting started](https://go.dev/doc/tutorial/getting-started)).
- `import "fmt"` traz o pacote [`fmt`](https://pkg.go.dev/fmt), que
  formata e imprime texto. Go **não compila** se você importar um pacote e
  não usar - é uma regra da linguagem para manter o código limpo.

### Módulos

Esta pasta faz parte do **módulo** `github.com/aeciopires/go_mysamples/lessons`,
declarado em [`../go.mod`](../go.mod). Um módulo é um conjunto de pacotes
versionados juntos; por isso todos os comandos das lições rodam a partir
da pasta `lessons/`. Você vai aprofundar isso na
[lição 09](../09_packages_modules/README.md).

### Testes desde o primeiro dia

Testes em Go ficam em arquivos `*_test.go` e usam só a biblioteca padrão
([`testing`](https://pkg.go.dev/testing)). Uma função `Example...` é ao
mesmo tempo **documentação** e **teste**: o `go test` compara o que ela
imprime com o comentário `// Output:`.

## Código

- [`main.go`](main.go) - a função `Greeting` (a lógica) e a `main` (que só lê
  o argumento e imprime).
- [`main_test.go`](main_test.go) - dois testes, um `Example` da função e um
  `Example_main` que roda o programa inteiro.

```go
func Greeting(name string) string {
	if name == "" {
		name = "World"
	}
	return fmt.Sprintf("Hello, %s!", name)
}
```

## Executar

Sempre a partir da pasta `lessons/`:

```bash
cd lessons
go run ./01_hello_world            # Hello, World!
go run ./01_hello_world Gopher     # Hello, Gopher!

go build -o ../bin/hello_world ./01_hello_world
../bin/hello_world Gopher          # Hello, Gopher!
```

Atalho equivalente na raiz do repositório:
`make run LESSON=01 ARGS=Gopher`.

## Testes

```bash
cd lessons
go test ./01_hello_world           # ok  .../01_hello_world
go test -v ./01_hello_world        # mostra cada teste: TestGreeting, ExampleGreeting...
```

Faça o teste falhar de propósito (troque `"Hello, %s!"` por `"Hi, %s!"`) e
leia a mensagem: ela mostra o valor obtido (`got`) e o esperado (`want`).
Desfaça a mudança depois. Mais sobre testes:
[`docs/TESTING.md`](../../docs/TESTING.md).

## Exercícios

1. Faça `Greeting` aceitar um segundo parâmetro com o idioma (`"pt"` ou
   `"en"`) e retornar `Olá, <nome>!` em português. Atualize os testes.
2. Imprima uma saudação para **cada** argumento recebido
   (`go run ./01_hello_world Ana Bia` imprime duas linhas). Dica:
   `for _, name := range os.Args[1:]`.
3. Rode `go doc fmt.Sprintf` e `go doc fmt.Println` no terminal e compare a
   documentação com a de [pkg.go.dev/fmt](https://pkg.go.dev/fmt).

## Erros comuns

| Mensagem | Causa | Correção |
|---|---|---|
| `"os" imported and not used` | importou um pacote sem usar | remova o import ou use o pacote |
| `go: cannot find main module, but found .git/config in ...` | rodou o comando fora de `lessons/` (na raiz do repositório não há `go.mod`) | `cd lessons` antes de `go run` |
| `package <caminho> is not a main package` | o arquivo não tem `package main` | todo programa executável precisa de `package main` |
| `unexpected semicolon or newline before {` | a `{` foi para a linha de baixo | em Go a chave abre **na mesma linha** (`func main() {`) |

## Referências

- [Tutorial: Get started with Go](https://go.dev/doc/tutorial/getting-started)
- [A Tour of Go - Packages](https://go.dev/tour/basics/1)
- [Pacote `fmt`](https://pkg.go.dev/fmt) e [pacote `os`](https://pkg.go.dev/os)
- [Pacote `testing`](https://pkg.go.dev/testing) - incluindo a seção "Examples"
- [Go FAQ - Origens do projeto](https://go.dev/doc/faq#history)
- [Go version 1 is released](https://go.dev/blog/go1)
- Ilustração do gopher: Renée French, licença
  [Creative Commons Attribution 4.0](https://go.dev/doc/faq#gopher)
