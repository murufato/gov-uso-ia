package model

import "time"

// Event é o consumo de uma ferramenta de IA por um dev, usado em todas as camadas
type Event struct {
	EventID     string    `json:"event_id"`
	DeveloperID string    `json:"developer_id"`
	Tool        string    `json:"tool"`
	Quantity    float64   `json:"quantity"`
	CostUSD     *float64  `json:"cost_usd"` // cost_usd validar 0
	Timestamp   time.Time `json:"timestamp"`
}

// EventInput é o evento como chega no POST, com o timestamp ainda em texto
type EventInput struct {
	EventID     string   `json:"event_id"`
	DeveloperID string   `json:"developer_id"`
	Tool        string   `json:"tool"`
	Quantity    float64  `json:"quantity"`
	CostUSD     *float64 `json:"cost_usd"`
	Timestamp   string   `json:"timestamp"`
}
