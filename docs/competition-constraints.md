# Restricoes oficiais consolidadas

Ultima verificacao manual desta nota: 2026-06-29.

Fontes primarias lidas antes da implementacao:

- `docs/br/API.md`
- `docs/br/REGRAS_DE_DETECCAO.md`
- `docs/br/ARQUITETURA.md`
- `docs/br/DATASET.md`
- `docs/br/AVALIACAO.md`
- `docs/br/SUBMISSAO.md`

Repositorio oficial:

- <https://github.com/zanfranceschi/rinha-de-backend-2026>

## Contrato funcional confirmado

- A API deve expor exatamente `GET /ready` e `POST /fraud-score`.
- A porta de entrada deve ser `9999`.
- O payload de `POST /fraud-score` tem os campos `transaction`, `customer`,
  `merchant`, `terminal` e `last_transaction` conforme o contrato oficial.
- A vetorizacao oficial tem 14 dimensoes, em ordem fixa.
- `last_transaction: null` exige o sentinela `-1` nas dimensoes 5 e 6.
- A tabela `mcc_risk.json` usa fallback `0.5` para MCC desconhecido.
- O score oficial e:
  - `k = 5`
  - `fraud_score = numero_de_fraudes / 5`
  - `approved = fraud_score < 0.6`

## Restricoes de topologia confirmadas

- Deve existir pelo menos 1 load balancer e 2 instancias de API.
- A entrega oficial usa `docker-compose.yml`.
- A rede exigida e `bridge`.
- `privileged` nao e permitido.
- As imagens precisam ser `linux/amd64`.
- O limite agregado da solucao e `1 CPU` e `350 MB`.

## Dataset oficial confirmado

- `resources/references.json.gz`: 3 milhoes de vetores rotulados.
- `resources/mcc_risk.json`: risco por MCC.
- `resources/normalization.json`: constantes de normalizacao.

## Como este repo responde a essas restricoes

- Implementa o contrato real de request/response e a regra real de score.
- Mantem `docker-compose.yml` com load balancer, duas APIs, `bridge` e limites
  declarados.
- Usa `resources/study` por padrao para manter o repo leve e rapido de revisar.
- Permite baixar o dataset oficial via `make fetch-official-resources`.
- Nao afirma que a busca exata atual cumpre os alvos de performance da Rinha.
- Nao adiciona Railway. Para este repo, isso nao melhora o estudo do contrato
  nem a historia de avaliacao tecnica.

## Limite deliberado deste estudo

Se o objetivo mudar de "baseline correto e explicavel" para "score competitivo
no dataset oficial", o proximo loop deve substituir a busca exata por uma
estrutura mais apropriada e provar o ganho com benchmark real.
