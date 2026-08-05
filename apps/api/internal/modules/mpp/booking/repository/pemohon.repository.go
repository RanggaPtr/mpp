package repository

import (
	"context"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/ndollem/mpp/apps/api/internal/modules/mpp/booking/domain"
)

type PemohonRepository struct {
	db *pgxpool.Pool
}

func NewPemohonRepository(db *pgxpool.Pool) *PemohonRepository {
	return &PemohonRepository{db: db}
}

// UpsertByPhone finds a pemohon by phone or creates a new one
func (r *PemohonRepository) UpsertByPhone(ctx context.Context, p *domain.Pemohon) error {
	// Note: We need a unique index on phone for ON CONFLICT to work.
	// But in migration 000003, phone has just an index, not a UNIQUE index.
	// Oh wait! Migration 000003: CREATE INDEX idx_pemohon_phone ON mpp.pemohon(phone);
	// It's NOT unique. We must use a select then insert/update approach if it's not unique.

	return r.upsertManual(ctx, p)
}

func (r *PemohonRepository) upsertManual(ctx context.Context, p *domain.Pemohon) error {
	// Start a transaction if needed, but since it's just a simple check, we can do it directly.
	
	// Try to find first
	queryFind := `SELECT id, name, email, created_at, updated_at FROM mpp.pemohon WHERE phone = $1 LIMIT 1`
	err := r.db.QueryRow(ctx, queryFind, p.Phone).Scan(&p.ID, &p.Name, &p.Email, &p.CreatedAt, &p.UpdatedAt)
	
	if err != nil {
		if err == pgx.ErrNoRows {
			// Insert
			queryInsert := `
				INSERT INTO mpp.pemohon (name, phone, email)
				VALUES ($1, $2, $3)
				RETURNING id, created_at, updated_at
			`
			return r.db.QueryRow(ctx, queryInsert, p.Name, p.Phone, p.Email).Scan(&p.ID, &p.CreatedAt, &p.UpdatedAt)
		}
		return err
	}

	// Update existing
	queryUpdate := `
		UPDATE mpp.pemohon 
		SET name = $1, email = $2, updated_at = NOW()
		WHERE id = $3
		RETURNING updated_at
	`
	return r.db.QueryRow(ctx, queryUpdate, p.Name, p.Email, p.ID).Scan(&p.UpdatedAt)
}
