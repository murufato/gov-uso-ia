package service_test

import (
	"testing"
	"time"

	"github.com/murufato/gov-uso-ia/api/internal/model"
	"github.com/murufato/gov-uso-ia/api/internal/service"
)

func TestSummarize_VariasFerramentas(t *testing.T) {

	// datas fixas para o teste
	d1 := time.Date(2026, 12, 1, 10, 0, 0, 0, time.UTC)
	d2 := time.Date(2026, 12, 5, 10, 0, 0, 0, time.UTC)
	d3 := time.Date(2026, 12, 9, 10, 0, 0, 0, time.UTC)

	// eventos de teste
	// cost_usd validar 0
	eventos := []model.Event{
		{Tool: "devin", Quantity: 2, CostUSD: new(10.0), Timestamp: d1},
		{Tool: "copilot", Quantity: 15, CostUSD: new(0.5), Timestamp: d3}, // +recente
		{Tool: "devin", Quantity: 3, CostUSD: new(5.0), Timestamp: d2},
	}

	// valores esperados, calculados na mão
	wantTotalEventos := 3
	wantTotalCostUSD := 15.5
	wantByTool := map[string]service.SummaryByTool{
		"copilot": {Quantity: 15, CostUSD: 0.5, Events: 1},
		"devin":   {Quantity: 5, CostUSD: 15, Events: 2},
	}
	wantLastActivity := d3

	// chama a função
	s := service.Summarize("dev-123", "2026-12", eventos)

	// 1. confere os totais
	if s.TotalEvents != wantTotalEventos {
		t.Errorf("TotalEvents: esperava %d, veio %d", wantTotalEventos, s.TotalEvents)
	}
	if s.TotalCostUSD != wantTotalCostUSD {
		t.Errorf("TotalCostUSD: esperava %v, veio %v", wantTotalCostUSD, s.TotalCostUSD)
	}

	// 2. confere o por ferramenta
	if len(s.ByTool) != len(wantByTool) {
		t.Errorf("ByTool: esperava %d ferramentas, veio %d: %+v", len(wantByTool), len(s.ByTool), s.ByTool)
	}
	for tool, want := range wantByTool {
		got := s.ByTool[tool]
		if got.Events != want.Events || got.Quantity != want.Quantity || got.CostUSD != want.CostUSD {
			t.Errorf("Divergência %v\n esperava:%+v veio:%+v", tool, want, got)
		}
	}

	// 3. confere a última atividade
	if !s.LastActivity.Equal(wantLastActivity) {
		t.Errorf("LastActivity: esperava %v, veio %v", wantLastActivity, s.LastActivity)
	}
}

func TestSummarize_ArredondaFloat(t *testing.T) {
	ts := time.Date(2026, 12, 1, 10, 0, 0, 0, time.UTC)

	// 0.1 + 0.2 em float dá 0.30000000000000004
	eventos := []model.Event{
		{Tool: "devin", Quantity: 0.1, CostUSD: new(0.1), Timestamp: ts},
		{Tool: "devin", Quantity: 0.2, CostUSD: new(0.2), Timestamp: ts},
	}

	s := service.Summarize("dev-123", "2026-12", eventos)

	if s.TotalCostUSD != 0.3 {
		t.Errorf("TotalCostUSD: esperava 0.3, veio %v", s.TotalCostUSD)
	}
	if got := s.ByTool["devin"]; got.CostUSD != 0.3 || got.Quantity != 0.3 {
		t.Errorf("devin: esperava 0.3 de custo e quantidade, veio %+v", got)
	}
}

func TestSummarize_ListaVazia(t *testing.T) {

	// lista vazia de eventos
	eventos := []model.Event{}

	// chama a função
	s := service.Summarize("dev-123", "2026-12", eventos)

	// confere os valores
	if s.TotalEvents != 0 {
		t.Errorf("TotalEvents: esperava 0, veio %d", s.TotalEvents)
	}
	if s.TotalCostUSD != 0 {
		t.Errorf("TotalCostUSD: esperava 0, veio %v", s.TotalCostUSD)
	}
	if len(s.ByTool) != 0 {
		t.Errorf("ByTool: esperava map vazio, veio %d ferramenta(s): %+v", len(s.ByTool), s.ByTool)
	}
	if !s.LastActivity.IsZero() {
		t.Errorf("LastActivity: esperava data zerada (sem atividade), veio %v", s.LastActivity)
	}
}
