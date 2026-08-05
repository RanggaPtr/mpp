package repository

import (
	"context"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	antrianDomain "github.com/ndollem/mpp/apps/api/internal/modules/mpp/antrian/domain"
	"github.com/ndollem/mpp/apps/api/internal/modules/mpp/loket/domain"
	"github.com/ndollem/mpp/apps/api/internal/modules/mpp/loket/dto"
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

// GetServingSessionByID retrieves a serving session by ID
func (r *LoketRepository) GetServingSessionByID(ctx context.Context, id string) (*domain.ServingSession, error) {
	query := `
		SELECT id, antrian_id, loket_id, started_at, ended_at, outcome, created_at
		FROM mpp.serving_session
		WHERE id = $1
	`
	var s domain.ServingSession
	err := r.db.QueryRow(ctx, query, id).Scan(
		&s.ID, &s.AntrianID, &s.LoketID, &s.StartedAt, &s.EndedAt, &s.Outcome, &s.CreatedAt,
	)
	if err != nil {
		if err == pgx.ErrNoRows {
			return nil, nil
		}
		return nil, err
	}
	return &s, nil
}

// FinishServingSession sets ended_at and outcome for a session
func (r *LoketRepository) FinishServingSession(ctx context.Context, id, outcome string) error {
	query := `
		UPDATE mpp.serving_session
		SET ended_at = NOW(), outcome = $2
		WHERE id = $1 AND ended_at IS NULL
	`
	_, err := r.db.Exec(ctx, query, id, outcome)
	return err
}

// UpdateLoketIdle updates the last_idle_at timestamp for a loket
func (r *LoketRepository) UpdateLoketIdle(ctx context.Context, id string) error {
	query := `
		UPDATE mpp.loket
		SET last_idle_at = NOW(), updated_at = NOW()
		WHERE id = $1 AND deleted_at IS NULL
	`
	_, err := r.db.Exec(ctx, query, id)
	return err
}

// GetActiveCalls retrieves currently serving antrians (for display)
func (r *LoketRepository) GetActiveCalls(ctx context.Context) ([]*dto.ActiveCall, error) {
	query := `
		SELECT a.id, a.nomor, a.loket_id, l.name, a.called_at
		FROM mpp.antrian a
		JOIN mpp.loket l ON a.loket_id = l.id
		WHERE a.status = 'SERVING' AND a.deleted_at IS NULL
		ORDER BY a.called_at DESC
		LIMIT 10
	`
	rows, err := r.db.Query(ctx, query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var calls []*dto.ActiveCall
	for rows.Next() {
		var c dto.ActiveCall
		if err := rows.Scan(&c.AntrianID, &c.Nomor, &c.LoketID, &c.LoketName, &c.CalledAt); err != nil {
			return nil, err
		}
		calls = append(calls, &c)
	}
	return calls, nil
}
