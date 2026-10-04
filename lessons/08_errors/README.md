<!-- TOC -->

- [Lição 08 - Tratamento de erros](#lição-08---tratamento-de-erros)
  - [Visão geral](#visão-geral)
  - [O que você vai aprender](#o-que-você-vai-aprender)
  - [Analogia](#analogia)
  - [Conceitos](#conceitos)
    - [O padrão básico](#o-padrão-básico)
    - [`%w`, `errors.Is` e `errors.As`](#w-errorsis-e-errorsas)
    - [`panic` e `recover`](#panic-e-recover)
  - [Código](#código)
  - [Executar](#executar)
  - [Testes](#testes)
  - [Exercícios](#exercícios)
  - [Erros comuns](#erros-comuns)
  - [Referências](#referências)

<!-- TOC -->

# Lição 08 - Tratamento de erros

## Visão geral

Go **não tem exceções**. Um erro é um **valor** comum, devolvido como último
retorno de uma função, e quem chama decide o que fazer com ele. O resultado
é um código em que todo ponto de falha fica visível - algo muito valioso em
ferramentas de infraestrutura, onde "falhou silenciosamente" é o pior
cenário possível.

Segundo o [FAQ](https://go.dev/doc/faq#exceptions), acoplar exceções a uma
estrutura de controle como `try-catch-finally` gera código confuso e
incentiva tratar erros comuns (como "não consegui abrir o arquivo") como
excepcionais.

## O que você vai aprender

- O padrão `valor, err := f()` seguido de `if err != nil`.
- Criar erros com `errors.New` e `fmt.Errorf`.
- **Embrulhar** (wrap) erros com `%w`, adicionando contexto sem perder a causa.
- `errors.Is` (comparar com um erro sentinela) e `errors.As` (extrair um tipo de erro).
- Tipos de erro próprios e `errors.Join` para juntar vários erros.
- `panic` e `recover`: quando (quase nunca) usar.

## Analogia

Erros em Go são como **etiquetas de rastreio de uma encomenda**:

- Cada camada que manipula o pacote **cola uma etiqueta nova por cima**
  (`fmt.Errorf("read config: %w", err)`), dizendo onde ele passou - mas a
  etiqueta original continua lá embaixo.
- `errors.Is(err, fs.ErrNotExist)` é o atendente **levantando as etiquetas**
  até achar a original e responder "sim, o problema foi arquivo
  inexistente".
- `errors.As(err, &ve)` é o atendente procurando uma etiqueta **de um tipo
  específico** (um formulário de validação) e entregando o formulário para
  você ler os campos.
- `panic` é o **alarme de incêndio**: para tudo. Não se usa alarme de
  incêndio para avisar que o café acabou.

## Conceitos

```mermaid
flowchart TB
    e0["fs.ErrNotExist<br/>(erro original do sistema)"]
    e1["&fs.PathError{Op: open, Path: ..., Err: e0}<br/>(retornado por os.ReadFile)"]
    e2["fmt.Errorf('read config: %w', e1)<br/>(contexto adicionado por ReadConfig)"]
    e2 -->|"embrulha"| e1 -->|"embrulha"| e0
    q{"errors.Is(err, fs.ErrNotExist)?"} -.->|"desembrulha até achar"| e0
```

A função `ReadConfig` de [`main.go`](main.go) e o teste `TestReadConfig`
mostram exatamente essa cadeia.

### O padrão básico

```go
data, err := os.ReadFile(path)
if err != nil {
	return nil, fmt.Errorf("read config: %w", err) // adicione contexto e devolva
}
```

Regras práticas ([blog: Error handling and Go](https://go.dev/blog/error-handling-and-go)):

- Trate o erro **ou** devolva-o (com contexto) - não faça os dois (logar e
  devolver gera logs duplicados).
- Mensagens de erro começam em minúsculas e sem pontuação final, porque
  serão concatenadas por quem chama.

### `%w`, `errors.Is` e `errors.As`

Introduzidos no Go 1.13 ([blog: Working with Errors in Go 1.13](https://go.dev/blog/go1.13-errors)):

| Ferramenta | Pergunta que responde | Exemplo |
|---|---|---|
| `fmt.Errorf("...: %w", err)` | - (embrulha, adicionando contexto) | `find instance i-999: not found` |
| `errors.Is(err, ErrNotFound)` | "a causa é **este** erro?" | erros sentinela, `fs.ErrNotExist`, `context.DeadlineExceeded` |
| `errors.As(err, &ve)` | "existe um erro **deste tipo** na cadeia? me dê ele" | `*ValidationError`, `*fs.PathError`, `*exec.ExitError` |
| `errors.Join(e1, e2)` | - (junta vários erros em um, Go 1.20+) | validar uma lista inteira de uma vez |

### `panic` e `recover`

`panic` é para situações em que o programa **não pode continuar** (um bug,
um estado impossível). `recover`, chamado dentro de um `defer`, captura o
*panic* - útil só em **fronteiras**, como um servidor HTTP que não pode cair
por causa de uma requisição. `SafeDivide` mostra a mecânica; no dia a dia,
**devolva erros**.

## Código

- [`main.go`](main.go) - `ErrNotFound` (sentinela), `ValidationError`
  (tipo próprio), `FindInstance` (wrap com `%w`), `ValidateAll`
  (`errors.Join`), `ReadConfig` (erro do sistema de arquivos) e
  `SafeDivide` (`recover`).
- [`main_test.go`](main_test.go) - usa `t.TempDir()` para criar arquivos
  temporários que o `go test` apaga sozinho.

## Executar

```bash
cd lessons
go run ./08_errors
```

```text
error: find instance i-999: not found
is ErrNotFound? true
invalid field: name - must be lower case
"": name: must not be empty
"API": name: must be lower case
missing file? true
recovered: runtime error: integer divide by zero
```

## Testes

```bash
cd lessons
go test -v ./08_errors
```

## Exercícios

1. Crie `ErrPermissionDenied` e faça `FindInstance("i-secret")` retorná-lo
   embrulhado. Teste com `errors.Is`.
2. Adicione o campo `Value string` ao `ValidationError` e inclua-o na
   mensagem. Use `errors.As` no teste para conferir o valor.
3. Troque `%w` por `%v` em `FindInstance` e rode os testes: qual quebra e
   por quê?

## Erros comuns

| Sintoma | Causa | Correção |
|---|---|---|
| `errors.Is` retorna `false` mesmo com a mensagem certa | o erro foi formatado com `%v` em vez de `%w` | use `%w` para manter a cadeia |
| comparar `err.Error() == "not found"` | comparação por texto quebra quando a mensagem muda | use erros sentinela e `errors.Is` |
| `if err != nil { log...; return err }` em todas as camadas | o mesmo erro é logado várias vezes | só a camada mais alta (ex.: `main`) loga |
| `assignment mismatch: 1 variable but f returns 2 values` | ignorou o retorno de erro | `v, err := f()` |

## Referências

- [Blog: Error handling and Go](https://go.dev/blog/error-handling-and-go)
- [Blog: Working with Errors in Go 1.13](https://go.dev/blog/go1.13-errors)
- [Pacote `errors`](https://pkg.go.dev/errors) (`Is`, `As`, `Join`)
- [Blog: Defer, Panic, and Recover](https://go.dev/blog/defer-panic-and-recover)
- [Go FAQ - Why does Go not have exceptions?](https://go.dev/doc/faq#exceptions)
- [Especificação: Errors](https://go.dev/ref/spec#Errors)
