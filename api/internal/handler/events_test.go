package handler_test

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/murufato/gov-uso-ia/api/internal/handler"
	"github.com/murufato/gov-uso-ia/api/internal/repository"
	"github.com/murufato/gov-uso-ia/api/internal/service"
)

func TestCreateEvent_Invalido(t *testing.T) {
	// 1. prepara: handler com repository em memória
	h := handler.New(repository.NewMemory())

	// evento com 2 erros: tool inválida e quantity 0 (o resto válido)
	body := `{"event_id":"8f14e45f-ceea-4c6a-a1b2-3d4e5f6a7b8c","developer_id":"dev-123","tool":"chatgpt","quantity":0,"cost_usd":1,"timestamp":"2026-12-15T10:30:00Z"}`

	req := httptest.NewRequest(http.MethodPost, "/events", strings.NewReader(body))
	rec := httptest.NewRecorder()

	// 2. executa
	h.CreateEvent(rec, req)

	// 3a. confere o status
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("status: esperava 400, veio %d", rec.Code)
	}

	// 3b. confere o corpo: lê o JSON de volta para uma struct
	var resp struct {
		Errors []service.FieldError `json:"errors"`
	}
	if err := json.NewDecoder(rec.Body).Decode(&resp); err != nil {
		t.Fatalf("resposta não é JSON válido: %v", err)
	}

	want := []string{"tool", "quantity"}
	if len(resp.Errors) != len(want) {
		t.Fatalf("esperava %d erros, veio %d: %+v", len(want), len(resp.Errors), resp.Errors)
	}
	for i, campo := range want {
		if resp.Errors[i].Field != campo {
			t.Errorf("erro %d: esperava %q, veio %q", i, campo, resp.Errors[i].Field)
		}
	}
}
