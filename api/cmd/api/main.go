package main

import (
	"context"
	"log/slog"
	"net/http"
	"os"

	"github.com/murufato/gov-uso-ia/api/internal/handler"
	"github.com/murufato/gov-uso-ia/api/internal/repository"
)

func main() {
	// 0. inicializa o logger
	logger := slog.New(slog.NewJSONHandler(os.Stdout, nil))
	slog.SetDefault(logger) // os handlers usam o mesmo logger

	// 1. armazenamento
	// Dynamo se a tabela estiver configurada, senão usa memória
	var repo repository.Repository
	table := os.Getenv("DYNAMODB_TABLE")
	if table != "" { // configuração do Dynamo
		d, err := repository.NewDynamo(context.Background(), os.Getenv("DYNAMODB_ENDPOINT"), os.Getenv("AWS_REGION"), table)
		if err != nil {
			slog.Error("erro ao configurar o DynamoDB", "error", err)
			os.Exit(1)
		}
		repo = d
		slog.Info("usando DynamoDB", "table", table)
	} else { // utilização em memoria
		repo = repository.NewMemory()
		slog.Info("usando armazenamento em memória")
	}

	// 2. handler recebe o repository
	h := handler.New(repo)

	// 3. rotas
	mux := http.NewServeMux()
	mux.HandleFunc("GET /health", h.Health)
	mux.HandleFunc("POST /events", h.CreateEvent)
	mux.HandleFunc("GET /developers", h.ListDevelopers)
	mux.HandleFunc("GET /developers/{developer_id}/events", h.ListEvents)
	mux.HandleFunc("GET /developers/{developer_id}/summary", h.Summary)

	// porta vem da variável PORT (padrão 8080)
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	// 4. sobe o servidor
	slog.Info("API no ar", "port", port)
	// embrulha o mux com o middleware de log
	if err := http.ListenAndServe(":"+port, handler.Logging(logger, mux)); err != nil {
		slog.Error("servidor parou", "error", err)
		os.Exit(1)
	}
}
