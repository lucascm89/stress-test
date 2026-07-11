# Stress Test CLI

CLI em Go para realizar testes de carga em serviços web.

A aplicação recebe uma URL, o número total de requisições e o nível de concorrência. Ao final da execução, exibe um relatório com tempo total, quantidade total de requests, quantidade de respostas HTTP 200 e distribuição dos demais status codes.

## Tecnologias

* Go
* Docker

## Parâmetros

A aplicação aceita os seguintes parâmetros via linha de comando:

| Parâmetro       | Obrigatório | Descrição                                        |
| --------------- | ----------: | ------------------------------------------------ |
| `--url`         |         Sim | URL do serviço que será testado                  |
| `--requests`    |         Sim | Número total de requisições que serão executadas |
| `--concurrency` |         Sim | Número de chamadas simultâneas                   |

Exemplo:

```bash
--url=http://google.com --requests=1000 --concurrency=10
```

## Como executar localmente

Na raiz do projeto, execute:

```bash
go run ./cmd/stress-test --url=http://example.com --requests=100 --concurrency=10
```

## Como rodar os testes

```bash
go test ./...
```

## Como buildar a imagem Docker

Na raiz do projeto, execute:

```bash
docker build -t stress-test .
```

## Como executar via Docker

Formato exigido pelo desafio:

```bash
docker run stress-test --url=http://google.com --requests=1000 --concurrency=10
```

Exemplo com menor volume de requisições:

```bash
docker run --rm stress-test --url=http://example.com --requests=100 --concurrency=10
```

## Exemplo de saída

```text
Starting stress test...
URL: http://example.com
Total requests: 100
Concurrency: 10

Stress Test Report
------------------
URL: http://example.com
Concurrency: 10
Total time: 1.234s
Total requests: 100
Requests with HTTP 200: 100

Status code distribution:
200: 100
```

Dependendo da URL testada, podem aparecer outros status HTTP, como `301`, `403`, `404` ou `500`.

## Relatório gerado

Ao final da execução, a CLI apresenta:

* Tempo total gasto na execução.
* Quantidade total de requests realizadas.
* Quantidade de requests com status HTTP 200.
* Distribuição dos demais códigos de status HTTP.

Exemplo:

```text
Status code distribution:
200: 95
301: 5
```

## Observações

A aplicação executa exatamente o número total de requisições informado em `--requests`.

O parâmetro `--concurrency` define quantas requisições podem ser executadas simultaneamente.

Caso `--concurrency` seja maior que `--requests`, a aplicação ajusta automaticamente a concorrência para o total de requisições, evitando workers desnecessários.

## Estrutura do projeto

```text
stress-test
├── cmd
│   └── stress-test
│       └── main.go
├── internal
│   ├── cli
│   │   ├── params.go
│   │   └── params_test.go
│   ├── report
│   │   └── printer.go
│   └── tester
│       ├── result.go
│       ├── runner.go
│       └── runner_test.go
├── Dockerfile
├── README.md
├── go.mod
└── go.sum
```

## Comandos principais

Build da imagem:

```bash
docker build -t stress-test .
```

Execução:

```bash
docker run stress-test --url=http://google.com --requests=1000 --concurrency=10
```

Testes:

```bash
go test ./...
```
