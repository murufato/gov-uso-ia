package model

import "time"

// estruturas que ficam nesse doc são as que trafegam por todo o projeto
// Event representa o evento do consumo de uma ferramenta de IA pelo dev
type Event struct {
	EventID     string    `json:"event_id"`
	DeveloperID string    `json:"developer_id"`
	Tool        string    `json:"tool"`
	Quantity    float64   `json:"quantity"`
	CostUSD     float64   `json:"cost_usd"`
	Timestamp   time.Time `json:"timestamp"`
}
