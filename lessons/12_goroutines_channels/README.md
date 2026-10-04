<!-- TOC -->

- [Lição 12 - Goroutines e channels](#lição-12---goroutines-e-channels)
  - [Visão geral](#visão-geral)
  - [O que você vai aprender](#o-que-você-vai-aprender)
  - [Analogia](#analogia)
  - [Conceitos](#conceitos)
    - [Goroutines e `WaitGroup`](#goroutines-e-waitgroup)
    - [Channels](#channels)
    - [`select`](#select)
  - [Código](#código)
  - [Executar](#executar)
  - [Testes](#testes)
  - [Exercícios](#exercícios)
  - [Erros comuns](#erros-comuns)
  - [Referências](#referências)

<!-- TOC -->

# Lição 12 - Goroutines e channels

<img src="../../docs/images/gopher-run.png" alt="Gopher correndo" width="110" align="right">

## Visão geral

Concorrência é o ponto forte de Go e o motivo de ele estar em tantas
ferramentas de infraestrutura: verificar 500 servidores um por um leva
minutos; verificar todos ao mesmo tempo leva segundos. Uma **goroutine** é
uma função rodando de forma concorrente, muito mais leve que uma thread do
sistema operacional. **Channels** são os canos por onde as goroutines
conversam com segurança.

> "Do not communicate by sharing memory; instead, share memory by
> communicating." - [Effective Go](https://go.dev/doc/effective_go#sharing)

## O que você vai aprender

- Iniciar goroutines com `go f()` e esperar por elas com `sync.WaitGroup` (`wg.Go`, Go 1.25+).
- Channels sem buffer e com buffer; enviar, receber e **fechar**.
- `for v := range ch` e quem é responsável por fechar o channel.
- *Pipelines*: estágios ligados por channels.
- `select` com *timeout* (`time.After`).
- *Worker pool*: N trabalhadores consumindo uma fila de tarefas.
- O detector de corridas: `go test -race`.

## Analogia

Pense em uma **cozinha de restaurante**:

- Cada **cozinheiro** é uma goroutine: vários trabalham ao mesmo tempo.
- O **passa-pratos** entre a cozinha e o salão é um channel. Sem buffer, o
  cozinheiro **espera** um garçom pegar o prato antes de colocar outro (o
  envio bloqueia até alguém receber). Com buffer de 3, cabem 3 pratos
  esperando.
- **Fechar o channel** é o chef avisar "**acabaram os pedidos de hoje**":
  os garçons terminam de levar o que está no passa-pratos e vão embora (o
  `range` termina). Só quem **produz** (o chef) fecha - um garçom nunca
  fecha a cozinha.
- O `WaitGroup` é a **lista de presença** no fim do turno: o gerente só
  fecha o restaurante quando todos assinaram a saída.
- O `select` com timeout é o garçom que diz: "se o prato não sair em 5
  minutos, aviso o cliente".
- O **worker pool** é ter 2 cozinheiros fixos pegando comandas de um
  espeto, em vez de contratar um cozinheiro novo por comanda.

## Conceitos

```mermaid
flowchart LR
    jobs[["jobCh (buffer)<br/>b.log, a.log, c.log"]]
    main1["main: envia as tarefas<br/>e fecha jobCh"] --> jobs
    jobs --> w1["worker 1<br/>(goroutine)"]
    jobs --> w2["worker 2<br/>(goroutine)"]
    w1 --> results[["resultCh"]]
    w2 --> results
    results --> main2["main: wg.Wait(),<br/>fecha resultCh e coleta"]
```

O diagrama é a função `WorkerPool` de [`main.go`](main.go).

### Goroutines e `WaitGroup`

```go
var wg sync.WaitGroup
for i, host := range hosts {
	wg.Go(func() { results[i] = check(host) }) // Go 1.25+: Add(1) + go + Done()
}
wg.Wait()
```

Cada goroutine escreve só na **sua** posição de `results`, então não há
disputa pelo mesmo dado. Se duas goroutines escrevessem na mesma variável,
seria uma *data race* - tema da [lição 13](../13_sync_context/README.md).

### Channels

| Operação | Código | Observação |
|---|---|---|
| criar sem buffer | `make(chan int)` | envio espera um receptor |
| criar com buffer | `make(chan string, 10)` | envio só espera se o buffer estiver cheio |
| enviar / receber | `ch <- v` / `v := <-ch` | |
| fechar | `close(ch)` | só quem envia fecha; receber de um channel fechado devolve o valor zero |
| iterar | `for v := range ch` | termina quando o channel é fechado |
| só leitura / só escrita | `<-chan int` / `chan<- int` | o compilador impede o uso errado |

### `select`

`select` espera várias operações de channel e executa a primeira que
ficar pronta ([spec - Select statements](https://go.dev/ref/spec#Select_statements)).
Com `time.After` vira um timeout:

```go
select {
case v := <-ch:
	return v, nil
case <-time.After(timeout):
	return "", fmt.Errorf("timed out after %s", timeout)
}
```

## Código

- [`main.go`](main.go) - `CheckAll` (uma goroutine por host), `Generate` e
  `Square` (pipeline), `WaitFor` (select + timeout) e `WorkerPool`.
- [`main_test.go`](main_test.go) - usa `atomic.Int32` para contar chamadas
  feitas por várias goroutines.

## Executar

```bash
cd lessons
go run ./12_goroutines_channels
```

```text
results [true true false], faster than sequential: true
squares: [1 4 9 16]
error: timed out after 50ms
[A.LOG B.LOG C.LOG]
```

As três verificações de 100 ms rodam ao mesmo tempo e terminam em ~100 ms,
não em 300 ms.

## Testes

```bash
cd lessons
go test -race -v ./12_goroutines_channels
```

O `-race` instrumenta o binário para detectar acessos concorrentes sem
sincronização. Ele exige cgo e, fora do macOS, um compilador C instalado, e
pode aumentar o uso de memória em 5-10x e o tempo de execução em 2-20x
([Data Race Detector](https://go.dev/doc/articles/race_detector)) - por
isso é usado em testes e CI, não em produção.

## Exercícios

1. Mude `CheckAll` para receber um `limit` e nunca rodar mais de `limit`
   verificações ao mesmo tempo (dica: um channel com buffer como
   semáforo). Compare com a lição 19, que usa `errgroup.SetLimit`.
2. Adicione um terceiro estágio ao pipeline que descarte números ímpares.
3. Remova o `close(jobCh)` do `WorkerPool` e rode: explique o erro.

## Erros comuns

| Mensagem ou sintoma | Causa | Correção |
|---|---|---|
| `fatal error: all goroutines are asleep - deadlock!` | enviou em um channel sem buffer sem ninguém recebendo (ou esqueceu de fechar um channel usado em `range`) | receba em outra goroutine, use buffer ou feche o channel |
| `panic: send on closed channel` | enviou depois de fechar | só o produtor fecha, e só depois do último envio |
| `panic: close of closed channel` | fechou duas vezes | uma única goroutine dona do channel fecha |
| `main` termina antes das goroutines | não esperou por elas | `sync.WaitGroup` ou um channel de "terminei" |
| goroutines que nunca terminam (*leak*) | ficam bloqueadas em um channel para sempre | garanta uma saída: fechar o channel ou cancelar um `context` (lição 13) |

## Referências

- [A Tour of Go - Concurrency](https://go.dev/tour/concurrency/1)
- [Effective Go - Concurrency](https://go.dev/doc/effective_go#concurrency)
- [Blog: Go Concurrency Patterns: Pipelines and cancellation](https://go.dev/blog/pipelines)
- [`sync.WaitGroup.Go`](https://pkg.go.dev/sync#WaitGroup.Go)
- [Especificação: Select statements](https://go.dev/ref/spec#Select_statements)
- [Data Race Detector](https://go.dev/doc/articles/race_detector)
- Ilustração do gopher: Renée French, licença [CC BY 4.0](https://go.dev/doc/faq#gopher)
