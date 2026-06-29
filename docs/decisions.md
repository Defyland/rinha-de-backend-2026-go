# Decisoes Tecnicas

## 2026-06-29 - Expor um contrato minimo em vez de manter apenas um binario que imprime texto

### Contexto

O repo tinha so um `main.go` que escrevia uma linha no stdout. Isso preservava
honestidade, mas nao oferecia nenhuma prova util sobre a superficie HTTP que a
Rinha exige.

### Opcoes consideradas

1. Manter apenas CLI sem HTTP.
2. Implementar toda a API da competicao.
3. Implementar so o contrato minimo que o bootstrap consegue sustentar hoje.

### Escolha

Opcao 3.

### Pros

- Torna o repo operavel em minutos.
- Cria um boundary HTTP testavel sem inventar regra de negocio.
- Facilita comparacao futura com as variantes Ruby e Rails.

### Cons

- Ainda nao ajuda no score real de fraude.
- Pode frustrar quem espera um candidato de competicao completo.

### Consequencias

- `/ready` fica pronto e verificavel.
- `/fraud-score` fica explicitamente nao implementado com `501`.
- O proximo loop pode focar no contrato real sem reescrever o bootstrap do zero.

### Evidencia de verificacao

- `go test ./...`
- `go run ./cmd/rinha`
