<!-- TOC -->

- [Glossário](#glossário)
  - [Termos da linguagem](#termos-da-linguagem)
  - [Termos de ferramentas](#termos-de-ferramentas)
  - [Termos de DevOps e Cloud](#termos-de-devops-e-cloud)

<!-- TOC -->

# Glossário

## Termos da linguagem

| Termo | Significado | Lição |
|---|---|---|
| **pacote** (*package*) | pasta com arquivos `.go` que declaram o mesmo `package`; unidade de importação | 01, 09 |
| **módulo** (*module*) | conjunto de pacotes versionados juntos, descrito por um `go.mod` | 09 |
| **exportado** | identificador que começa com letra maiúscula; visível para outros pacotes | 09 |
| **valor zero** | valor inicial de uma variável sem atribuição (`0`, `""`, `false`, `nil`) | 02 |
| **slice** | visão de tamanho variável sobre um array (`[]T`), com `len` e `cap` | 05 |
| **map** | tabela chave → valor (`map[K]V`), sem ordem garantida | 05 |
| **struct** | tipo que agrupa campos nomeados | 06 |
| **método** | função com um receptor (`func (s *Server) Start()`) | 06 |
| **receptor por ponteiro** | método que recebe `*T` e pode alterar o valor original | 06 |
| **embedding** | incluir um tipo dentro de outro sem nome de campo; promove campos e métodos | 06 |
| **interface** | conjunto de métodos; satisfeita implicitamente por qualquer tipo que os tenha | 07 |
| **`any`** | apelido de `interface{}`: aceita qualquer valor | 07 |
| **type assertion** | `v, ok := x.(T)`: recupera o tipo concreto de uma interface | 07 |
| **erro sentinela** | valor de erro de pacote comparado com `errors.Is` (ex.: `fs.ErrNotExist`) | 08 |
| **wrap** (embrulhar) | adicionar contexto a um erro mantendo a causa (`%w`) | 08 |
| **`panic` / `recover`** | interrupção para situações excepcionais / captura dentro de um `defer` | 08 |
| **`defer`** | agenda uma chamada para quando a função retornar (ordem LIFO) | 04 |
| **closure** | função que captura variáveis do escopo onde foi criada | 04 |
| **generics** | funções e tipos com parâmetros de tipo (`[T any]`) | 11 |
| **restrição** (*constraint*) | interface que limita os tipos aceitos por um parâmetro de tipo | 11 |
| **goroutine** | função executando de forma concorrente, gerenciada pelo runtime Go | 12 |
| **channel** | canal tipado para comunicação entre goroutines | 12 |
| **`select`** | espera várias operações de channel e executa a primeira pronta | 12 |
| **data race** | duas goroutines acessando a mesma memória, ao menos uma escrevendo, sem sincronização | 12, 13 |
| **mutex** | trava de exclusão mútua (`sync.Mutex`) | 13 |
| **context** | carrega prazo e sinal de cancelamento através das chamadas | 13 |

## Termos de ferramentas

| Termo | Significado | Lição |
|---|---|---|
| **`go run`** | compila em uma pasta temporária e executa | 01 |
| **`go build`** | compila e gera um binário | 01, 22 |
| **`go test`** | compila e roda testes, exemplos, benchmarks e fuzz | 10 |
| **`go vet`** | análise estática que acha erros prováveis | todas |
| **`gofmt`** | formatador oficial; todo código Go tem o mesmo estilo | todas |
| **golangci-lint** | agregador de linters (`make lint`) | - |
| **govulncheck** | verifica vulnerabilidades conhecidas no código e nas dependências | 22 |
| **teste de tabela** | lista de casos percorrida por um laço com `t.Run` | 10 |
| **fuzzing** | geração automática de entradas para achar falhas | 10 |
| **benchmark** | medida de desempenho com `testing.B` | 10 |
| **cobertura** | percentual do código executado pelos testes | 10 |
| **mise** | gerenciador de versões de ferramentas por projeto (`mise.toml`) | - |
| **cross-compilação** | compilar para outro sistema/arquitetura (`GOOS`/`GOARCH`) | 22 |
| **cgo** | integração com código C; `CGO_ENABLED=0` desliga e gera binário estático | 22 |

## Termos de DevOps e Cloud

| Termo | Significado | Lição |
|---|---|---|
| **liveness** | "o processo está vivo?" - se falhar, o orquestrador reinicia | 16 |
| **readiness** | "pode receber tráfego?" - se falhar, o orquestrador para de mandar tráfego | 16 |
| **desligamento gracioso** | parar de aceitar requisições novas e terminar as em andamento | 16 |
| **SIGTERM** | sinal que Kubernetes, ECS e systemd enviam para pedir que um processo pare | 16 |
| **log estruturado** | log com campos (JSON ou chave=valor) em vez de texto livre | 18 |
| **exporter** | programa que expõe métricas no formato do Prometheus | 20 |
| **scrape** | coleta periódica de `/metrics` pelo Prometheus | 20 |
| **gauge** | métrica que sobe e desce (ex.: tamanho de um diretório) | 20 |
| **cardinalidade** | quantidade de séries diferentes geradas pelas combinações de labels | 20 |
| **SDK** | biblioteca oficial para chamar as APIs de um provedor | 21 |
| **paginação** | API que devolve resultados em partes, com um marcador para a próxima | 21 |
| **floci** | emulador local de serviços da AWS ([floci.io](https://floci.io)) | 21 |
| **path-style / virtual-hosted** | formas de endereçar um bucket S3 na URL | 21 |
| **multi-stage build** | Dockerfile com um estágio de build e outro, menor, de execução | 22 |
| **distroless** | imagem base com só o necessário para rodar a aplicação, sem shell | 22 |
