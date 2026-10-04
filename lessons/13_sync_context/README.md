<!-- TOC -->

- [Lição 13 - Sincronização e context](#lição-13---sincronização-e-context)
  - [Visão geral](#visão-geral)
  - [O que você vai aprender](#o-que-você-vai-aprender)
  - [Analogia](#analogia)
  - [Conceitos](#conceitos)
    - [Mutex](#mutex)
    - [Atomic e Once](#atomic-e-once)
    - [Context](#context)
  - [Código](#código)
  - [Executar](#executar)
  - [Testes](#testes)
  - [Exercícios](#exercícios)
  - [Erros comuns](#erros-comuns)
  - [Referências](#referências)

<!-- TOC -->

# Lição 13 - Sincronização e context

## Visão geral

Quando várias goroutines precisam do **mesmo** dado (um contador de
requisições, um cache), é preciso coordenar o acesso - senão acontece uma
*data race* e o resultado fica errado ou o programa quebra. E quando uma
operação demora demais (um deploy, uma chamada de API), é preciso
**cancelá-la**. Esta lição cobre as duas coisas: o pacote
[`sync`](https://pkg.go.dev/sync) e o pacote [`context`](https://pkg.go.dev/context).

## O que você vai aprender

- `sync.Mutex`: exclusão mútua, com `Lock`/`defer Unlock`.
- `sync/atomic`: contadores sem lock (`atomic.Int64`).
- `sync.Once`: executar algo uma única vez.
- `context.Context`: cancelamento e prazos (`WithCancel`, `WithTimeout`).
- Como uma função "respeita" o contexto com `select` em `ctx.Done()`.
- `context.Canceled` x `context.DeadlineExceeded` com `errors.Is`.

## Analogia

- **Mutex** = a **chave do banheiro** de um posto de gasolina: só uma
  pessoa entra por vez; quem chega espera a chave voltar. `defer Unlock()`
  é a regra "devolva a chave ao sair, sempre".
- **Atomic** = a **catraca** do metrô: conta pessoas uma a uma sem precisar
  de um porteiro (lock) - mas só serve para coisas simples, como contar.
- **Once** = **inaugurar** um prédio: corta-se a fita uma vez só, não
  importa quantas autoridades apareçam.
- **Context** = o **rádio do chefe de obra**: todo mundo que trabalha na
  tarefa ouve o mesmo rádio. Quando o chefe diz "**parem, acabou o
  horário**" (timeout) ou "**parem, mudou o plano**" (cancel), todas as
  equipes largam o que estão fazendo. O contexto é passado como **primeiro
  parâmetro** de cada função da cadeia, como o rádio passado de mão em mão.

## Conceitos

```mermaid
sequenceDiagram
    participant M as "main"
    participant C as "ctx (WithTimeout 120ms)"
    participant D as "Deploy(ctx, 5 steps, 50ms)"
    M->>C: context.WithTimeout(..., 120ms)
    M->>D: Deploy(ctx, ...)
    D->>D: passo 1 (50ms)
    D->>D: passo 2 (100ms)
    C-->>D: ctx.Done() fecha em 120ms
    D-->>M: completed=2, err=context deadline exceeded
    M->>C: defer cancel() libera os recursos
```

O diagrama é o fim da `main` em [`main.go`](main.go). O teste
`TestDeployTimeout` reproduz o cenário sem depender de valores exatos.

### Mutex

```go
type RequestCounter struct {
	mu     sync.Mutex
	counts map[string]int
}

func (c *RequestCounter) Inc(path string) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.counts[path]++
}
```

Maps não suportam escrita concorrente; sem o mutex, o runtime pode abortar
com `fatal error: concurrent map writes`. Uma struct com `sync.Mutex` não
deve ser copiada - por isso os métodos usam receptor por ponteiro
([pacote `sync`](https://pkg.go.dev/sync#Mutex)).

### Atomic e Once

- `atomic.Int64` (e `Int32`, `Bool`, ...) faz operações indivisíveis:
  `total.Add(1)`, `total.Load()` ([pacote `sync/atomic`](https://pkg.go.dev/sync/atomic)).
- `once.Do(f)` executa `f` uma única vez, mesmo com várias goroutines
  chamando ao mesmo tempo ([`sync.Once`](https://pkg.go.dev/sync#Once)).

### Context

| Função | Quando usar |
|---|---|
| `context.Background()` | a raiz, normalmente na `main` |
| `context.WithCancel(parent)` | cancelar manualmente (por exemplo, quando o usuário aperta Ctrl+C) |
| `context.WithTimeout(parent, d)` | cancelar sozinho depois de `d` |
| `signal.NotifyContext(parent, os.Interrupt, ...)` | cancelar ao receber um sinal do SO (lição 16) |
| `t.Context()` (Go 1.24+) | nos testes: cancelado quando o teste termina |

Regras do [blog oficial](https://go.dev/blog/context) e da documentação do
pacote: passe o `ctx` como **primeiro** parâmetro, não guarde contexto em
structs e **sempre** chame o `cancel` devolvido (normalmente com `defer`).

## Código

- [`main.go`](main.go) - `RequestCounter` (mutex), `CountConcurrently`
  (atomic), `Config` (once) e `Deploy` (respeita o contexto).
- [`main_test.go`](main_test.go) - testes concorrentes (rode com `-race`) e
  os três cenários do `Deploy`: completa, cancelado e timeout.

## Executar

```bash
cd lessons
go run ./13_sync_context
```

```text
/healthz requests: 100
atomic total: 1000
config loads: 1
finished all 5 steps: false
error: deploy interrupted: context deadline exceeded
```

## Testes

```bash
cd lessons
go test -race -v ./13_sync_context
```

Experimente remover o `c.mu.Lock()`/`Unlock()` de `Inc` e rodar de novo
com `-race`: o detector aponta as linhas envolvidas na corrida. Desfaça a
mudança depois.

## Exercícios

1. Troque o `sync.Mutex` por `sync.RWMutex` e use `RLock` em `Get`. Quando
   isso compensa?
2. Faça `Deploy` aceitar uma função de progresso `func(step int)` e teste
   que ela é chamada a cada passo.
3. Crie um contexto com `context.WithValue` para carregar um "request ID" e
   leia a documentação sobre quando **não** usar valores em contexto.

## Erros comuns

| Mensagem ou sintoma | Causa | Correção |
|---|---|---|
| `fatal error: concurrent map writes` | várias goroutines escrevendo em um map sem lock | `sync.Mutex` (ou `sync.Map` em casos específicos) |
| `WARNING: DATA RACE` (com `-race`) | acesso concorrente sem sincronização | mutex, atomic ou channels |
| `go vet`: `Get passes lock by value: ... contains sync.Mutex` | copiou uma struct que contém um `sync.Mutex` | use ponteiro (`*T`) |
| `go vet`: `the cancel function returned by context.WithTimeout should be called, not discarded, to avoid a context leak` | ignorou o `cancel` | `ctx, cancel := ...; defer cancel()` |
| operação não para com o timeout | a função não verifica `ctx.Done()` | use `select` com `ctx.Done()` ou funções que recebem `ctx` |

## Referências

- [A Tour of Go - sync.Mutex](https://go.dev/tour/concurrency/9)
- [Pacote `sync`](https://pkg.go.dev/sync) e [pacote `sync/atomic`](https://pkg.go.dev/sync/atomic)
- [Pacote `context`](https://pkg.go.dev/context)
- [Blog: Go Concurrency Patterns: Context](https://go.dev/blog/context)
- [Data Race Detector](https://go.dev/doc/articles/race_detector)
- [The Go Memory Model](https://go.dev/ref/mem)
