package handler_test

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"slices"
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

const eventoValido = `{"event_id":"8f14e45f-ceea-4c6a-a1b2-3d4e5f6a7b8c","developer_id":"dev-123","tool":"devin","quantity":1,"cost_usd":1,"timestamp":"2026-12-15T10:30:00Z"}`

// enviar faz o POST /events e devolve a resposta
func enviar(h *handler.Handler, body string) *httptest.ResponseRecorder {
	rec := httptest.NewRecorder()
	h.CreateEvent(rec, httptest.NewRequest(http.MethodPost, "/events", strings.NewReader(body)))
	return rec
}

// listar faz o GET /developers/{dev}/events com a query recebida
func listar(h *handler.Handler, dev, query string) *httptest.ResponseRecorder {
	req := httptest.NewRequest(http.MethodGet, "/developers/"+dev+"/events"+query, nil)
	req.SetPathValue("developer_id", dev)
	rec := httptest.NewRecorder()
	h.ListEvents(rec, req)
	return rec
}

func TestCreateEvent_Duplicado(t *testing.T) {
	h := handler.New(repository.NewMemory())

	if rec := enviar(h, eventoValido); rec.Code != http.StatusCreated {
		t.Fatalf("primeiro envio: esperava 201, veio %d", rec.Code)
	}
	if rec := enviar(h, eventoValido); rec.Code != http.StatusConflict {
		t.Errorf("reenvio: esperava 409, veio %d", rec.Code)
	}

	// mesmo UUID em maiúsculas também é duplicado
	maiusculo := strings.Replace(eventoValido, "8f14e45f-ceea-4c6a-a1b2-3d4e5f6a7b8c", "8F14E45F-CEEA-4C6A-A1B2-3D4E5F6A7B8C", 1)
	if rec := enviar(h, maiusculo); rec.Code != http.StatusConflict {
		t.Errorf("UUID em maiúsculas: esperava 409, veio %d", rec.Code)
	}
}

func TestListEvents_OrdemELimit(t *testing.T) {
	h := handler.New(repository.NewMemory())

	// enviados fora de ordem
	for _, dia := range []string{"10", "20", "15"} {
		body := strings.Replace(eventoValido, "2026-12-15", "2026-12-"+dia, 1)
		body = strings.Replace(body, "8f14e45f", "8f14e4"+dia, 1)
		if rec := enviar(h, body); rec.Code != http.StatusCreated {
			t.Fatalf("dia %s: esperava 201, veio %d", dia, rec.Code)
		}
	}

	casos := []struct {
		query string
		want  []string
	}{
		{"", []string{"2026-12-20T10:30:00Z", "2026-12-15T10:30:00Z", "2026-12-10T10:30:00Z"}},
		{"?limit=2", []string{"2026-12-20T10:30:00Z", "2026-12-15T10:30:00Z"}},
	}
	for _, c := range casos {
		var resp struct {
			Items []struct {
				Timestamp string `json:"timestamp"`
			} `json:"items"`
		}
		if err := json.NewDecoder(listar(h, "dev-123", c.query).Body).Decode(&resp); err != nil {
			t.Fatalf("resposta não é JSON válido: %v", err)
		}

		var got []string
		for _, item := range resp.Items {
			got = append(got, item.Timestamp)
		}
		if !slices.Equal(got, c.want) {
			t.Errorf("query %q: esperava %v, veio %v", c.query, c.want, got)
		}
	}
}

func TestListEvents_Status(t *testing.T) {
	h := handler.New(repository.NewMemory())
	enviar(h, eventoValido)

	casos := []struct {
		dev, query string
		want       int
	}{
		{"dev-123", "?limit=1", http.StatusOK},
		{"dev-123", "?limit=100", http.StatusOK},
		{"dev-123", "?limit=0", http.StatusBadRequest},
		{"dev-123", "?limit=101", http.StatusBadRequest},
		{"dev-123", "?limit=abc", http.StatusBadRequest},
		{"ninguem", "", http.StatusNotFound},
	}
	for _, c := range casos {
		if rec := listar(h, c.dev, c.query); rec.Code != c.want {
			t.Errorf("%s%s: esperava %d, veio %d", c.dev, c.query, c.want, rec.Code)
		}
	}
}

func TestSummary_Status(t *testing.T) {
	h := handler.New(repository.NewMemory())
	enviar(h, eventoValido)

	casos := []struct {
		month string
		want  int
	}{
		{"2026-12", http.StatusOK},
		{"2026-11", http.StatusNotFound},
		{"abc", http.StatusBadRequest},
	}
	for _, c := range casos {
		req := httptest.NewRequest(http.MethodGet, "/developers/dev-123/summary?month="+c.month, nil)
		req.SetPathValue("developer_id", "dev-123")
		rec := httptest.NewRecorder()
		h.Summary(rec, req)

		if rec.Code != c.want {
			t.Errorf("month=%s: esperava %d, veio %d", c.month, c.want, rec.Code)
		}
	}
}

// bancoFora simula o DynamoDB sem responder
type bancoFora struct {
	repository.Repository
}

func (bancoFora) Ping(ctx context.Context) error {
	return errors.New("sem conexão")
}

func TestHealth(t *testing.T) {
	req := httptest.NewRequest(http.MethodGet, "/health", nil)

	rec := httptest.NewRecorder()
	handler.New(repository.NewMemory()).Health(rec, req)
	if rec.Code != http.StatusOK {
		t.Errorf("banco no ar: esperava 200, veio %d", rec.Code)
	}

	rec = httptest.NewRecorder()
	handler.New(bancoFora{}).Health(rec, req)
	if rec.Code != http.StatusServiceUnavailable {
		t.Errorf("banco fora: esperava 503, veio %d", rec.Code)
	}
}
