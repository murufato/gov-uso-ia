package repository

import (
	"context"
	"errors"

	"github.com/murufato/gov-uso-ia/api/internal/model"
)

type Repository interface {
	// guarda o evento
	Save(ctx context.Context, e model.Event) error

	// devolve os eventos mais recentes primeiro de um dev
	ListByDeveloper(ctx context.Context, developerID string, limit int) ([]model.Event, error)

	// devolve todos os eventos do developer no mês YYYY-MM
	ListByMonth(ctx context.Context, developerID string, month string) ([]model.Event, error)

	// devolve os developer_ids que têm eventos, em ordem alfabética
	ListDevelopers(ctx context.Context) ([]string, error)

	// diz se o banco está de pé
	Ping(ctx context.Context) error
}

// ErrDuplicate é devolvido pelo Save quando o event_id já existe
var ErrDuplicate = errors.New("o evento já existe")
