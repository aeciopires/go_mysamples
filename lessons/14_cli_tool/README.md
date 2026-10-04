<!-- TOC -->

- [Lição 14 - Ferramenta de linha de comando (CLI)](#lição-14---ferramenta-de-linha-de-comando-cli)
  - [Visão geral](#visão-geral)
  - [O que você vai aprender](#o-que-você-vai-aprender)
  - [Analogia](#analogia)
  - [Conceitos](#conceitos)
    - [A precedência flag > env > padrão](#a-precedência-flag--env--padrão)
    - [Testabilidade](#testabilidade)
    - [`go run` e o código de saída](#go-run-e-o-código-de-saída)
  - [Código](#código)
  - [Executar](#executar)
  - [Uso no dia a dia](#uso-no-dia-a-dia)
  - [Testes](#testes)
  - [Exercícios](#exercícios)
  - [Erros comuns](#erros-comuns)
  - [Referências](#referências)

<!-- TOC -->

# Lição 14 - Ferramenta de linha de comando (CLI)

## Visão geral

A primeira lição da fase **Go no dia a dia de DevOps/Cloud**. Boa parte do
trabalho de quem cuida de infraestrutura é escrever pequenas ferramentas:
"escale estes serviços", "limpe estes buckets", "valide este arquivo". Em
Go essas ferramentas viram **um único binário**, sem dependências para
instalar no servidor ou no pipeline. Aqui você constrói uma CLI com
**flags**, **variáveis de ambiente com valor padrão**, **validação** e
**códigos de saída** corretos.

## O que você vai aprender

- O pacote [`flag`](https://pkg.go.dev/flag): `String`, `Int`, `Bool`, `-help` gerado automaticamente.
- `flag.NewFlagSet` em vez do `flag` global, para poder testar.
- Precedência de configuração: **flag > variável de ambiente > padrão**.
- `os.LookupEnv` x `os.Getenv` (variável vazia x inexistente).
- Escrever saída normal em **stdout** e erros em **stderr**.
- Códigos de saída: `0` sucesso, `1` erro, `2` uso incorreto.

## Analogia

Uma CLI é um **balcão de atendimento**:

- As **flags** são o **formulário** que o cliente preenche (`-env prd
  -replicas 3`).
- As **variáveis de ambiente** são as **preferências salvas no cadastro**
  (`APP_ENV=stg`): valem se o cliente não preencher o campo no formulário.
- Os **valores padrão** são o que o atendente assume quando não há nem
  formulário nem cadastro (`dev`, 1 réplica).
- **stdout** é o **recibo** entregue ao cliente (pode ir para outro
  programa via `|`); **stderr** é o **aviso** falado em voz alta ("faltou
  preencher o serviço!").
- O **código de saída** é o **carimbo** no fim: aprovado (`0`), recusado
  (`1`), formulário preenchido errado (`2`). Pipelines de CI, `make` e
  scripts `bash` decidem o que fazer olhando **só** para esse carimbo.

## Conceitos

```mermaid
flowchart TD
    start(["cli_tool -env prd web"]) --> parse["fs.Parse(args)"]
    parse -->|"-help"| help["imprime o uso em stderr<br/>exit 0"]
    parse -->|"flag desconhecida"| usage["erro em stderr<br/>exit 2"]
    parse --> envq{"-env veio na linha<br/>de comando?"}
    envq -->|"sim"| flagv["usa a flag"]
    envq -->|"não"| envv{"APP_ENV definida<br/>e não vazia?"}
    envv -->|"sim"| envval["usa APP_ENV"]
    envv -->|"não"| def["usa o padrão: dev"]
    flagv --> validate{"valores válidos?"}
    envval --> validate
    def --> validate
    validate -->|"não"| usage
    validate -->|"prd com menos de 2 réplicas"| guard["erro em stderr<br/>exit 1"]
    validate -->|"sim"| out["plano em stdout<br/>exit 0"]
```

### A precedência flag > env > padrão

O truque é usar a variável de ambiente como **valor padrão da flag**:

```go
fs.StringVar(&opts.Environment, "env", envOrDefault(getenv, "APP_ENV", "dev"), "...")
```

Se a flag não for passada, vale o que veio do ambiente (ou `dev`). É o
mesmo padrão de muitas ferramentas de infraestrutura que aceitam tanto uma
flag quanto uma variável de ambiente.

### Testabilidade

`ParseOptions` e `run` recebem `args`, uma função `getenv` e dois
`io.Writer`. No teste, `fakeEnv(map[string]string{...})` substitui o
ambiente real - o teste nunca depende das variáveis da máquina que o
executa.

### `go run` e o código de saída

`go run` imprime `exit status 2` e ele próprio termina com código 1 quando
o programa sai com erro. Para ver o código **real** do seu programa,
compile antes:

```bash
go build -o ../bin/cli_tool ./14_cli_tool && ../bin/cli_tool -env qa web; echo "exit code: $?"
# error: invalid -env "qa": use one of dev, stg, prd
# exit code: 2
```

## Código

- [`main.go`](main.go) - `Options`, `envOrDefault`, `ParseOptions` (com
  `flag.NewFlagSet` e `flag.ContinueOnError`) e `run`.
- [`main_test.go`](main_test.go) - um teste de tabela com 11 cenários:
  padrão, variável de ambiente, precedência, `-help`, flags inválidas e a
  regra de produção.

## Executar

```bash
cd lessons
go run ./14_cli_tool -help
go run ./14_cli_tool -env prd -replicas 3 web api
# scale prd-web to 3 replica(s)
# scale prd-api to 3 replica(s)
APP_ENV=stg go run ./14_cli_tool web
# scale stg-web to 1 replica(s)
go run ./14_cli_tool -dry-run web
# [dry-run] scale dev-web to 1 replica(s)
```

## Uso no dia a dia

- **Wrappers** para comandos repetitivos do time (escalar, reiniciar,
  promover uma versão), com validações que um script `bash` dificilmente
  teria (por exemplo, "em `prd` exija no mínimo 2 réplicas").
- **Etapas de pipeline** (GitHub Actions, GitLab CI, Jenkins): o código de
  saída decide se o job passa.
- **`-dry-run`** em toda ferramenta que altera infraestrutura: mostre o
  plano antes de executar.
- Para CLIs maiores, com subcomandos (`tool deploy`, `tool rollback`), a
  comunidade costuma usar bibliotecas como
  [spf13/cobra](https://github.com/spf13/cobra) (usada pelo `kubectl` e
  pelo `helm`); o pacote `flag` cobre bem as ferramentas pequenas.

## Testes

```bash
cd lessons
go test -v ./14_cli_tool
go test -cover ./14_cli_tool     # coverage: 97.4% of statements
```

## Exercícios

1. Adicione a flag `-timeout` do tipo `time.Duration` (`fs.Duration`) com
   padrão `30s` e a variável `APP_TIMEOUT`.
2. Faça a CLI aceitar os serviços também pela variável `APP_SERVICES`
   (separados por vírgula) quando nenhum argumento for passado.
3. Adicione `-output json` que imprime o plano como JSON (veja a lição 15).

## Erros comuns

| Sintoma | Causa | Correção |
|---|---|---|
| teste depende da máquina | `os.Getenv` direto dentro da lógica | injete uma função `getenv` (ou use `t.Setenv`) |
| `flag provided but not defined: -x` | flag não declarada | declare a flag com `fs.String`, `fs.Int`... |
| `go run ./14_cli_tool web -env prd` imprime `scale dev--env` e `scale dev-prd` | flags **depois** de um argumento posicional viram argumentos: o pacote `flag` para no primeiro argumento que não é flag | coloque as flags antes dos argumentos |
| pipeline "passa" mesmo com erro | o programa imprimiu o erro mas saiu com `0` | retorne um código diferente de zero (`os.Exit(1)`) |
| erro aparece no arquivo de saída | erro escrito em stdout | escreva erros em stderr (`fmt.Fprintln(os.Stderr, ...)`) |

## Referências

- [Pacote `flag`](https://pkg.go.dev/flag)
- [`os.LookupEnv`](https://pkg.go.dev/os#LookupEnv), [`os.Getenv`](https://pkg.go.dev/os#Getenv) e [`os.Exit`](https://pkg.go.dev/os#Exit)
- [Tutorial: Compile and install the application](https://go.dev/doc/tutorial/compile-install)
- [Command-line Interfaces (CLIs) - go.dev](https://go.dev/solutions/clis)
