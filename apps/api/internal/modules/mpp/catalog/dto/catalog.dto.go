package dto

// InstansiResponse represents the response for an instansi
type InstansiResponse struct {
	ID             string                 `json:"id"`
	Name           string                 `json:"name"`
	Slug           string                 `json:"slug"`
	Prefix         string                 `json:"prefix"`
	Description    *string                `json:"description,omitempty"`
	LogoURL        *string                `json:"logo_url,omitempty"`
	OperatingHours map[string]interface{} `json:"operating_hours"`
	QueueMode      string                 `json:"queue_mode"`
}

// JenisLayananResponse represents the response for a jenis layanan
type JenisLayananResponse struct {
	ID                     string                  `json:"id"`
	InstansiID             string                  `json:"instansi_id"`
	Name                   string                  `json:"name"`
	Description            *string                 `json:"description,omitempty"`
	EstimasiDurasiMenit    int                     `json:"estimasi_durasi_menit"`
	RequiresFoVerification bool                    `json:"requires_fo_verification"`
	SyaratDokumen          []SyaratDokumenResponse `json:"syarat_dokumen"`
}

// SyaratDokumenResponse represents the response for a syarat dokumen
type SyaratDokumenResponse struct {
	ID         string  `json:"id"`
	Name       string  `json:"name"`
	IsRequired bool    `json:"is_required"`
	Notes      *string `json:"notes,omitempty"`
	Sort       int     `json:"sort"`
}
