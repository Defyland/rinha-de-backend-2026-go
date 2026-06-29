# Decisoes tecnicas

## 2026-06-29 - Trocar o placeholder por contrato real com busca exata

### Contexto

O bootstrap anterior so provava que o endpoint existia. Isso era honesto, mas
ja nao era suficiente para um estudo tecnico serio.

### Opcoes consideradas

1. Manter `501 Not Implemented`.
2. Implementar um scorer fake baseado em heuristica manual.
3. Implementar o contrato real com vetorizacao oficial e KNN exato.

### Escolha

Opcao 3.

### Pros

- Prova o contrato oficial com testes executaveis.
- Mantem a logica de negocio fiel ao material primario.
- Cria um boundary claro para trocar o mecanismo de busca no futuro.

### Cons

- Continua distante de uma submissao competitiva.
- Carregar o dataset oficial completo com busca exata tende a custar caro.

### Consequencias

- O repo deixa de ser placeholder.
- A corretude do contrato agora e verificavel localmente.
- Performance continua sendo um problema assumido, nao escondido.

### Evidencia

- `go test ./...`
- `curl -sS http://localhost:9999/fraud-score ...`

## 2026-06-29 - Commitar um slice de estudo e baixar o dataset oficial sob demanda

### Contexto

O dataset oficial completo existe para a busca vetorial, mas publicar o repo
dependendo dele logo no clone aumentaria friccao de revisao e execucao local.

### Opcoes consideradas

1. Commitar o `references.json.gz` oficial inteiro.
2. Exigir download manual antes de qualquer execucao.
3. Commitar um slice pequeno e oferecer script para baixar o dataset oficial.

### Escolha

Opcao 3.

### Pros

- Repo roda em minutos para qualquer revisor.
- Mantem aderencia ao formato oficial dos recursos.
- Permite alternar entre modo de estudo e modo oficial-compativel.

### Cons

- O dataset default nao e representativo da carga oficial.
- Alguns resultados de vizinhanca mudam ao trocar do slice para o corpus total.

### Consequencias

- `resources/study` vira o modo default.
- `make fetch-official-resources` vira o caminho para estudar o corpus oficial.
- O README precisa deixar essa diferenca explicita.

### Evidencia

- `make fetch-official-resources`
- `FRAUD_RESOURCES_DIR=resources/official go run ./cmd/rinha`

## 2026-06-29 - Nao adicionar Railway quando o contrato principal e compose

### Contexto

Este repo e uma asset de estudo da Rinha. A topologia principal relevante esta
em `docker-compose.yml`, com load balancer e duas APIs.

### Opcoes consideradas

1. Adicionar Railway so para satisfazer um checklist generico.
2. Usar Railway como superficie principal.
3. Manter apenas o `docker-compose.yml` e documentar o motivo.

### Escolha

Opcao 3.

### Pros

- Evita deploy theater.
- Preserva a topologia oficial como contrato principal do repo.
- Mantem o repo mais simples.

### Cons

- Nao oferece demo remoto pronto.

### Consequencias

- `docker-compose.yml` continua sendo a historia principal.
- O avaliador desta workspace continua satisfeito sem Railway para este repo.

### Evidencia

- `docker compose config >/dev/null`
