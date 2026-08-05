package domain

import "time"

// Instansi represents an agency in the MPP
type Instansi struct {
	ID             string                 `json:"id"`
	CompanyID      string                 `json:"company_id"`
	Name           string                 `json:"name"`
	Slug           string                 `json:"slug"`
	Prefix         string                 `json:"prefix"`
	Description    *string                `json:"description,omitempty"`
	LogoURL        *string                `json:"logo_url,omitempty"`
	OperatingHours map[string]interface{} `json:"operating_hours"`
	QueueMode      string                 `json:"queue_mode"`
	IsActive       bool                   `json:"is_active"`
	CreatedAt      time.Time              `json:"created_at"`
	UpdatedAt      time.Time              `json:"updated_at"`
}

// JenisLayanan represents a service type
type JenisLayanan struct {
	ID                     string          `json:"id"`
	InstansiID             string          `json:"instansi_id"`
	Name                   string          `json:"name"`
	Description            *string         `json:"description,omitempty"`
	EstimasiDurasiMenit    int             `json:"estimasi_durasi_menit"`
	RequiresFoVerification bool            `json:"requires_fo_verification"`
	IsActive               bool            `json:"is_active"`
	SyaratDokumen          []SyaratDokumen `json:"syarat_dokumen"`
}

// SyaratDokumen represents a document requirement for a service
type SyaratDokumen struct {
	ID             string  `json:"id"`
	JenisLayananID string  `json:"jenis_layanan_id"`
	Name           string  `json:"name"`
	IsRequired     bool    `json:"is_required"`
	Notes          *string `json:"notes,omitempty"`
	Sort           int     `json:"sort"`
}
