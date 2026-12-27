package handler_test

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"slices"
	"testing"
	"time"

	"github.com/murufato/gov-uso-ia/api/internal/handler"
	"github.com/murufato/gov-uso-ia/api/internal/model"
	"github.com/murufato/gov-uso-ia/api/internal/repository"
)

func TestListDevelopers(t *testing.T) {
	repo := repository.NewMemory()
	custo := 1.0
	ts := time.Date(2026, 12, 1, 10, 0, 0, 0, time.UTC)

	// dev-456 com dois eventos para conferir que não repete
	for i, dev := range []string{"dev-456", "dev-123", "dev-456"} {
		e := model.Event{
			EventID:     []string{"a", "b", "c"}[i],
			DeveloperID: dev,
			Tool:        "devin",
			Quantity:    1,
			CostUSD:     &custo,
			Timestamp:   ts,
		}
		if err := repo.Save(context.Background(), e); err != nil {
			t.Fatalf("Save: %v", err)
		}
	}

	h := handler.New(repo)
	rec := httptest.NewRecorder()
	h.ListDevelopers(rec, httptest.NewRequest(http.MethodGet, "/developers", nil))

	if rec.Code != http.StatusOK {
		t.Fatalf("status: esperava 200, veio %d", rec.Code)
	}

	var resp struct {
		Items []string `json:"items"`
	}
	if err := json.NewDecoder(rec.Body).Decode(&resp); err != nil {
		t.Fatalf("resposta não é JSON válido: %v", err)
	}

	want := []string{"dev-123", "dev-456"}
	if !slices.Equal(resp.Items, want) {
		t.Errorf("esperava %v, veio %v", want, resp.Items)
	}
}

func TestListDevelopers_Vazio(t *testing.T) {
	h := handler.New(repository.NewMemory())
	rec := httptest.NewRecorder()
	h.ListDevelopers(rec, httptest.NewRequest(http.MethodGet, "/developers", nil))

	// banco vazio responde lista vazia, não null
	if got := rec.Body.String(); got != "{\"items\":[]}\n" {
		t.Errorf("esperava {\"items\":[]}, veio %s", got)
	}
}
