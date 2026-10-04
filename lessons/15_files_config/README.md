<!-- TOC -->

- [Lição 15 - Arquivos, YAML e JSON](#lição-15---arquivos-yaml-e-json)
  - [Visão geral](#visão-geral)
  - [O que você vai aprender](#o-que-você-vai-aprender)
  - [Analogia](#analogia)
  - [Conceitos](#conceitos)
    - [Struct tags](#struct-tags)
    - [Qual biblioteca YAML?](#qual-biblioteca-yaml)
    - [Gravação atômica](#gravação-atômica)
  - [Código](#código)
  - [Executar](#executar)
  - [Uso no dia a dia](#uso-no-dia-a-dia)
  - [Testes](#testes)
  - [Exercícios](#exercícios)
  - [Erros comuns](#erros-comuns)
  - [Referências](#referências)

<!-- TOC -->

# Lição 15 - Arquivos, YAML e JSON

## Visão geral

Infraestrutura é, em boa parte, **arquivos de configuração**: manifests
YAML do Kubernetes, `values.yaml` do Helm, saídas JSON do `aws` e do
`terraform`. Nesta lição você lê um arquivo YAML para uma struct, aplica
valores padrão, valida, converte para JSON, grava um arquivo de forma
**atômica** e percorre um diretório procurando arquivos grandes - tarefas
que aparecem toda semana em automação.

## O que você vai aprender

- Ler e gravar arquivos com `os.ReadFile`, `os.CreateTemp`, `os.Rename`.
- *Struct tags* (`yaml:"name" json:"name,omitempty"`).
- Decodificar YAML com `go.yaml.in/yaml/v3` (sua primeira dependência externa).
- Codificar JSON com `encoding/json`.
- Gravação atômica: arquivo temporário + `rename`.
- Percorrer diretórios com `filepath.WalkDir` e pular pastas sem permissão.
- A pasta `testdata/`, que o `go` ignora mas os testes enxergam.

## Analogia

- **Struct tags** são as **etiquetas de tradução** coladas em cada campo:
  "em YAML este campo se chama `name`, em JSON também, e se estiver vazio
  pode omitir". O decodificador lê a etiqueta para saber onde colocar cada
  valor.
- **Gravação atômica** é **trocar o pneu com o carro parado no
  acostamento**: você monta o pneu novo inteiro ao lado (arquivo
  temporário) e só então faz a troca em um único movimento (`rename`).
  Quem olhar o carro vê o pneu velho ou o novo - **nunca meio pneu**.
  Gravar direto no arquivo final é trocar o pneu com o carro andando: se o
  processo cair no meio, sobra um arquivo pela metade.
- **`WalkDir`** é o **inspetor** que passa por todas as salas de um prédio
  anotando o que encontra, e pula as salas trancadas em vez de desistir da
  inspeção.

## Conceitos

```mermaid
flowchart LR
    yamlf["testdata/app.yaml"] -->|"os.ReadFile"| bytes["[]byte"]
    bytes -->|"yaml.Unmarshal"| cfg["Config (struct)"]
    cfg -->|"padrões + validação"| valid["Config válido"]
    valid -->|"json.MarshalIndent"| json["JSON em stdout"]
    valid -.->|"WriteFileAtomic"| tmp[".tmp-123 (mesmo diretório)"]
    tmp -->|"os.Rename (atômico)"| final["arquivo final"]
```

### Struct tags

```go
type Config struct {
	Name     string            `yaml:"name" json:"name"`
	Replicas int               `yaml:"replicas" json:"replicas"`
	Ports    []int             `yaml:"ports" json:"ports,omitempty"`
	Tags     map[string]string `yaml:"tags" json:"tags,omitempty"`
}
```

Só campos **exportados** (maiúscula) são lidos e escritos pelos
codificadores ([blog: JSON and Go](https://go.dev/blog/json)). Um campo do
arquivo sem correspondente na struct é ignorado; um campo da struct ausente
no arquivo fica com o valor zero - por isso a função aplica padrões depois
de decodificar.

### Qual biblioteca YAML?

A biblioteca padrão de Go não tem YAML. O projeto histórico
`gopkg.in/yaml.v3` foi marcado como não mantido pelo autor em abril de 2025
e a manutenção passou para a organização YAML, em
[github.com/yaml/go-yaml](https://github.com/yaml/go-yaml). Segundo o README
desse projeto, as versões v1 a v3 ficam congeladas (só correções de
segurança) e o desenvolvimento novo acontece na v4. Quando esta lição foi
escrita (outubro de 2026) a v4 ainda estava em *release candidate*
(`v4.0.0-rc.6`), então a lição usa a versão estável `go.yaml.in/yaml/v3
v3.0.5`. Confira o estado atual antes de escolher.

### Gravação atômica

`os.Rename` substitui o destino de uma vez quando origem e destino estão no
**mesmo sistema de arquivos** - por isso o temporário é criado no mesmo
diretório do destino (`os.CreateTemp(filepath.Dir(path), ".tmp-*")`).
Veja [`os.Rename`](https://pkg.go.dev/os#Rename) e
[`os.CreateTemp`](https://pkg.go.dev/os#CreateTemp).

## Código

- [`main.go`](main.go) - `LoadConfig`, `ToJSON`, `WriteFileAtomic`,
  `FindLargeFiles` e a `run` com as flags `-scan` e `-min-size`.
- [`testdata/app.yaml`](testdata/app.yaml) - o arquivo de exemplo.
- [`main_test.go`](main_test.go) - testa padrões, YAML inválido, tipo
  errado, arquivo inexistente (`fs.ErrNotExist`), permissões da gravação
  atômica e a busca em diretórios criados com `t.TempDir()`.

## Executar

```bash
cd lessons
go run ./15_files_config 15_files_config/testdata/app.yaml
```

```json
{
  "name": "billing-api",
  "environment": "dev",
  "replicas": 2,
  "ports": [
    8080,
    9090
  ],
  "tags": {
    "CostCenter": "1234",
    "Team": "platform"
  }
}
```

Arquivos com 10 MiB ou mais em `/var/log` (pastas sem permissão são
puladas):

```bash
go run ./15_files_config -scan /var/log -min-size 10485760
```

## Uso no dia a dia

- **Validar** arquivos de configuração no CI antes do deploy (campos
  obrigatórios, ambientes permitidos, limites de réplicas).
- **Converter** entre formatos (YAML ↔ JSON) para alimentar outras
  ferramentas.
- **Gerar** arquivos (inventários, `.env`, configs de agentes) com gravação
  atômica, para que um agente lendo o arquivo nunca pegue conteúdo pela
  metade.
- **Limpeza de disco**: achar logs, dumps e backups grandes ou antigos.

## Testes

```bash
cd lessons
go test -v ./15_files_config
```

## Exercícios

1. Adicione `-older-than 720h` ao modo `-scan` para listar só arquivos
   modificados há mais de 30 dias (`info.ModTime()`).
2. Rejeite campos desconhecidos no YAML: leia a documentação de
   `yaml.Decoder` e do método `KnownFields` em
   [pkg.go.dev/go.yaml.in/yaml/v3](https://pkg.go.dev/go.yaml.in/yaml/v3).
3. Faça a ferramenta aceitar `-output yaml` e imprimir o config de volta em
   YAML com `yaml.Marshal`.

## Erros comuns

| Sintoma | Causa | Correção |
|---|---|---|
| campo sempre vazio depois do `Unmarshal` | campo não exportado (minúsculo) ou tag com nome diferente do arquivo | exporte o campo e confira a tag |
| `` yaml: unmarshal errors: line 2: cannot unmarshal !!str `many` into int `` | tipo do arquivo não bate com o da struct (`replicas: many`) | corrija o arquivo ou o tipo |
| arquivo de configuração corrompido após uma queda | gravação direta no arquivo final | grave em temporário e faça `os.Rename` |
| `WalkDir` para no primeiro erro de permissão | a função de callback retornou o erro | retorne `fs.SkipDir` para pastas sem permissão |
| `invalid cross-device link` no `os.Rename` | temporário em outro sistema de arquivos (ex.: `/tmp`) | crie o temporário no mesmo diretório do destino |

## Referências

- [Pacote `os`](https://pkg.go.dev/os) (`ReadFile`, `CreateTemp`, `Rename`)
- [`filepath.WalkDir`](https://pkg.go.dev/path/filepath#WalkDir)
- [Pacote `encoding/json`](https://pkg.go.dev/encoding/json) e [blog: JSON and Go](https://go.dev/blog/json)
- [go.yaml.in/yaml/v3](https://pkg.go.dev/go.yaml.in/yaml/v3) e [github.com/yaml/go-yaml](https://github.com/yaml/go-yaml)
- [go command - Package lists and patterns (pastas `testdata` ignoradas)](https://pkg.go.dev/cmd/go#hdr-Package_lists_and_patterns)
