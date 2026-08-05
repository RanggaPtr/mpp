package repository

import (
	"context"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/ndollem/mpp/apps/api/internal/modules/mpp/booking/domain"
)

type KuotaRepository struct {
	db *pgxpool.Pool
}

func NewKuotaRepository(db *pgxpool.Pool) *KuotaRepository {
	return &KuotaRepository{db: db}
}

// CheckAvailability queries the available quota for a given agency/service on a date
func (r *KuotaRepository) CheckAvailability(ctx context.Context, instansiID, layananID string, date string) (*domain.KuotaBooking, error) {
	// Query prefers service-specific quota (jenis_layanan_id is not null) over agency-wide
	// We use ORDER BY jenis_layanan_id NULLS LAST LIMIT 1 to pick service specific if both exist
	query := `
		SELECT id, instansi_id, jenis_layanan_id, tanggal, kuota, terpakai
		FROM mpp.kuota_booking
		WHERE instansi_id = $1 
		  AND tanggal = $2
		  AND (jenis_layanan_id = $3 OR jenis_layanan_id IS NULL)
		ORDER BY jenis_layanan_id NULLS LAST
		LIMIT 1
	`
	var k domain.KuotaBooking
	var jlID *string
	err := r.db.QueryRow(ctx, query, instansiID, date, layananID).Scan(
		&k.ID, &k.InstansiID, &jlID, &k.Tanggal, &k.Kuota, &k.Terpakai,
	)
	if err != nil {
		if err == pgx.ErrNoRows {
			return nil, nil // No quota defined for this date
		}
		return nil, err
	}
	
	if jlID != nil {
		k.JenisLayananID = jlID
	}
	return &k, nil
}

// AtomicIncrementKuota securely increments quota if not full
// Returns the updated quota, or an error if full/not found
func (r *KuotaRepository) AtomicIncrementKuota(ctx context.Context, instansiID, layananID string, date string) (*domain.KuotaBooking, error) {
	// BR-06: Atomic increment
	query := `
		UPDATE mpp.kuota_booking
		SET terpakai = terpakai + 1, updated_at = NOW()
		WHERE id = (
			SELECT id FROM mpp.kuota_booking
			WHERE instansi_id = $1 
			  AND tanggal = $2
			  AND (jenis_layanan_id = $3 OR jenis_layanan_id IS NULL)
			ORDER BY jenis_layanan_id NULLS LAST
			LIMIT 1
		)
		AND terpakai < kuota
		RETURNING id, instansi_id, jenis_layanan_id, tanggal, kuota, terpakai
	`
	var k domain.KuotaBooking
	var jlID *string
	err := r.db.QueryRow(ctx, query, instansiID, date, layananID).Scan(
		&k.ID, &k.InstansiID, &jlID, &k.Tanggal, &k.Kuota, &k.Terpakai,
	)
	if err != nil {
		if err == pgx.ErrNoRows {
			return nil, pgx.ErrNoRows // Means either no quota row, or it's full (terpakai >= kuota)
		}
		return nil, err
	}
	
	if jlID != nil {
		k.JenisLayananID = jlID
	}
	return &k, nil
}

// DecrementKuota securely decrements quota
func (r *KuotaRepository) DecrementKuota(ctx context.Context, instansiID, layananID string, date string) error {
	// BR-07: Restore quota on cancel
	query := `
		UPDATE mpp.kuota_booking
		SET terpakai = GREATEST(terpakai - 1, 0), updated_at = NOW()
		WHERE id = (
			SELECT id FROM mpp.kuota_booking
			WHERE instansi_id = $1 
			  AND tanggal = $2
			  AND (jenis_layanan_id = $3 OR jenis_layanan_id IS NULL)
			ORDER BY jenis_layanan_id NULLS LAST
			LIMIT 1
		)
	`
	_, err := r.db.Exec(ctx, query, instansiID, date, layananID)
	return err
}
