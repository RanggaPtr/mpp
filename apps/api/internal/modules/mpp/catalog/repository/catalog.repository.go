package repository

import (
	"context"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/ndollem/mpp/apps/api/internal/modules/mpp/catalog/domain"
)

type CatalogRepository struct {
	db *pgxpool.Pool
}

func NewCatalogRepository(db *pgxpool.Pool) *CatalogRepository {
	return &CatalogRepository{db: db}
}

// ListInstansi retrieves all active agencies for a company
func (r *CatalogRepository) ListInstansi(ctx context.Context, companyID string) ([]domain.Instansi, error) {
	query := `
		SELECT id, company_id, name, slug, prefix, description, logo_url, operating_hours, queue_mode, is_active, created_at, updated_at
		FROM mpp.instansi
		WHERE company_id = $1 AND is_active = TRUE AND deleted_at IS NULL
		ORDER BY name ASC
	`
	rows, err := r.db.Query(ctx, query, companyID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var result []domain.Instansi
	for rows.Next() {
		var i domain.Instansi
		err := rows.Scan(
			&i.ID, &i.CompanyID, &i.Name, &i.Slug, &i.Prefix, &i.Description, &i.LogoURL,
			&i.OperatingHours, &i.QueueMode, &i.IsActive, &i.CreatedAt, &i.UpdatedAt,
		)
		if err != nil {
			return nil, err
		}
		result = append(result, i)
	}
	return result, rows.Err()
}

// GetInstansiByID retrieves a single agency by ID
func (r *CatalogRepository) GetInstansiByID(ctx context.Context, id string) (*domain.Instansi, error) {
	query := `
		SELECT id, company_id, name, slug, prefix, description, logo_url, operating_hours, queue_mode, is_active, created_at, updated_at
		FROM mpp.instansi
		WHERE id = $1 AND deleted_at IS NULL
	`
	var i domain.Instansi
	err := r.db.QueryRow(ctx, query, id).Scan(
		&i.ID, &i.CompanyID, &i.Name, &i.Slug, &i.Prefix, &i.Description, &i.LogoURL,
		&i.OperatingHours, &i.QueueMode, &i.IsActive, &i.CreatedAt, &i.UpdatedAt,
	)
	if err != nil {
		if err == pgx.ErrNoRows {
			return nil, nil
		}
		return nil, err
	}
	return &i, nil
}

// ListLayananByInstansi retrieves all services of an agency, including their document requirements
func (r *CatalogRepository) ListLayananByInstansi(ctx context.Context, instansiID string) ([]domain.JenisLayanan, error) {
	query := `
		SELECT 
			jl.id, jl.instansi_id, jl.name, jl.description, jl.estimasi_durasi_menit, jl.requires_fo_verification, jl.is_active,
			sd.id, sd.jenis_layanan_id, sd.name, sd.is_required, sd.notes, sd.sort
		FROM mpp.jenis_layanan jl
		LEFT JOIN mpp.syarat_dokumen sd ON sd.jenis_layanan_id = jl.id
		WHERE jl.instansi_id = $1 AND jl.is_active = TRUE AND jl.deleted_at IS NULL
		ORDER BY jl.name ASC, sd.sort ASC
	`
	rows, err := r.db.Query(ctx, query, instansiID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	layananMap := make(map[string]*domain.JenisLayanan)
	var result []domain.JenisLayanan
	var orderedIDs []string

	for rows.Next() {
		var jl domain.JenisLayanan
		var sd domain.SyaratDokumen
		var sdID, sdJenisLayananID, sdName, sdNotes *string
		var sdIsRequired *bool
		var sdSort *int

		err := rows.Scan(
			&jl.ID, &jl.InstansiID, &jl.Name, &jl.Description, &jl.EstimasiDurasiMenit, &jl.RequiresFoVerification, &jl.IsActive,
			&sdID, &sdJenisLayananID, &sdName, &sdIsRequired, &sdNotes, &sdSort,
		)
		if err != nil {
			return nil, err
		}

		if _, exists := layananMap[jl.ID]; !exists {
			jl.SyaratDokumen = []domain.SyaratDokumen{}
			layananMap[jl.ID] = &jl
			orderedIDs = append(orderedIDs, jl.ID)
		}

		if sdID != nil {
			sd.ID = *sdID
			if sdJenisLayananID != nil { sd.JenisLayananID = *sdJenisLayananID }
			if sdName != nil { sd.Name = *sdName }
			if sdIsRequired != nil { sd.IsRequired = *sdIsRequired }
			if sdNotes != nil { sd.Notes = sdNotes }
			if sdSort != nil { sd.Sort = *sdSort }
			layananMap[jl.ID].SyaratDokumen = append(layananMap[jl.ID].SyaratDokumen, sd)
		}
	}

	for _, id := range orderedIDs {
		result = append(result, *layananMap[id])
	}

	return result, rows.Err()
}
