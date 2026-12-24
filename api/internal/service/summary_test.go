package service_test

import (
	"testing"
	"time"

	"github.com/murufato/gov-uso-ia/api/internal/model"
	"github.com/murufato/gov-uso-ia/api/internal/service"
)

func TestSummarize_VariasFerramentas(t *testing.T) {

	// declaracao de datas fixas para teste
	d1 := time.Date(2026, 12, 1, 10, 0, 0, 0, time.UTC)
	d2 := time.Date(2026, 12, 5, 10, 0, 0, 0, time.UTC)
	d3 := time.Date(2026, 12, 9, 10, 0, 0, 0, time.UTC)

	// declaracao dos eventos de teste
	eventos := []model.Event{
		{Tool: "devin", Quantity: 2, CostUSD: 10, Timestamp: d1},
		{Tool: "copilot", Quantity: 15, CostUSD: 0.5, Timestamp: d3}, // +recente
		{Tool: "devin", Quantity: 3, CostUSD: 5, Timestamp: d2},
	}

	// declaracao das variaveis validadas para comparacao
	wantTotalEventos := 3
	wantTotalCostUSD := 15.5
	wantByTool := map[string]service.SummaryByTool{
		"copilot": {Quantity: 15, CostUSD: 0.5, Events: 1},
		"devin":   {Quantity: 5, CostUSD: 15, Events: 2},
		"bedrock": {Quantity: 0, CostUSD: 0, Events: 0},
	}
	wantLastActivity := d3

	// chamada da funcao
	s := service.Summarize("dev-123", "2026-12", eventos)

	// 1. confere os totais
	if s.TotalEvents != wantTotalEventos {
		t.Errorf("TotalEvents: esperava %d, veio %d", wantTotalEventos, s.TotalEvents)
	}
	if s.TotalCostUSD != wantTotalCostUSD {
		t.Errorf("TotalCostUSD: esperava %v, veio %v", wantTotalCostUSD, s.TotalCostUSD)
	}

	// 2. confere o por ferramenta
	for tool, want := range wantByTool {
		got, tool_exist := s.ByTool[tool]

		if !tool_exist { // evita casos onde não houve consumo (nesse caso bedrock)
			continue
		}

		if got.Events != want.Events || got.Quantity != want.Quantity || got.CostUSD != want.CostUSD {
			t.Errorf("Divergência %v\n esperava:%+v veio:%+v", tool, want, got)
		}
	}

	// 3. confere a última atividade
	if !s.LastActivity.Equal(wantLastActivity) {
		t.Errorf("LastActivity: esperava %v, veio %v", wantLastActivity, s.LastActivity)
	}
}

func TestSummarize_ListaVazia(t *testing.T) {

	//declaracao de uma lista vazia de eventos
	eventos := []model.Event{}

	// chamada da funcao
	s := service.Summarize("dev-123", "2026-12", eventos)

	// verificacao dos valores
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
