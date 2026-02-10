package main

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"time"
)

func main() {
	ctx, cancel := context.WithTimeout(context.Background(), 300*time.Millisecond)
	defer cancel()

	req, err := http.NewRequestWithContext(ctx, "GET", "http://localhost:8080/cotacao", nil)
	if err != nil {
		log.Println("Erro:", err)
		return
	}

	res, err := http.DefaultClient.Do(req)
	if err != nil {
		if ctx.Err() == context.DeadlineExceeded {
			log.Println("Timeout: tempo de execução insuficiente para receber resposta do servidor (300ms)")
		} else {
			log.Println("Erro:", err)
		}
		return
	}
	defer res.Body.Close()

	body, err := io.ReadAll(res.Body)
	if err != nil {
		log.Println("Erro:", err)
		return
	}

	var bid string
	if err := json.Unmarshal(body, &bid); err != nil {
		log.Println("Erro ao decodificar resposta:", err)
		return
	}

	content := fmt.Sprintf("Dólar: %s", bid)

	err = os.WriteFile("cotacao.txt", []byte(content), 0o644)
	if err != nil {
		log.Println("Erro:", err)
		return
	}

	println("Arquivo salvo com sucesso!")
}
