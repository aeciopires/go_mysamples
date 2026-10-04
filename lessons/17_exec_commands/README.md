<!-- TOC -->

- [Lição 17 - Executando comandos do sistema](#lição-17---executando-comandos-do-sistema)
  - [Visão geral](#visão-geral)
  - [O que você vai aprender](#o-que-você-vai-aprender)
  - [Analogia](#analogia)
  - [Conceitos](#conceitos)
    - [Sem shell, sem injeção](#sem-shell-sem-injeção)
    - [Código de saída](#código-de-saída)
  - [Código](#código)
  - [Executar](#executar)
  - [Uso no dia a dia](#uso-no-dia-a-dia)
  - [Testes](#testes)
  - [Exercícios](#exercícios)
  - [Erros comuns](#erros-comuns)
  - [Referências](#referências)

<!-- TOC -->

# Lição 17 - Executando comandos do sistema

## Visão geral

Nem tudo tem uma biblioteca Go: muitas vezes a forma mais simples de
automatizar é chamar `git`, `kubectl`, `terraform`, `helm` ou `aws` e
tratar o resultado. O pacote [`os/exec`](https://pkg.go.dev/os/exec) faz
isso com mais controle que um script `bash`: **timeout**, captura separada
de stdout e stderr, código de saída e - importante - **sem shell no
meio**, o que elimina *shell injection*.

## O que você vai aprender

- `exec.CommandContext` para rodar um programa com timeout.
- Capturar stdout e stderr em `bytes.Buffer`.
- Obter o código de saída com `errors.As(err, &exitErr)`.
- Diferenciar "o programa falhou" de "o programa nem existe" (`exec.ErrNotFound`).
- `exec.LookPath` para verificar se uma ferramenta está instalada.
- Por que passar argumentos separados é mais seguro que montar uma string para o shell.

## Analogia

Rodar um comando é **chamar um prestador de serviço** (um encanador):

- `exec.CommandContext(ctx, "git", "status")` é **ligar** para ele com o
  nome e o serviço **separados**. Não há um intermediário (o shell)
  reinterpretando o recado - se o "nome" for `hello; rm -rf /`, o prestador
  recebe literalmente esse texto, não uma segunda ordem.
- O **contexto com timeout** é o combinado "**se não terminar em 30
  minutos, pode ir embora**" - e o Go manda embora mesmo (mata o processo).
- **stdout** é o **relatório do serviço**; **stderr** é a **lista de
  problemas** encontrados.
- O **código de saída** é a **nota de conclusão**: 0 é "serviço feito",
  qualquer outro número é "deu problema" (e o número diz qual).
- `exec.LookPath` é conferir na **agenda** se você tem o telefone do
  prestador antes de ligar.

## Conceitos

```mermaid
flowchart TD
    run["Run(ctx, 30s, name, args...)"] --> start["exec.CommandContext(ctx, name, args...)<br/>cmd.Run()"]
    start --> ok{"err == nil?"}
    ok -->|"sim"| r0["Result{Stdout, Stderr, ExitCode: 0}"]
    ok -->|"não"| timeout{"ctx.Err() != nil?"}
    timeout -->|"sim"| rt["erro: context deadline exceeded<br/>(o processo foi morto)"]
    timeout -->|"não"| exit{"errors.As(err, &exitErr)?"}
    exit -->|"sim"| rc["erro com ExitCode = exitErr.ExitCode()<br/>e a mensagem do stderr"]
    exit -->|"não"| nf["erro original<br/>ex.: exec.ErrNotFound"]
```

O diagrama é a função `Run` de [`main.go`](main.go).

### Sem shell, sem injeção

```go
exec.CommandContext(ctx, "echo", "hello", "world; rm -rf /")
```

imprime literalmente `hello world; rm -rf /`. O `;` só teria efeito se um
shell interpretasse a linha. O teste `TestRunSuccess` comprova isso. Se você
**precisa** de recursos do shell (pipes, `*`), use `sh -c` conscientemente
e **nunca** com texto vindo do usuário.

### Código de saída

Quando o programa roda e termina com código diferente de zero, `cmd.Run()`
devolve um `*exec.ExitError`, e `exitErr.ExitCode()` dá o número
([`exec.ExitError`](https://pkg.go.dev/os/exec#ExitError)). Se o programa
não existe no `$PATH`, o erro é outro e satisfaz
`errors.Is(err, exec.ErrNotFound)`.

## Código

- [`main.go`](main.go) - `Result`, `Run`, `Available` e a `run` (sem
  argumentos lista as ferramentas instaladas; com argumentos executa o
  comando dado).
- [`main_test.go`](main_test.go) - sucesso, código de saída 3, timeout
  (mata um `sleep 5` em 50 ms), comando inexistente e `LookPath`. Os testes
  usam `sh`, `echo` e `sleep`, presentes no Linux, macOS e WSL2.

## Executar

```bash
cd lessons
go run ./17_exec_commands
# git        installed=true
# docker     installed=true
# kubectl    installed=false   <- depende da sua máquina
# ...
go run ./17_exec_commands -- git --version
# git version 2.34.1
```

O `--` separa os argumentos do programa Go dos argumentos do comando a ser
executado.

## Uso no dia a dia

- **Orquestrar ferramentas existentes**: rodar `terraform plan`, capturar
  a saída e decidir o próximo passo; rodar `kubectl rollout status` com
  timeout.
- **Pré-requisitos** de uma ferramenta interna: conferir com `LookPath` se
  `docker`, `kubectl` e `aws` estão instalados (como o `make check` deste
  repositório faz em `bash`).
- **Migrar scripts `bash` frágeis** para Go quando eles crescerem: tratamento
  de erros explícito, testes e um binário único.
- Antes de chamar um binário, verifique se existe um SDK Go oficial (como o
  da AWS, lição 21): chamar a API diretamente costuma ser mais robusto que
  interpretar a saída de texto de uma CLI.

## Testes

```bash
cd lessons
go test -race -v ./17_exec_commands
```

## Exercícios

1. Escreva `RunJSON(ctx, v any, name string, args ...string) error` que
   rode um comando e decodifique o stdout como JSON em `v`. Teste com
   `go env -json GOOS GOARCH`, que imprime `{"GOARCH": "amd64", "GOOS": "linux"}`
   (os valores dependem da sua máquina).
2. Adicione `Dir` (diretório de trabalho) e `Env` (variáveis extras) como
   parâmetros opcionais de `Run`, usando `cmd.Dir` e `cmd.Env`.
3. Faça a saída do comando aparecer **em tempo real** e também ser
   capturada (dica: `io.MultiWriter(os.Stdout, &buf)`).

## Erros comuns

| Sintoma | Causa | Correção |
|---|---|---|
| `exec: "kubectl": executable file not found in $PATH` | a ferramenta não está instalada ou não está no `PATH` | instale-a ou informe o caminho completo |
| comando com aspas "não funciona" (`exec.Command("ls -la")`) | o nome do programa inclui os argumentos | separe: `exec.Command("ls", "-la")` |
| processo continua rodando depois do timeout | usou `exec.Command` sem contexto | `exec.CommandContext(ctx, ...)` |
| stderr vazio no erro | não capturou `cmd.Stderr` | atribua um `bytes.Buffer` a `cmd.Stderr` |
| `go run` mostra `exit status 4` e o shell vê `1` | o `go run` troca o código de saída | compile com `go build` para ver o código real (lição 14) |

## Referências

- [Pacote `os/exec`](https://pkg.go.dev/os/exec)
- [`exec.CommandContext`](https://pkg.go.dev/os/exec#CommandContext)
- [`exec.ExitError`](https://pkg.go.dev/os/exec#ExitError)
- [`exec.LookPath`](https://pkg.go.dev/os/exec#LookPath) e a seção "Executables in the current directory" do pacote
