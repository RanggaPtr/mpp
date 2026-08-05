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
