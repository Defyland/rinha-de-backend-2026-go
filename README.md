# rinha-de-backend-2026-go

Bootstrap honesto em Go para estudar a Rinha de Backend 2026 sem fingir que a
solucao ja existe.

Referencia oficial: [zanfranceschi/rinha-de-backend-2026](https://github.com/zanfranceschi/rinha-de-backend-2026)

## O que este repositorio ja prova

- Sobe um servidor HTTP minimo na porta `9999` por padrao.
- Expoe `GET /ready` com resposta JSON e `POST /fraud-score` como placeholder
  explicito com `501 Not Implemented`.
- Tem testes automatizados do contrato bootstrap.
- Tem CI para formatacao, `go vet` e testes.

## O que este repositorio ainda nao prova

- Nenhuma regra real de deteccao de fraude.
- Nenhuma indexacao ou busca vetorial.
- Nenhuma topologia final com load balancer e duas instancias.
- Nenhum `docker-compose.yml` de submissao, benchmark ou tuning de memoria/CPU.

## Como rodar em 5 minutos

```bash
go run ./cmd/rinha
curl http://localhost:9999/ready
curl -i -X POST http://localhost:9999/fraud-score
go test ./...
```

Se precisar mudar a porta localmente:

```bash
PORT=3000 go run ./cmd/rinha
```

## Como avaliar rapido

1. Leia [docs/competition-constraints.md](docs/competition-constraints.md).
2. Leia [docs/architecture.md](docs/architecture.md).
3. Rode `go test ./...`.
4. Confirme que `POST /fraud-score` falha de forma honesta com `501`.

## Arquitetura atual

- `cmd/rinha/main.go`: bootstrap do processo HTTP.
- `internal/bootstrapapi/handler.go`: contrato HTTP minimo do bootstrap.
- `internal/bootstrapapi/handler_test.go`: prova executavel da superficie atual.

Detalhes e tradeoffs estao em [docs/architecture.md](docs/architecture.md) e
[docs/decisions.md](docs/decisions.md).

## Limites conhecidos

- Este repo ainda nao esta pronto para submissao.
- O endpoint `POST /fraud-score` existe apenas para deixar o gap explicito.
- O desenho final de vetores, cache e regras de fraude depende da leitura
  integral do material oficial.
