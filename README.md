# rinha-de-backend-2026-go

Estudo especializado em Go para a Rinha de Backend 2026.

Este repositorio nao tenta se vender como uma submissao competitiva. Ele
implementa o contrato oficial de `POST /fraud-score`, com vetorizacao real de
14 dimensoes, `k=5`, threshold fixo de `0.6` e testes executaveis, mas mantem
uma busca exata em memoria como baseline de estudo.

Fonte primaria usada para este repo:

- [API.md](https://github.com/zanfranceschi/rinha-de-backend-2026/blob/main/docs/br/API.md)
- [REGRAS_DE_DETECCAO.md](https://github.com/zanfranceschi/rinha-de-backend-2026/blob/main/docs/br/REGRAS_DE_DETECCAO.md)
- [ARQUITETURA.md](https://github.com/zanfranceschi/rinha-de-backend-2026/blob/main/docs/br/ARQUITETURA.md)
- [DATASET.md](https://github.com/zanfranceschi/rinha-de-backend-2026/blob/main/docs/br/DATASET.md)
- [AVALIACAO.md](https://github.com/zanfranceschi/rinha-de-backend-2026/blob/main/docs/br/AVALIACAO.md)
- [SUBMISSAO.md](https://github.com/zanfranceschi/rinha-de-backend-2026/blob/main/docs/br/SUBMISSAO.md)

## O que este repositorio prova hoje

- Expoe `GET /ready` e `POST /fraud-score` na porta `9999`.
- Implementa a vetorizacao oficial de 14 dimensoes, incluindo o sentinela `-1`
  para `last_transaction: null`.
- Calcula `fraud_score` com busca exata dos 5 vizinhos mais proximos e responde
  `approved = fraud_score < 0.6`.
- Carrega `normalization.json`, `mcc_risk.json` e um dataset de estudo derivado
  dos exemplos oficiais.
- Tem testes de unidade e contrato HTTP, CI, `docker-compose.yml`, load
  balancer e duas instancias de API.

## O que este repositorio nao prova

- Nao prova que a busca exata em memoria seja competitiva no dataset oficial de
  3 milhoes de vetores.
- Nao alega latencia, consumo de memoria ou score de competicao.
- Nao usa o branch `submission`, porque a edicao 2026 ja terminou e este repo e
  material de estudo/publicacao tecnica.

## Rodar em 5 minutos

Com o dataset de estudo default:

```bash
make test
go run ./cmd/rinha
curl http://localhost:9999/ready
curl -sS http://localhost:9999/fraud-score \
  -H 'Content-Type: application/json' \
  -d '{"id":"tx-1329056812","transaction":{"amount":41.12,"installments":2,"requested_at":"2026-03-11T18:45:53Z"},"customer":{"avg_amount":82.24,"tx_count_24h":3,"known_merchants":["MERC-003","MERC-016"]},"merchant":{"id":"MERC-016","mcc":"5411","avg_amount":60.25},"terminal":{"is_online":false,"card_present":true,"km_from_home":29.2331036248},"last_transaction":null}'
```

Resposta esperada do exemplo legitimo:

```json
{"approved":true,"fraud_score":0}
```

## Usar os recursos oficiais completos

Baixe os arquivos oficiais:

```bash
make fetch-official-resources
```

Rode a API apontando para `resources/official/`:

```bash
FRAUD_RESOURCES_DIR=resources/official go run ./cmd/rinha
```

Observacao importante: esse repo continua usando busca exata. Portanto, apontar
para `references.json.gz` torna o contrato mais fiel ao material oficial, mas
nao transforma este repo em uma submissao otimizada.

## Topologia de revisao

Topologia estilo Rinha para revisao tecnica local:

```bash
docker compose up --build
curl http://localhost:9999/ready
docker compose down
```

- O `docker-compose.yml` mantem `bridge`, `linux/amd64`, load balancer e duas
  APIs.
- Nao ha surface de Railway neste repo. Para esta asset, isso seria deploy
  theater: a topologia principal relevante e o `docker-compose`.

## Verificacao

```bash
make verify
make docker-config
```

## Arquitetura

- [docs/architecture.md](docs/architecture.md): boundaries de HTTP,
  vetorizacao, busca e scoring.
- [docs/competition-constraints.md](docs/competition-constraints.md): contrato
  oficial consolidado e o que este repo faz com ele.
- [docs/decisions.md](docs/decisions.md): decisoes, pros, cons e consequencias.

## Licenca

[MIT](LICENSE)
