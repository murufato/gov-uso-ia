package service_test

import (
	"testing"
	"time"

	"github.com/murufato/gov-uso-ia/api/internal/model"
	"github.com/murufato/gov-uso-ia/api/internal/service"
)

func TestValidate(t *testing.T) {
	now := time.Date(2026, 12, 15, 12, 0, 0, 0, time.UTC) // agora travado em uma data fixa

	// um evento que passa em todas as regras
	valido := model.EventInput{
		EventID:     "8f14e45f-ceea-4c6a-a1b2-3d4e5f6a7b8c",
		DeveloperID: "dev-123",
		Tool:        "devin",
		Quantity:    12.5,
		CostUSD:     new(28.13),                               // cost_usd validar 0
		Timestamp:   now.Add(-time.Hour).Format(time.RFC3339), // 1h antes do now
	}

	// funções que estragam um campo (reaproveitadas na tabela)
	toolInvalida := func(e *model.EventInput) { e.Tool = "claude" }
	quantidadeZero := func(e *model.EventInput) { e.Quantity = 0 }
	// cost_usd validar 0
	custoNegativo := func(e *model.EventInput) { e.CostUSD = new(-1.0) }

	// tabela de cenários
	// cada linha estraga um ou mais campos
	casos := []struct {
		nome       string
		mudar      func(e *model.EventInput)
		wantCampos []string // campos que devem dar erro, na ordem do Validate (nil = nenhum)
	}{
		{"evento válido", func(e *model.EventInput) {}, nil},
		{"event_id inválido", func(e *model.EventInput) { e.EventID = "z" + e.EventID[1:] }, []string{"event_id"}},
		{"id do desenvolvedor vazio", func(e *model.EventInput) { e.DeveloperID = "" }, []string{"developer_id"}},
		{"tool inválida", toolInvalida, []string{"tool"}},
		{"quantidade inválida", quantidadeZero, []string{"quantity"}},
		{"custo inválido", custoNegativo, []string{"cost_usd"}},
		{"timestamp no futuro", func(e *model.EventInput) { e.Timestamp = now.Add(time.Hour).Format(time.RFC3339) }, []string{"timestamp"}},

		// bordas
		{"borda: timestamp igual ao now", func(e *model.EventInput) { e.Timestamp = now.Format(time.RFC3339) }, nil},
		{"borda: developer_id só com espaços", func(e *model.EventInput) { e.DeveloperID = "   " }, []string{"developer_id"}},
		{"borda: timestamp ausente", func(e *model.EventInput) { e.Timestamp = "" }, []string{"timestamp"}},
		// cost_usd validar 0
		{"cost_usd ausente", func(e *model.EventInput) { e.CostUSD = nil }, []string{"cost_usd"}},
		{"borda: cost_usd igual a 0", func(e *model.EventInput) { e.CostUSD = new(0.0) }, nil},

		{"timestamp em formato inválido", func(e *model.EventInput) { e.Timestamp = "15/12/2026" }, []string{"timestamp"}},
		{"timestamp inválido junto com tool inválida", func(e *model.EventInput) {
			toolInvalida(e)
			e.Timestamp = "15/12/2026"
		}, []string{"tool", "timestamp"}},

		// vários erros juntos: prova que o Validate não para no primeiro
		{"vários erros juntos", func(e *model.EventInput) {
			toolInvalida(e)
			quantidadeZero(e)
			custoNegativo(e)
		}, []string{"tool", "quantity", "cost_usd"}},
	}

	for _, c := range casos {
		t.Run(c.nome, func(t *testing.T) {
			e := valido
			c.mudar(&e) // estraga os campos do caso

			_, erros := service.Validate(e, now)

			// 1. quantidade de erros
			if len(erros) != len(c.wantCampos) {
				t.Fatalf("esperava %d erro(s) %v, veio %d: %+v", len(c.wantCampos), c.wantCampos, len(erros), erros)
			}

			// 2. cada erro no campo certo, na ordem
			for i, campo := range c.wantCampos {
				if erros[i].Field != campo {
					t.Errorf("erro %d: esperava campo %q, veio %q", i, campo, erros[i].Field)
				}
			}
		})
	}
}
