package main

import (
	"context"
	"database/sql"
	"encoding/json"
	"io"
	"log"
	"net/http"
	"time"

	_ "github.com/mattn/go-sqlite3"
)

type Cotacao struct {
	USDBRL USDBRL `json:"USDBRL"`
}

type USDBRL struct {
	Bid string `json:"bid"`
}

func main() {
	db := initDb()
	defer db.Close()

	http.HandleFunc("/cotacao", cotacaoHandler(db))
	http.ListenAndServe(":8080", nil)
}

func initDb() *sql.DB {
	db, err := sql.Open("sqlite3", "cotacoes.db")
	if err != nil {
		panic(err)
	}

	query := `CREATE TABLE IF NOT EXISTS cotacoes (
	 id INTEGER PRIMARY KEY AUTOINCREMENT,
	 bid TEXT,
	 created_at DATETIME DEFAULT CURRENT_TIMESTAMP
 )`

	db.Exec(query)

	return db
}

func cotacaoHandler(db *sql.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ctxAPI, cancelAPI := context.WithTimeout(context.Background(), 200*time.Millisecond)
		defer cancelAPI()

		req, err := http.NewRequestWithContext(ctxAPI, "GET", "https://economia.awesomeapi.com.br/json/last/USD-BRL", nil)
		if err != nil {
			log.Println("Erro ao criar request:", err)
			http.Error(w, "Erro interno", http.StatusInternalServerError)
			return
		}

		resp, err := http.DefaultClient.Do(req)
		if err != nil {
			if ctxAPI.Err() == context.DeadlineExceeded {
				log.Println("Timeout: tempo de execução insuficiente para chamar a API de cotação (200ms)")
			} else {
				log.Println("Erro ao chamar API:", err)
			}
			http.Error(w, "Erro ao buscar cotação", http.StatusInternalServerError)
			return
		}
		defer resp.Body.Close()

		body, err := io.ReadAll(resp.Body)
		if err != nil {
			log.Println("Erro ao ler resposta:", err)
			http.Error(w, "Erro ao processar resposta", http.StatusInternalServerError)
			return
		}

		var cotacao Cotacao
		json.Unmarshal(body, &cotacao)

		ctxDB, cancelDB := context.WithTimeout(context.Background(), 10*time.Millisecond)
		defer cancelDB()

		_, err = db.ExecContext(ctxDB, "INSERT INTO cotacoes (bid) VALUES (?)", cotacao.USDBRL.Bid)
		if err != nil {
			if ctxDB.Err() == context.DeadlineExceeded {
				log.Println("Timeout: tempo de execução insuficiente para persistir no banco (10ms)")
			} else {
				log.Println("Erro ao salvar no banco:", err)
			}
		}

		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		json.NewEncoder(w).Encode(cotacao.USDBRL.Bid)
	}
}
