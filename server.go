package main

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"log"
	"net/http"
	"time"

	_ "modernc.org/sqlite"
)

type apiResponse struct {
	USDBRL struct {
		Code       string `json:"code"`
		Codein     string `json:"codein"`
		Name       string `json:"name"`
		High       string `json:"high"`
		Low        string `json:"low"`
		VarBid     string `json:"varBid"`
		PctChange  string `json:"pctChange"`
		Bid        string `json:"bid"`
		Ask        string `json:"ask"`
		Timestamp  string `json:"timestamp"`
		CreateDate string `json:"create_date"`
	} `json:"USDBRL"`
}

type cotacaoResponse struct {
	Bid string `json:"bid"`
}

func main() {
	db, err := sql.Open("sqlite", "cotacoes.db")
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()

	_, err = db.Exec(`CREATE TABLE IF NOT EXISTS cotacoes (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		bid TEXT NOT NULL,
		criado_em DATETIME DEFAULT CURRENT_TIMESTAMP
	)`)
	if err != nil {
		log.Fatal(err)
	}

	mux := http.NewServeMux()
	mux.HandleFunc("/cotacao", func(w http.ResponseWriter, r *http.Request) {
		cotacaoHandler(w, r, db)
	})

	log.Println("Servidor ouvindo em :8080")
	log.Fatal(http.ListenAndServe(":8080", mux))
}

func cotacaoHandler(w http.ResponseWriter, r *http.Request, db *sql.DB) {
	// Timeout de 200ms para a API externa
	ctxAPI, cancelAPI := context.WithTimeout(r.Context(), 200*time.Millisecond)
	defer cancelAPI()

	bid, err := buscarCotacao(ctxAPI)
	if err != nil {
		if errors.Is(err, context.DeadlineExceeded) {
			log.Println("ERRO: timeout (200ms) ao chamar a API de câmbio:", err)
		} else {
			log.Println("ERRO ao chamar a API de câmbio:", err)
		}
		http.Error(w, "erro ao obter cotação", http.StatusInternalServerError)
		return
	}

	// Timeout de 10ms para o banco
	ctxDB, cancelDB := context.WithTimeout(r.Context(), 10*time.Millisecond)
	defer cancelDB()

	if err := salvarCotacao(ctxDB, db, bid); err != nil {
		if errors.Is(err, context.DeadlineExceeded) {
			log.Println("ERRO: timeout (10ms) ao persistir no banco:", err)
		} else {
			log.Println("ERRO ao persistir no banco:", err)
		}
		http.Error(w, "erro ao salvar cotação", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(cotacaoResponse{Bid: bid})
}

func buscarCotacao(ctx context.Context) (string, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet,
		"https://economia.awesomeapi.com.br/json/last/USD-BRL", nil)
	if err != nil {
		return "", err
	}

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return "", errors.New("status inesperado da API: " + resp.Status)
	}

	var data apiResponse
	if err := json.NewDecoder(resp.Body).Decode(&data); err != nil {
		return "", err
	}
	return data.USDBRL.Bid, nil
}

func salvarCotacao(ctx context.Context, db *sql.DB, bid string) error {
	_, err := db.ExecContext(ctx, "INSERT INTO cotacoes (bid) VALUES (?)", bid)
	return err
}