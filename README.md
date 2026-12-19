# Desafio Cotação do Dólar (Go)

Client e server em Go que trocam a cotação USD-BRL com timeouts via `context`.

## Requisitos
- Go 1.21+

## Como rodar

```bash
git clone <URL_DO_REPO> && cd <REPO>
go mod tidy

# Terminal 1
go run server.go

# Terminal 2
go run client.go
cat cotacao.txt   # Dólar: 5.xxxx
```

## Timeouts
| Operação              | Timeout |
|-----------------------|---------|
| Server -> API câmbio  | 200ms   |
| Server -> SQLite      | 10ms    |
| Client -> Server      | 300ms   |

Estouros de timeout são logados no console de quem os sofreu.
O banco `cotacoes.db` é criado automaticamente na pasta do server.
