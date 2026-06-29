# Restricoes Oficiais Registradas

Ultima verificacao manual desta nota: 2026-06-29.

Fonte primaria: [repositorio oficial da Rinha de Backend 2026](https://github.com/zanfranceschi/rinha-de-backend-2026).

## Restricoes confirmadas

- A edicao 2026 esta oficialmente encerrada, entao este repo e material de
  estudo e nao submissao ativa.
- A API da competicao deve expor `GET /ready` e `POST /fraud-score`.
- A topologia final precisa incluir load balancer e duas instancias da API.
- A submissao deve usar `docker-compose.yml` na raiz.
- A rede exigida e `bridge`.
- As imagens precisam ser `linux/amd64`.
- O limite agregado da solucao e `1 CPU` e `350 MB`.

## O que isso significa para este bootstrap

- Faz sentido subir um processo HTTP desde ja.
- Nao faz sentido fingir que a parte de fraude ou vetores ja esta pronta.
- O proximo passo correto continua sendo arquitetura e contrato, nao benchmark.
