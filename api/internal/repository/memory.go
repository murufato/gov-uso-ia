package repository

import (
	"context"
	"slices"
	"sync"

	"github.com/murufato/gov-uso-ia/api/internal/model"
)

// Memory guarda os eventos em memória (usado para rodar local e nos testes)
type Memory struct {
	mu    sync.RWMutex             // protege os maps de acessos simultâneos
	byDev map[string][]model.Event // eventos por developer_id
	ids   map[string]bool          // event_ids já salvos, para detectar duplicado (409)
}

// NewMemory cria um Memory com os maps já inicializados
func NewMemory() *Memory {
	return &Memory{
		byDev: make(map[string][]model.Event),
		ids:   make(map[string]bool),
	}
}

// 1. SALVAR O EVENTO
// Save guarda um evento; devolve ErrDuplicate se o event_id já existir
func (m *Memory) Save(ctx context.Context, e model.Event) error {
	m.mu.Lock()         // tranca para escrita
	defer m.mu.Unlock() // destranca quando a função terminar

	// verifica se o id ja existe
	if m.ids[e.EventID] {
		return ErrDuplicate // declarado em repository.go
	}

	// guarda e marca como visto
	m.byDev[e.DeveloperID] = append(m.byDev[e.DeveloperID], e)
	m.ids[e.EventID] = true

	return nil
}

// 2. LISTAR EVENTOS POR DEV
// ListByDeveloper devolve até limit eventos do developer, do mais recente para o mais antigo
func (m *Memory) ListByDeveloper(ctx context.Context, developerID string, limit int) ([]model.Event, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()

	// cópia para não mexer na lista guardada
	events := slices.Clone(m.byDev[developerID])

	// ordena por mais recente primeiro
	slices.SortFunc(events, func(a, b model.Event) int {
		return b.Timestamp.Compare(a.Timestamp)
	})

	// corta no limit
	if len(events) > limit {
		events = events[:limit]
	}

	return events, nil
}

// 3. LISTAR EVENTO PELO MES
// ListByMonth devolve todos os eventos do developer no mês "YYYY-MM" (em UTC)
func (m *Memory) ListByMonth(ctx context.Context, developerID string, month string) ([]model.Event, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()

	var events []model.Event
	for _, e := range m.byDev[developerID] {
		if e.Timestamp.UTC().Format("2006-01") == month {
			events = append(events, e)
		}
	}

	return events, nil
}

// ListDevelopers devolve as chaves do map, ordenadas
func (m *Memory) ListDevelopers(ctx context.Context) ([]string, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()

	devs := make([]string, 0, len(m.byDev))
	for dev := range m.byDev {
		devs = append(devs, dev)
	}
	slices.Sort(devs)

	return devs, nil
}

// 4. PING PARA VERIFICAR SE O SERVIDOR RESPONDE
// Ping sempre responde ok, existe só para cumprir a interface
func (m *Memory) Ping(ctx context.Context) error {
	return nil
}
