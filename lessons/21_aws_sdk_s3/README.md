<!-- TOC -->

- [Lição 21 - AWS SDK for Go v2 (S3)](#lição-21---aws-sdk-for-go-v2-s3)
  - [Visão geral](#visão-geral)
  - [O que você vai aprender](#o-que-você-vai-aprender)
  - [Analogia](#analogia)
  - [Conceitos](#conceitos)
    - [Configuração e endpoint](#configuração-e-endpoint)
    - [Path-style x virtual-hosted](#path-style-x-virtual-hosted)
    - [Paginação](#paginação)
    - [Testando sem a AWS](#testando-sem-a-aws)
  - [Código](#código)
  - [Executar](#executar)
    - [Com o floci (local e gratuito)](#com-o-floci-local-e-gratuito)
    - [Na AWS real (opcional, pode gerar custo)](#na-aws-real-opcional-pode-gerar-custo)
  - [Uso no dia a dia](#uso-no-dia-a-dia)
  - [Testes](#testes)
  - [Exercícios](#exercícios)
  - [Erros comuns](#erros-comuns)
  - [Referências](#referências)

<!-- TOC -->

# Lição 21 - AWS SDK for Go v2 (S3)

## Visão geral

Para um *cloud architect*, Go fala diretamente com as APIs dos provedores.
Nesta lição você usa o [AWS SDK for Go v2](https://docs.aws.amazon.com/sdk-for-go/v2/developer-guide/welcome.html)
para criar um bucket, enviar um arquivo e gerar um **relatório de todos os
buckets** com a quantidade de objetos e o tamanho total - a base de
scripts de inventário e de custo. Tudo roda **de graça e sem conta AWS**
contra o [floci](https://floci.io), um emulador local da AWS, e funciona
igual na AWS de verdade.

## O que você vai aprender

- Carregar credenciais e região com `config.LoadDefaultConfig` (a mesma cadeia do AWS CLI).
- Criar um cliente S3 e chamar `ListBuckets`, `CreateBucket`, `PutObject`.
- **Paginação** com `s3.NewListObjectsV2Paginator` (a API devolve no máximo 1.000 chaves por chamada).
- Apontar o SDK para um emulador com `AWS_ENDPOINT_URL` e usar endereçamento *path-style*.
- Testar código que usa a AWS **sem rede**: uma interface pequena + um *fake* em memória.

## Analogia

- O **SDK** é o **controle remoto oficial** da AWS: em vez de você montar
  requisições HTTP assinadas na mão, aperta botões (`ListBuckets`,
  `PutObject`) e o SDK cuida de assinatura, novas tentativas e formato.
- A **cadeia de credenciais** é o **molho de chaves** que o SDK procura em
  ordem: variáveis de ambiente, `~/.aws/config` e `~/.aws/credentials`,
  SSO, papel IAM da instância ou do container... usa a primeira que achar.
- A **paginação** é ler um **livro capítulo por capítulo**: a API entrega
  até 1.000 objetos por vez com um marcador de "continue daqui"; o
  *paginator* vira as páginas para você.
- O **floci** é um **simulador de voo**: você treina todas as manobras sem
  gastar combustível nem arriscar o avião (a conta de verdade).
- A **interface `S3API` + fake** é o **manequim de testes de colisão**: o
  teste não precisa de um avião real para verificar se o cinto funciona.

## Conceitos

```mermaid
flowchart LR
    subgraph prog["aws_sdk_s3 (seu programa)"]
        run["run()"] --> api{{"interface S3API"}}
    end
    api -.->|"em produção: *s3.Client"| sdk["AWS SDK for Go v2"]
    api -.->|"nos testes: fakeS3 (memória)"| fake["sem rede, sem custo"]
    cfg["config.LoadDefaultConfig<br/>env, ~/.aws, SSO, IAM role"] --> sdk
    sdk -->|"AWS_ENDPOINT_URL definida"| floci["floci<br/>http://localhost:4566"]
    sdk -->|"sem AWS_ENDPOINT_URL"| aws["Amazon S3 (real)"]
```

### Configuração e endpoint

`config.LoadDefaultConfig(ctx)` lê região e credenciais das fontes padrão
([Configure the SDK](https://docs.aws.amazon.com/sdk-for-go/v2/developer-guide/configure-gosdk.html)).
A variável `AWS_ENDPOINT_URL` (e a específica `AWS_ENDPOINT_URL_S3`)
redireciona as chamadas para outro endpoint; o SDK for Go v2 está na lista
de SDKs que suportam esse recurso no
[AWS SDKs and Tools Reference Guide](https://docs.aws.amazon.com/sdkref/latest/guide/feature-ss-endpoints.html).

### Path-style x virtual-hosted

Por padrão o SDK usa o endereçamento *virtual-hosted*
(`http://<bucket>.localhost:4566/...`). Ao testar esta lição com o floci
2.1.0 nesta máquina (Ubuntu 22.04), o nome `<bucket>.localhost` **não
resolveu** no DNS e a chamada falhou com `dial tcp: lookup
learning-go-dev-s3-demo.localhost ... no such host`. Com `-path-style`
(`o.UsePathStyle = true`, endereço `http://localhost:4566/<bucket>/...`)
funcionou. Na AWS real, não use `-path-style`.

### Paginação

```go
pages := s3.NewListObjectsV2Paginator(client, &s3.ListObjectsV2Input{Bucket: b.Name})
for pages.HasMorePages() {
	page, err := pages.NextPage(ctx)
	// ...
}
```

O `fakeS3` do teste devolve só **2** objetos por página, para que o
paginador seja exercitado de verdade com apenas 5 objetos.

### Testando sem a AWS

`S3API` declara só os métodos usados (mais `s3.ListObjectsV2APIClient`,
exigido pelo paginador). Em produção você passa o `*s3.Client`; no teste,
o `fakeS3`. É a abordagem descrita no guia
[Unit Testing with the AWS SDK for Go v2](https://docs.aws.amazon.com/sdk-for-go/v2/developer-guide/unit-testing.html) -
e a mesma ideia de interfaces da [lição 07](../07_interfaces/README.md).

## Código

- [`main.go`](main.go) - `S3API`, `BucketReport` (paginação), `Upload`,
  `NewClient` (com `UsePathStyle`) e `run` (flags `-create-bucket`,
  `-bucket`, `-put`, `-path-style`).
- [`main_test.go`](main_test.go) - `fakeS3` em memória com paginação real,
  erros (`AccessDenied`, `NoSuchBucket`), e `NewClient` com
  `t.Setenv`.

Dependências (versões mais recentes quando a lição foi escrita):
`github.com/aws/aws-sdk-go-v2/config` v1.33.6 e
`github.com/aws/aws-sdk-go-v2/service/s3` v1.114.0 - veja
[`../go.mod`](../go.mod).

## Executar

### Com o floci (local e gratuito)

1. Suba o floci (precisa de Docker; o S3 não precisa do socket do Docker
   que o guia do floci monta para outros serviços):

   ```bash
   docker run --rm -d --name learning-go-floci -p 4566:4566 floci/floci:latest
   curl -s localhost:4566/_floci/health | jq -r .version    # 2.1.0 quando testado
   ```

   Se a porta 4566 já estiver em uso (por exemplo, por outro floci), troque
   para `-p 4577:4566` e use `http://localhost:4577` abaixo.

2. Aponte o SDK (e o AWS CLI) para o floci, no mesmo terminal:

   ```bash
   export AWS_ENDPOINT_URL=http://localhost:4566 AWS_ACCESS_KEY_ID=test AWS_SECRET_ACCESS_KEY=test AWS_REGION=us-east-1
   ```

3. Rode a lição:

   ```bash
   cd lessons
   go run ./21_aws_sdk_s3 -path-style -create-bucket learning-go-dev-s3-demo
   # created bucket learning-go-dev-s3-demo
   go run ./21_aws_sdk_s3 -path-style -bucket learning-go-dev-s3-demo -put go.mod
   # uploaded s3://learning-go-dev-s3-demo/go.mod
   go run ./21_aws_sdk_s3 -path-style
   # BUCKET                   OBJECTS  BYTES
   # learning-go-dev-s3-demo  1        1808
   aws s3 ls s3://learning-go-dev-s3-demo/       # confira com o AWS CLI (opcional)
   ```

   O tamanho do `go.mod` muda conforme as dependências.

4. Limpe:

   ```bash
   aws s3 rb s3://learning-go-dev-s3-demo --force   # ou apenas pare o container:
   docker stop learning-go-floci                     # --rm apaga o container e os dados
   ```

### Na AWS real (opcional, pode gerar custo)

Use um perfil com permissão de S3 em uma conta de testes, **sem**
`AWS_ENDPOINT_URL` e **sem** `-path-style`:

```bash
unset AWS_ENDPOINT_URL AWS_ACCESS_KEY_ID AWS_SECRET_ACCESS_KEY
export AWS_PROFILE=<seu-perfil> AWS_REGION=<sua-regiao>
go run ./21_aws_sdk_s3          # só leitura: lista os buckets
```

Nomes de bucket são globais na AWS: escolha um nome único para
`-create-bucket` e apague o bucket depois. Armazenamento e requisições do
S3 são cobrados conforme a
[tabela de preços do Amazon S3](https://aws.amazon.com/s3/pricing/).

## Uso no dia a dia

- **Inventário e custo**: buckets sem tags, buckets vazios, tamanho por
  bucket, objetos antigos - a mesma estrutura serve para EC2, RDS, IAM...
- **Automação de operações**: rotacionar arquivos, aplicar tags em massa,
  verificar criptografia e bloqueio de acesso público.
- **Ferramentas multi-conta** combinando esta lição com a concorrência
  limitada da lição 19 (as APIs da AWS têm limites de requisições).
- Para provisionar infraestrutura de forma declarativa, use IaC (Terraform,
  CloudFormation/CDK, Pulumi); use o SDK para **consultar, auditar e operar**.

## Testes

```bash
cd lessons
go test -race -v ./21_aws_sdk_s3     # não acessa rede nem precisa de credenciais
```

## Exercícios

1. Adicione ao relatório a data do objeto mais recente de cada bucket
   (`obj.LastModified`).
2. Adicione `-prefix logs/` para contar só objetos com um prefixo
   (`ListObjectsV2Input.Prefix`) e um caso no `fakeS3`.
3. Gere o relatório dos buckets em paralelo com `errgroup.SetLimit(4)`
   (lição 19) e mantenha a ordem do resultado.

## Erros comuns

| Mensagem ou sintoma | Causa | Correção |
|---|---|---|
| `dial tcp: lookup <bucket>.localhost ...: no such host` | endereçamento virtual-hosted contra um emulador local | `-path-style` (`UsePathStyle = true`) |
| `failed to refresh cached credentials` / `no EC2 IMDS role found` | nenhuma credencial encontrada na cadeia | exporte as variáveis, use `AWS_PROFILE` ou `aws sso login` |
| `api error AccessDenied` | o papel/usuário não tem a permissão IAM | conceda o mínimo necessário (`s3:ListAllMyBuckets`, `s3:ListBucket`, `s3:PutObject`) |
| relatório com no máximo 1.000 objetos | uma única chamada a `ListObjectsV2` | use o paginador |
| chamadas indo para a AWS real sem querer | `AWS_ENDPOINT_URL` não definida neste terminal | confira com `env \| grep AWS_` antes de rodar |

## Referências

- [AWS SDK for Go v2 - Developer Guide](https://docs.aws.amazon.com/sdk-for-go/v2/developer-guide/welcome.html)
- [Get started with the AWS SDK for Go v2](https://docs.aws.amazon.com/sdk-for-go/v2/developer-guide/getting-started.html)
- [Configure the SDK](https://docs.aws.amazon.com/sdk-for-go/v2/developer-guide/configure-gosdk.html)
- [Unit Testing with the AWS SDK for Go v2](https://docs.aws.amazon.com/sdk-for-go/v2/developer-guide/unit-testing.html)
- [Pacote `service/s3`](https://pkg.go.dev/github.com/aws/aws-sdk-go-v2/service/s3)
- [AWS SDKs and Tools: Service-specific endpoints](https://docs.aws.amazon.com/sdkref/latest/guide/feature-ss-endpoints.html)
- [floci](https://floci.io) e [floci no GitHub](https://github.com/floci-io/floci)
