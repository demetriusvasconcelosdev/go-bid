# Go Bid

Run a local auction API with timed listings, bid history and atomic price updates.

## Run locally

Use Go 1.25 or newer and run `go run .`. This demo accepts caller-supplied names, keeps data in memory and does not support payments or identity verification. Use fictitious data only.

```sh
curl -i http://127.0.0.1:8080/auctions -H 'Content-Type: application/json' -d '{"seller":"Ada","title":"Desk","minimum_cents":5000,"deadline":"2099-01-01T12:00:00Z"}'
```

Use the returned Location header as the auction path. POST `{"bidder":"Alex","cents":5200}` to that path followed by `/bids`. GET the auction path for the current history. The last accepted bid leads until the deadline. A matching or lower bid returns HTTP 409.

## Project structure

The domain owns bidding rules. Application services accept a clock, ID source and auction store. The memory adapter serializes writes and returns independent snapshots. The HTTP adapter maps domain errors to responses.

## Verification

Run `go test -race ./...` and `go vet ./...`. The suite includes 100 competing bids, the deadline boundary and an HTTP lifecycle.

<!-- fluxo -->
## Leilão e histórico de lances

Abra o leilão com mínimo de 5.000 centavos. Use o caminho recebido em `Location` para ofertar 5.200 e confira o histórico.

### Regras de negócio

- O vendedor e o título são obrigatórios. O mínimo deve ser positivo e o prazo deve estar no futuro.
- O vendedor não pode dar lance no próprio leilão. A comparação do nome ignora maiúsculas e minúsculas.
- Um lance deve atingir o mínimo, superar o anterior e chegar antes do encerramento. Um valor insuficiente ou repetido retorna 409.

### Fluxo HTTP verificado

| Etapa | Ação | Requisição | HTTP |
| ---: | --- | --- | ---: |
| 1 | Abrir leilão | `POST /auctions` | 201 |
| 2 | Registrar lance | `POST /auctions/{id}/bids` | 204 |
| 3 | Consultar histórico | `GET /auctions/{id}` | 200 |

### Swagger e exemplos

O [contrato OpenAPI](docs/fluxo/openapi.json) reúne as operações do exemplo e as respostas da execução local em `http://127.0.0.1:8080`.

<details>
<summary>Abrir o contrato no Swagger UI local</summary>

Na raiz do repositório, execute o comando abaixo e abra [o Swagger UI](http://127.0.0.1:8091). O contêiner serve a documentação. Inicie a aplicação separadamente para consultar as rotas. As chamadas pelo navegador dependem das permissões de origem da API.

```sh
docker run --rm -p 127.0.0.1:8091:8080 \
  -v "$PWD/docs/fluxo:/exemplos:ro" \
  -e SWAGGER_JSON=/exemplos/openapi.json swaggerapi/swagger-ui
```

</details>

**1. Swagger UI com as operações de leilão e histórico de lances**

![Swagger UI com as operações de leilão e histórico de lances](docs/fluxo/1.png)

**2. Abrir leilão no Swagger UI**

![Abrir leilão no Swagger UI](docs/fluxo/2.png)
<!-- /fluxo -->
