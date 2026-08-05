package dto

import "time"

// CallNextRequest represents request body for POST /mpp/v1/loket/call
type CallNextRequest struct {
	LoketID string `json:"loket_id" binding:"required,uuid"`
}

// CallResponse represents response for successfully calling an antrian
type CallResponse struct {
	SessionID  string    `json:"session_id"`
	AntrianID  string    `json:"antrian_id"`
	Nomor      string    `json:"nomor"`
	InstansiID string    `json:"instansi_id"`
	LoketID    string    `json:"loket_id"`
	CalledAt   time.Time `json:"called_at"`
}

// FinishRequest represents request body for POST /mpp/v1/loket/finish
type FinishRequest struct {
	SessionID       string  `json:"session_id" binding:"required,uuid"`
	Outcome         string  `json:"outcome" binding:"required,oneof=DONE HOLD TRANSFERRED"`
	TargetLayananID *string `json:"target_layanan_id,omitempty"` // Required if Outcome == TRANSFERRED
}

// ActiveCall represents a currently serving antrian for display
type ActiveCall struct {
	AntrianID string    `json:"antrian_id"`
	Nomor     string    `json:"nomor"`
	LoketID   string    `json:"loket_id"`
	LoketName string    `json:"loket_name"`
	CalledAt  time.Time `json:"called_at"`
}
