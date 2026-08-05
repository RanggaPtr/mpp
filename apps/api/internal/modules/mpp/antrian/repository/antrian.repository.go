package repository

import (
	"context"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/ndollem/mpp/apps/api/internal/modules/mpp/antrian/domain"
)

type AntrianRepository struct {
	db *pgxpool.Pool
}

func NewAntrianRepository(db *pgxpool.Pool) *AntrianRepository {
	return &AntrianRepository{db: db}
}

// Create inserts a new antrian record
func (r *AntrianRepository) Create(ctx context.Context, a *domain.Antrian) error {
	query := `
		INSERT INTO mpp.antrian (
			booking_id, pemohon_id, instansi_id, jenis_layanan_id,
			nomor, nomor_seq, queue_date, source, status, queued_at
		) VALUES (
			$1, $2, $3, $4, $5, $6, $7, $8, $9, NOW()
		) RETURNING id, queued_at, created_at, updated_at
	`
	return r.db.QueryRow(ctx, query,
		a.BookingID, a.PemohonID, a.InstansiID, a.JenisLayananID,
		a.Nomor, a.NomorSeq, a.QueueDate, a.Source, a.Status,
	).Scan(&a.ID, &a.QueuedAt, &a.CreatedAt, &a.UpdatedAt)
}

// UpdateStatusCall updates antrian status to SERVING, increments call_count and sets called_at and loket_id
func (r *AntrianRepository) UpdateStatusCall(ctx context.Context, id string, loketID string) error {
	query := `
		UPDATE mpp.antrian
		SET status = 'SERVING', 
		    call_count = call_count + 1, 
		    called_at = NOW(), 
		    loket_id = $2, 
		    updated_at = NOW()
		WHERE id = $1 AND deleted_at IS NULL
	`
	_, err := r.db.Exec(ctx, query, id, loketID)
	return err
}

// UpdateStatusDone updates antrian status to DONE, HOLD, or TRANSFERRED
func (r *AntrianRepository) UpdateStatusDone(ctx context.Context, id, status string) error {
	query := `
		UPDATE mpp.antrian
		SET status = $2, 
		    done_at = CASE WHEN $2 = 'DONE' THEN NOW() ELSE NULL END, 
		    updated_at = NOW()
		WHERE id = $1 AND deleted_at IS NULL
	`
	_, err := r.db.Exec(ctx, query, id, status)
	return err
}
