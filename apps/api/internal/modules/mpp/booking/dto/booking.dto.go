package dto

import "github.com/ndollem/mpp/apps/api/internal/modules/mpp/catalog/dto"

// CreateBookingRequest represents request body for POST /mpp/v1/booking
type CreateBookingRequest struct {
	// Pemohon data
	Name  string `json:"name" binding:"required,min=2,max=255"`
	Phone string `json:"phone" binding:"required"` // WhatsApp number
	Email string `json:"email" binding:"omitempty,email"`

	// Booking data
	InstansiID     string `json:"instansi_id" binding:"required,uuid"`
	JenisLayananID string `json:"jenis_layanan_id" binding:"required,uuid"`
	Tanggal        string `json:"tanggal" binding:"required"` // Format: YYYY-MM-DD
}

// BookingResponse represents response for booking endpoints
type BookingResponse struct {
	ID            string                      `json:"id"`
	PemohonID     string                      `json:"pemohon_id"`
	InstansiName  string                      `json:"instansi_name"`
	LayananName   string                      `json:"layanan_name"`
	Tanggal       string                      `json:"tanggal"`
	Channel       string                      `json:"channel"`
	Status        string                      `json:"status"`
	QRToken       *string                     `json:"qr_token,omitempty"` // populated in Slice 2
	SyaratDokumen []dto.SyaratDokumenResponse `json:"syarat_dokumen"`
	CreatedAt     string                      `json:"created_at"`
}

// AvailabilityResponse represents response for GET /mpp/v1/availability
type AvailabilityResponse struct {
	InstansiID     string `json:"instansi_id"`
	JenisLayananID string `json:"jenis_layanan_id,omitempty"`
	Tanggal        string `json:"tanggal"`
	Kuota          int    `json:"kuota"`
	Terpakai       int    `json:"terpakai"`
	Sisa           int    `json:"sisa"`
	Available      bool   `json:"available"`
}

// GenerateQRResponse represents response for POST /mpp/v1/booking/:id/qr
type GenerateQRResponse struct {
	ID          string `json:"id"`
	QRToken     string `json:"qr_token"`
	QRExpiresAt string `json:"qr_expires_at"`
}

// CheckInRequest represents request body for POST /mpp/v1/kiosk/check-in
type CheckInRequest struct {
	QRToken string `json:"qr_token" binding:"required"`
}

// CheckInResponse represents response for successful check-in
type CheckInResponse struct {
	BookingID      string `json:"booking_id"`
	Status         string `json:"status"`
	Message        string `json:"message"`
	AntrianID      string `json:"antrian_id,omitempty"`
	NomorAntrian   string `json:"nomor_antrian,omitempty"`
	InstansiID     string `json:"instansi_id,omitempty"`
	JenisLayananID string `json:"jenis_layanan_id,omitempty"`
}
