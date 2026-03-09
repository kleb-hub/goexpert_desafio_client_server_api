package main

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"io"
	"log"
	"net/http"
	"time"

	_ "modernc.org/sqlite"
)

type Cambio struct {
	Cotacao USDBRL `json:"USDBRL"`
}

type USDBRL struct {
	Code       string `json:"code"`
	CodeIn     string `json:"codein"`
	Name       string `json:"name"`
	High       string `json:"high"`
	Low        string `json:"low"`
	VarBid     string `json:"varBid"`
	PctChange  string `json:"pctChange"`
	Bid        string `json:"bid"`
	Ask        string `json:"ask"`
	Timestamp  string `json:"timestamp"`
	CreateDate string `json:"create_date"`
}

type CotacaoResposta struct {
	Cotacao string `json:"cotacao"`
}

func main() {

	log.Println("Iniciando servidor...")

	http.HandleFunc("/cotacao", handler)
	http.ListenAndServe(":8080", nil)
}

func handler(w http.ResponseWriter, r *http.Request) {

	timeoutAPI := 200 * time.Millisecond
	timeoutBD := 10 * time.Millisecond

	log.Println("Requisição recebida")
	defer log.Println("Requisição finalizada")

	if r.URL.Path != "/cotacao" {
		w.WriteHeader(http.StatusNotFound)
		return
	}

	log.Println("Processando tratamento API...")

	ctxAPI, cancelAPI := context.WithTimeout(context.Background(), timeoutAPI)
	defer cancelAPI()

	cambio, error := BuscarDadosApiCambio(ctxAPI)
	if error != nil {
		w.WriteHeader(http.StatusInternalServerError)
		return
	}

	bid := cambio.Cotacao.Bid

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)

	json.NewEncoder(w).Encode(CotacaoResposta{Cotacao: bid})

	log.Println("Processando tratamento BD...")

	ctxBD, cancelBD := context.WithTimeout(context.Background(), timeoutBD)
	defer cancelBD()

	GravarDadosBD(ctxBD, cambio)

}

func BuscarDadosApiCambio(ctx context.Context) (*Cambio, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, "https://economia.awesomeapi.com.br/json/last/USD-BRL", nil)
	if err != nil {
		return nil, err
	}

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		if errors.Is(err, context.DeadlineExceeded) {
			log.Println("Atenção: O tempo limite estabelecido para a chamada da API de Câmbio foi excedido")
		}
		return nil, err
	}
	defer resp.Body.Close()

	body, error := io.ReadAll(resp.Body)
	if error != nil {
		return nil, error
	}

	var cambio Cambio
	error = json.Unmarshal(body, &cambio)
	if error != nil {
		return nil, error
	}

	return &cambio, nil
}

func GravarDadosBD(ctx context.Context, cambio *Cambio) {

	db, err := sql.Open("sqlite", "./fcgoexpert.db")
	if err != nil {
		panic(err)
	}

	//Inicia transação
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		return
	}

	// Cria a tabela
	tbCotacao := `
	CREATE TABLE IF NOT EXISTS Cotacao (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		code TEXT,
		codein TEXT,
		name TEXT,
		high TEXT,
		low TEXT,
		varBid TEXT,
		pctChange TEXT,
		bid TEXT,
		ask TEXT,
		timestamp TEXT,
		create_date TEXT
	);`
	_, err = tx.ExecContext(ctx, tbCotacao)
	if err != nil {
		if errors.Is(err, context.DeadlineExceeded) {
			log.Println("Atenção: O tempo limite estabelecido para a chamada do Banco de Dados foi excedido (create)")
		}
		return
	}

	// Insere os dados
	sqlInsert := `
	INSERT INTO Cotacao (code, codein, name, high, low, varBid, pctChange, bid, ask, timestamp, create_date)
	VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?);`

	_, err = tx.ExecContext(ctx, sqlInsert,
		cambio.Cotacao.Code,
		cambio.Cotacao.CodeIn,
		cambio.Cotacao.Name,
		cambio.Cotacao.High,
		cambio.Cotacao.Low,
		cambio.Cotacao.VarBid,
		cambio.Cotacao.PctChange,
		cambio.Cotacao.Bid,
		cambio.Cotacao.Ask,
		cambio.Cotacao.Timestamp,
		cambio.Cotacao.CreateDate,
	)
	if err != nil {
		if errors.Is(err, context.DeadlineExceeded) {
			log.Println("Atenção: O tempo limite estabelecido para a chamada do Banco de Dados foi excedido (insert)")
		}
		return
	}

	//Caso exceder o timeout, efetua rollback da transação
	if ctx.Err() != nil {
		tx.Rollback()
		return
	}

	// Efetua o commit da transação caso esteja tudo ok
	tx.Commit()

}
