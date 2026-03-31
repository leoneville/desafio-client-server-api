package main

import (
	"context"
	"encoding/json"
	"log"
	"net/http"
	"time"

	"github.com/glebarez/sqlite"
	"gorm.io/gorm"
)

type Cotacao struct {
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
}

type ApiResponse struct {
	UsdBrl Cotacao `json:"USDBRL"`
}

type CotacaoModel struct {
	ID       uint `gorm:"primaryKey" json:"id"`
	Name     string
	BID      string    `gorm:"column:bid"`
	CriadoEm time.Time `gorm:"autoCreateTime" json:"-"`
}

func (*CotacaoModel) TableName() string {
	return "cotacoes"
}

func main() {
	db, err := gorm.Open(sqlite.Open("cotacao.db"), &gorm.Config{})
	if err != nil {
		log.Fatalf("Erro ao conectar com o banco de dados: %s", err.Error())
	}

	db.AutoMigrate(&CotacaoModel{})

	http.HandleFunc("/cotacao", func(w http.ResponseWriter, r *http.Request) {
		processaCotacao(w, r, db)
	})
	http.ListenAndServe(":8080", nil)
}

func processaCotacao(w http.ResponseWriter, r *http.Request, db *gorm.DB) {
	ctxApi, cancel := context.WithTimeout(r.Context(), time.Millisecond*200)
	defer cancel()

	cotacao, err := buscaCotacaoAPI(ctxApi)
	if err != nil {
		select {
		case <-ctxApi.Done():
			log.Printf("Tempo da requisição excedido!")
			http.Error(w, "Tempo da requisição excedido.", http.StatusRequestTimeout)
			return
		default:
			log.Printf("Ocorreu um erro na requisição: %s", err.Error())
			http.Error(w, "Erro interno no servidor!", http.StatusInternalServerError)
		}
	}

	ctxDB, cancelDB := context.WithTimeout(r.Context(), time.Millisecond*10)
	defer cancelDB()

	cotacaoModel, err := salvaCotacaoDB(ctxDB, db, cotacao)
	if err != nil {
		select {
		case <-ctxDB.Done():
			log.Printf("Tempo da persistencia no banco de dados excedido!")
			http.Error(w, "Tempo da requisição excedido.", http.StatusRequestTimeout)
			return
		default:
			log.Printf("Ocorreu um erro ao persistir os dados: %s", err.Error())
			http.Error(w, "Erro interno no servidor!", http.StatusInternalServerError)
		}
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	err = json.NewEncoder(w).Encode(&cotacaoModel)
	if err != nil {
		log.Printf("Ocorreu um erro ao criar retornar a resposta: %s", err.Error())
		http.Error(w, "Erro interno no servidor!", http.StatusInternalServerError)
	}
}

func buscaCotacaoAPI(ctx context.Context) (*Cotacao, error) {
	url := "https://economia.awesomeapi.com.br/json/last/USD-BRL"
	req, err := http.NewRequestWithContext(ctx, "GET", url, nil)
	if err != nil {
		return nil, err
	}

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	var apiResp ApiResponse
	if err = json.NewDecoder(resp.Body).Decode(&apiResp); err != nil {
		return nil, err
	}
	return &apiResp.UsdBrl, nil
}

func salvaCotacaoDB(ctx context.Context, db *gorm.DB, cotacao *Cotacao) (*CotacaoModel, error) {
	cotacaoModel := CotacaoModel{
		Name: cotacao.Name,
		BID:  cotacao.Bid,
	}

	err := db.WithContext(ctx).Create(&cotacaoModel).Error
	if err != nil {
		return nil, err
	}

	return &cotacaoModel, nil
}
