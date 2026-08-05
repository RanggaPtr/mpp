package domain

import "time"

// Pemohon represents an applicant
type Pemohon struct {
	ID        string    `json:"id"`
	Name      string    `json:"name"`
	Phone     *string   `json:"phone,omitempty"`
	Email     *string   `json:"email,omitempty"`
	NIKHash   *string   `json:"nik_hash,omitempty"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// KuotaBooking represents the quota for a specific date and agency/service
type KuotaBooking struct {
	ID             string    `json:"id"`
	InstansiID     string    `json:"instansi_id"`
	JenisLayananID *string   `json:"jenis_layanan_id,omitempty"` // NULL = agency-wide
	Tanggal        time.Time `json:"tanggal"`
	Kuota          int       `json:"kuota"`
	Terpakai       int       `json:"terpakai"`
	CreatedAt      time.Time `json:"created_at"`
	UpdatedAt      time.Time `json:"updated_at"`
}

// Booking represents a scheduled registration
type Booking struct {
	ID             string     `json:"id"`
	PemohonID      string     `json:"pemohon_id"`
	InstansiID     string     `json:"instansi_id"`
	JenisLayananID string     `json:"jenis_layanan_id"`
	Tanggal        time.Time  `json:"tanggal"`
	Channel        string     `json:"channel"`
	QRToken        *string    `json:"qr_token,omitempty"`
	QRExpiresAt    *time.Time `json:"qr_expires_at,omitempty"`
	Status         string     `json:"status"` // BOOKED, CHECKED_IN, EXPIRED, CANCELLED
	CheckedInAt    *time.Time `json:"checked_in_at,omitempty"`
	CreatedAt      time.Time  `json:"created_at"`
	UpdatedAt      time.Time  `json:"updated_at"`
	DeletedAt      *time.Time `json:"deleted_at,omitempty"`
}
