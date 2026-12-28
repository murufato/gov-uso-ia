package service

import (
	"math"
	"time"

	"github.com/murufato/gov-uso-ia/api/internal/model"
)

type SummaryByTool struct {
	Quantity float64 `json:"quantity"`
	CostUSD  float64 `json:"cost_usd"`
	Events   int     `json:"events"`
}

type Summary struct {
	DeveloperID  string                   `json:"developer_id"`
	Month        string                   `json:"month"`
	TotalCostUSD float64                  `json:"total_cost_usd"`
	TotalEvents  int                      `json:"total_events"`
	ByTool       map[string]SummaryByTool `json:"by_tool"`
	LastActivity time.Time                `json:"last_activity"`
}

func Summarize(developerID string, month string, events []model.Event) Summary {
	// cria o summary que vai voltar como resposta
	s := Summary{
		DeveloperID: developerID,
		Month:       month,
		ByTool:      make(map[string]SummaryByTool),
	}

	for _, e := range events {
		// cost_usd validar 0
		var cost float64
		if e.CostUSD != nil {
			cost = *e.CostUSD
		}

		// soma os totais
		s.TotalCostUSD += cost
		s.TotalEvents++

		// incrementa o mapa de ferramentas
		t := s.ByTool[e.Tool] // se não tiver chave vem zerado
		t.Quantity += e.Quantity
		t.CostUSD += cost
		t.Events++
		s.ByTool[e.Tool] = t // grava os valores atualizados de volta no map

		// guarda a última atividade
		if e.Timestamp.After(s.LastActivity) {
			s.LastActivity = e.Timestamp
		}

	}

	// arredonda só no fim, para não acumular erro a cada soma
	s.TotalCostUSD = round(s.TotalCostUSD)
	for tool, t := range s.ByTool {
		t.Quantity = round(t.Quantity)
		t.CostUSD = round(t.CostUSD)
		s.ByTool[tool] = t
	}

	return s
}

// round tira o ruído do float (4.3999999999999995 vira 4.4), com 6 casas
// porque o custo de poucos tokens pode ser menor que 1 centavo
func round(v float64) float64 {
	return math.Round(v*1e6) / 1e6
}
