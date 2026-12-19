package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"time"
)

type cotacao struct {
	Bid string `json:"bid"`
}

func main() {
	ctx, cancel := context.WithTimeout(context.Background(), 300*time.Millisecond)
	defer cancel()

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, "http://localhost:8080/cotacao", nil)
	if err != nil {
		log.Fatal(err)
	}

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		if errors.Is(err, context.DeadlineExceeded) {
			log.Fatal("ERRO: timeout (300ms) ao receber a cotação do servidor: ", err)
		}
		log.Fatal("ERRO na requisição: ", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		if errors.Is(err, context.DeadlineExceeded) {
			log.Fatal("ERRO: timeout (300ms) ao ler a resposta: ", err)
		}
		log.Fatal(err)
	}

	if resp.StatusCode != http.StatusOK {
		log.Fatalf("servidor retornou %s: %s", resp.Status, body)
	}

	var c cotacao
	if err := json.Unmarshal(body, &c); err != nil {
		log.Fatal(err)
	}

	conteudo := fmt.Sprintf("Dólar: %s", c.Bid)
	if err := os.WriteFile("cotacao.txt", []byte(conteudo), 0644); err != nil {
		log.Fatal(err)
	}
	log.Println("Salvo em cotacao.txt:", conteudo)
}