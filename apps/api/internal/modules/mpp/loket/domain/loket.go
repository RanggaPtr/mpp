package domain

import "time"

type Loket struct {
	ID           string    `json:"id"`
	InstansiID   string    `json:"instansi_id"`
	Name         string    `json:"name"`
	IsActive     bool      `json:"is_active"`
	LastIdleAt   time.Time `json:"last_idle_at"`
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`
}

type ServingSession struct {
	ID        string     `json:"id"`
	AntrianID string     `json:"antrian_id"`
	LoketID   string     `json:"loket_id"`
	StartedAt time.Time  `json:"started_at"`
	EndedAt   *time.Time `json:"ended_at,omitempty"`
	Outcome   *string    `json:"outcome,omitempty"`
	CreatedAt time.Time  `json:"created_at"`
}
