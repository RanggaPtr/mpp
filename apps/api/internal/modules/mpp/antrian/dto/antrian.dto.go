package dto

import "time"

// GenerateAntrianResponse represents response for generating a queue number
type GenerateAntrianResponse struct {
	AntrianID      string    `json:"antrian_id"`
	Nomor          string    `json:"nomor"`
	InstansiID     string    `json:"instansi_id"`
	JenisLayananID string    `json:"jenis_layanan_id"`
	Status         string    `json:"status"`
	QueuedAt       time.Time `json:"queued_at"`
}
