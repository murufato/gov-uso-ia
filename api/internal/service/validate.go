package service

import (
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/murufato/gov-uso-ia/api/internal/model"
)

// FieldError guarda o erro de validação de um campo
// fica aqui e não no model porque quem cria é o Validate
type FieldError struct {
	Field   string `json:"field"`
	Message string `json:"message"`
}

func Validate(e model.EventInput, now time.Time) (model.Event, []FieldError) {
	var erros []FieldError

	// 1) se o id é um UUID válido
	id, err := uuid.Parse(e.EventID)
	if err != nil {
		erros = append(erros, FieldError{
			Field:   "event_id",
			Message: "deve ser um UUID válido",
		})
	}

	// 2) se id do dev não está vazio
	if strings.TrimSpace(e.DeveloperID) == "" {
		erros = append(erros, FieldError{
			Field:   "developer_id",
			Message: "não deve ser vazio",
		})
	}

	// 3) se a tool é devin, copilot ou bedrock
	switch e.Tool {
	case "devin", "copilot", "bedrock": // válida, não faz nada
	default: // adiciona o erro
		erros = append(erros, FieldError{
			Field:   "tool",
			Message: "deve ser um de: devin, copilot, bedrock",
		})
	}

	// 4) se a quantidade é > 0
	if e.Quantity <= 0 {
		erros = append(erros, FieldError{
			Field:   "quantity",
			Message: "deve ser maior que 0",
		})
	}

	// 5) se o custo veio e é >= 0
	// cost_usd validar 0
	if e.CostUSD == nil {
		erros = append(erros, FieldError{
			Field:   "cost_usd",
			Message: "é obrigatório",
		})
	} else if *e.CostUSD < 0 {
		erros = append(erros, FieldError{
			Field:   "cost_usd",
			Message: "deve ser maior ou igual a 0",
		})
	}

	// timestamp: obrigatório, no formato certo e não futuro
	ts, err := time.Parse(time.RFC3339, e.Timestamp)
	switch {
	case e.Timestamp == "":
		erros = append(erros, FieldError{
			Field:   "timestamp",
			Message: "é obrigatório",
		})
	case err != nil:
		erros = append(erros, FieldError{
			Field:   "timestamp",
			Message: "deve estar no formato ISO-8601, ex.: 2026-12-15T10:30:00Z",
		})
	case ts.After(now):
		erros = append(erros, FieldError{
			Field:   "timestamp",
			Message: "não deve ser posterior ao momento atual",
		})
	}

	if len(erros) > 0 {
		return model.Event{}, erros
	}

	return model.Event{
		EventID:     id.String(), // sempre no mesmo formato, para o duplicado ser detectado
		DeveloperID: e.DeveloperID,
		Tool:        e.Tool,
		Quantity:    e.Quantity,
		CostUSD:     e.CostUSD,
		Timestamp:   ts,
	}, nil
}
