package main

import (
	"log"
	"log/slog"
	"net/http"
	"os"

	"github.com/murufato/gov-uso-ia/api/internal/handler"
	"github.com/murufato/gov-uso-ia/api/internal/repository"
)

func main() {
	// 0. inicializa o logger
	logger := slog.New(slog.NewJSONHandler(os.Stdout, nil))

	// 1. armazenamento
	repo := repository.NewMemory()

	// 2. handler recebe o repository
	h := handler.New(repo)

	// 3. rotas
	mux := http.NewServeMux()
	mux.HandleFunc("GET /health", h.Health)
	mux.HandleFunc("POST /events", h.CreateEvent)
	mux.HandleFunc("GET /developers/{developer_id}/events", h.ListEvents)
	mux.HandleFunc("GET /developers/{developer_id}/summary", h.Summary)

	// porta vem da variável PORT (padrão 8080)
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	// 4. sobe o servidor
	log.Println("API ouvindo em :" + port)
	log.Fatal(http.ListenAndServe(":"+port, handler.Logging(logger, mux))) // embrulha o mux com o middleware de log
}
