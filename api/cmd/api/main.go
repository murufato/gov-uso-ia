package main

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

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

	// 4. servidor com limites de tempo, para um cliente lento não prender conexões
	srv := &http.Server{
		Addr:              ":" + port,
		Handler:           handler.Logging(logger, mux),
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       10 * time.Second,
		WriteTimeout:      15 * time.Second,
		IdleTimeout:       60 * time.Second,
	}

	// ctx é cancelado quando chega Ctrl+C (local) ou SIGTERM (docker compose stop/down)
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	// o servidor roda numa goroutine para o main ficar livre esperando o sinal
	go func() {
		slog.Info("API no ar", "port", port)
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			slog.Error("servidor parou", "error", err)
			os.Exit(1)
		}
	}()

	<-ctx.Done()
	slog.Info("desligando, esperando as requisições em andamento")

	// ctx já foi cancelado, então o prazo do Shutdown nasce de um contexto novo
	// 10s porque é o tempo que o Docker espera antes do SIGKILL
	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := srv.Shutdown(shutdownCtx); err != nil {
		slog.Error("desligamento forçado", "error", err)
		os.Exit(1)
	}
	slog.Info("API desligada")
}
