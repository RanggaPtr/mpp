package repository

import (
	"context"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	antrianDomain "github.com/ndollem/mpp/apps/api/internal/modules/mpp/antrian/domain"
	"github.com/ndollem/mpp/apps/api/internal/modules/mpp/loket/domain"
)

type LoketRepository struct {
	db *pgxpool.Pool
}

func NewLoketRepository(db *pgxpool.Pool) *LoketRepository {
	return &LoketRepository{db: db}
}

// GetLoketByID retrieves loket by ID
func (r *LoketRepository) GetLoketByID(ctx context.Context, id string) (*domain.Loket, error) {
	query := `
		SELECT id, instansi_id, name, is_active, last_idle_at, created_at, updated_at
		FROM mpp.loket
		WHERE id = $1 AND deleted_at IS NULL
	`
	var l domain.Loket
	err := r.db.QueryRow(ctx, query, id).Scan(
		&l.ID, &l.InstansiID, &l.Name, &l.IsActive, &l.LastIdleAt, &l.CreatedAt, &l.UpdatedAt,
	)
	if err != nil {
		if err == pgx.ErrNoRows {
			return nil, nil
		}
		return nil, err
	}
	return &l, nil
}

// GetNextAntrian retrieves the next waiting antrian for an instansi (FIFO with priority), locks it
func (r *LoketRepository) GetNextAntrian(ctx context.Context, instansiID string) (*antrianDomain.Antrian, error) {
	query := `
		SELECT id, booking_id, pemohon_id, instansi_id, jenis_layanan_id, nomor, nomor_seq, queue_date, source, status, queued_at
		FROM mpp.antrian
		WHERE instansi_id = $1 AND status = 'WAITING' AND deleted_at IS NULL
		ORDER BY priority DESC, queued_at ASC
		LIMIT 1
		FOR UPDATE SKIP LOCKED
	`
	var a antrianDomain.Antrian
	err := r.db.QueryRow(ctx, query, instansiID).Scan(
		&a.ID, &a.BookingID, &a.PemohonID, &a.InstansiID, &a.JenisLayananID,
		&a.Nomor, &a.NomorSeq, &a.QueueDate, &a.Source, &a.Status, &a.QueuedAt,
	)
	if err != nil {
		if err == pgx.ErrNoRows {
			return nil, nil
		}
		return nil, err
	}
	return &a, nil
}

// CreateServingSession creates a new serving session
func (r *LoketRepository) CreateServingSession(ctx context.Context, session *domain.ServingSession) error {
	query := `
		INSERT INTO mpp.serving_session (antrian_id, loket_id, started_at)
		VALUES ($1, $2, NOW())
		RETURNING id, started_at, created_at
	`
	return r.db.QueryRow(ctx, query, session.AntrianID, session.LoketID).Scan(&session.ID, &session.StartedAt, &session.CreatedAt)
}
