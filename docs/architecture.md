# Arquitetura

## Objetivo

Oferecer um baseline de estudo honesto para a Rinha 2026:

- contrato HTTP oficial implementado;
- vetorizacao correta e verificavel;
- scoring oficial verificavel;
- topologia de conteiner revisavel;
- sem fingir que a performance atual compete com uma solucao final.

## Fluxo de requisicao

1. `POST /fraud-score` recebe o payload oficial.
2. `internal/fraudscore.Vectorizer` transforma o payload em um vetor de 14
   dimensoes usando `normalization.json` e `mcc_risk.json`.
3. `internal/fraudscore.ExactSearcher` procura os `k=5` vizinhos mais proximos
   no dataset carregado no startup.
4. `internal/fraudscore.Service` calcula `fraud_score = fraudes / 5`.
5. `internal/fraudapi` responde `approved = fraud_score < 0.6`.

## Boundaries explicitos

### 1. HTTP boundary

- `internal/fraudapi/handler.go`
- Responsabilidade: decode/encode JSON, status codes e `GET /ready`.
- Nao conhece formula de vetorizacao nem a estrategia de busca.

### 2. Vectorization boundary

- `internal/fraudscore/vectorizer.go`
- Responsabilidade: implementar as 14 dimensoes oficiais.
- Mantem o caso especial de `last_transaction: null` com `-1` nas posicoes 5 e
  6.
- Trata MCC desconhecido com o valor padrao `0.5`, como exigido pelo dataset.

### 3. Search boundary

- `internal/fraudscore/searcher.go`
- Responsabilidade: vizinhos mais proximos.
- Implementacao atual: KNN exato com heap de tamanho fixo `k`, evitando ordenar
  o dataset inteiro a cada consulta.
- Tradeoff: correto e simples para estudo, mas provavelmente insuficiente para
  o dataset oficial completo sob o budget da competicao.

### 4. Scoring boundary

- `internal/fraudscore/service.go`
- Responsabilidade: aplicar as regras fixas da competicao:
  - `k = 5`
  - `fraud_score = fraudes / 5`
  - `approved = fraud_score < 0.6`

### 5. Resource-loading boundary

- `internal/fraudscore/resources.go`
- Responsabilidade: carregar JSON simples ou gzipado (`references.json.gz`).
- Permite dois modos:
  - `resources/study`: slice pequeno, commitado, rapido para revisao.
  - `resources/official`: dataset oficial completo, baixado sob demanda.

## Superficies de execucao

### Processo local

- `go run ./cmd/rinha`
- Usa `resources/study` por padrao.

### Topologia de compose

- `docker-compose.yml`
- 1 load balancer Nginx
- 2 instancias da API
- rede `bridge`
- `linux/amd64`

## Honestidade tecnica

Este repo implementa o contrato real, mas nao vende um benchmark inexistente.
Com o dataset oficial completo, a combinacao "JSON + brute-force exact KNN"
serve para estudo de corretude e de boundaries, nao para afirmar score final de
competicao.
