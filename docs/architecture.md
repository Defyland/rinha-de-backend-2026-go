# Arquitetura Atual

## Objetivo

Este repo ainda nao tenta resolver a Rinha. O objetivo atual e oferecer um
bootstrap Go que:

- sobe na porta esperada pelo desafio;
- torna explicito o contrato que ja existe;
- deixa evidente o que continua faltando.

## Componentes

- `cmd/rinha/main.go`
  - inicia o processo HTTP;
  - aplica timeouts minimos de servidor;
  - respeita `PORT` localmente, mas usa `9999` por padrao.
- `internal/bootstrapapi/handler.go`
  - centraliza a superficie HTTP atual;
  - evita espalhar placeholders pelo projeto.
- `internal/bootstrapapi/handler_test.go`
  - prova que o bootstrap responde `200` em `/ready`;
  - prova que o gap principal continua honesto com `501` em `/fraud-score`.

## Boundary atual

- Dentro do boundary:
  - disponibilidade do processo HTTP;
  - contrato minimo dos endpoints;
  - documentacao verificavel.
- Fora do boundary:
  - regras de fraude;
  - embeddings, busca vetorial e ranking;
  - cache, filas e topologia de competicao;
  - estrategia de benchmark e submissao.

## Proxima evolucao defensavel

1. Ler integralmente o material oficial do desafio.
2. Fixar contrato de request/response de `POST /fraud-score`.
3. Escolher o menor design Go que suporte score sincronizado e indexacao futura
   sem sobreengenharia.
