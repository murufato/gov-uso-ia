package service

import (
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/murufato/gov-uso-ia/api/internal/model"
)

// estrutura para o armazenamento do erro
// não fica no model pq é utilizado só nesse arquivo
type FieldError struct {
	Field   string `json:"field"`
	Message string `json:"message"`
}

func Validate(e model.Event, now time.Time) []FieldError {
	var erros []FieldError

	// 1) se o id é UUID valido
	if _, err := uuid.Parse(e.EventID); err != nil {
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

	// 3) se tool está contido em -> devin, bedrock ou copilot
	switch e.Tool {
	case "devin", "copilot", "bedrock": //não executa nada, está dentro dos aceitados
	default: //appenda o erro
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

	// 5) se o custo é >= 0
	if e.CostUSD < 0 {
		erros = append(erros, FieldError{
			Field:   "cost_usd",
			Message: "deve ser maior ou igual a 0",
		})
	}

	// 6) se o timestamp não é vazio ou se não é uma data futura
	if e.Timestamp.IsZero() {
		erros = append(erros, FieldError{
			Field:   "timestamp",
			Message: "é obrigatório",
		})
	}
	if e.Timestamp.After(now) {
		erros = append(erros, FieldError{
			Field:   "timestamp",
			Message: "não deve ser posterior ao momento atual",
		})
	}

	return erros
}
