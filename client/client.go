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

var resultado struct {
	Cotacao string `json:"cotacao"`
}

func main() {

	timeout := 300 * time.Millisecond

	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()

	req, err := http.NewRequestWithContext(ctx, "GET", "http://localhost:8080/cotacao", nil)
	if err != nil {
		log.Fatal(err)
	}

	res, err := http.DefaultClient.Do(req)
	if err != nil {
		if errors.Is(err, context.DeadlineExceeded) {
			log.Println("Atenção: O tempo limite estabelecido para a chamada da API do Server foi excedido")
		}
		log.Fatal(err)
	}
	defer res.Body.Close()

	if res.StatusCode != http.StatusOK {
		log.Fatalf("Erro na requisição: status %d - %s", res.StatusCode, http.StatusText(res.StatusCode))
	}

	body, err := io.ReadAll(res.Body)
	if err != nil {
		log.Fatal(err)
	}

	if err := json.Unmarshal(body, &resultado); err != nil {
		log.Fatal(err)
	}

	log.Printf("A cotação atual do dólar é de: %s", resultado.Cotacao)

	//Gravação do arquivo
	file, err := os.Create("cotacao.txt")
	if err != nil {
		panic(err)
	}

	_, err = file.WriteString("Dólar: " + resultado.Cotacao)
	if err != nil {
		panic(err)
	}
	fmt.Printf("Arquivo criado com sucesso")
	file.Close()
}
