package repository

import (
	"context"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/ndollem/mpp/apps/api/internal/modules/mpp/booking/domain"
)

type BookingRepository struct {
	db *pgxpool.Pool
}

func NewBookingRepository(db *pgxpool.Pool) *BookingRepository {
	return &BookingRepository{db: db}
}

// Create inserts a new booking
func (r *BookingRepository) Create(ctx context.Context, b *domain.Booking) error {
	query := `
		INSERT INTO mpp.booking (pemohon_id, instansi_id, jenis_layanan_id, tanggal, channel, status)
		VALUES ($1, $2, $3, $4, $5, $6)
		RETURNING id, created_at, updated_at
	`
	return r.db.QueryRow(ctx, query, 
		b.PemohonID, b.InstansiID, b.JenisLayananID, b.Tanggal, b.Channel, b.Status,
	).Scan(&b.ID, &b.CreatedAt, &b.UpdatedAt)
}

// GetByID retrieves a booking by ID
func (r *BookingRepository) GetByID(ctx context.Context, id string) (*domain.Booking, error) {
	query := `
		SELECT id, pemohon_id, instansi_id, jenis_layanan_id, tanggal, channel, qr_token, qr_expires_at, status, checked_in_at, created_at, updated_at
		FROM mpp.booking
		WHERE id = $1 AND deleted_at IS NULL
	`
	var b domain.Booking
	err := r.db.QueryRow(ctx, query, id).Scan(
		&b.ID, &b.PemohonID, &b.InstansiID, &b.JenisLayananID, &b.Tanggal, 
		&b.Channel, &b.QRToken, &b.QRExpiresAt, &b.Status, &b.CheckedInAt, &b.CreatedAt, &b.UpdatedAt,
	)
	if err != nil {
		if err == pgx.ErrNoRows {
			return nil, nil
		}
		return nil, err
	}
	return &b, nil
}

// UpdateStatus updates the status of a booking
func (r *BookingRepository) UpdateStatus(ctx context.Context, id, status string) error {
	query := `
		UPDATE mpp.booking
		SET status = $1, updated_at = NOW()
		WHERE id = $2 AND deleted_at IS NULL
	`
	_, err := r.db.Exec(ctx, query, status, id)
	return err
}

// UpdateQRToken updates qr_token and qr_expires_at for a given booking if it doesn't already have one
func (r *BookingRepository) UpdateQRToken(ctx context.Context, id string, token string, expiresAt time.Time) (*domain.Booking, error) {
	query := `
		UPDATE mpp.booking
		SET qr_token = $1, qr_expires_at = $2, updated_at = NOW()
		WHERE id = $3 AND status = 'BOOKED' AND qr_token IS NULL AND deleted_at IS NULL
		RETURNING id, pemohon_id, instansi_id, jenis_layanan_id, tanggal, channel, qr_token, qr_expires_at, status, checked_in_at, created_at, updated_at
	`
	var b domain.Booking
	err := r.db.QueryRow(ctx, query, token, expiresAt, id).Scan(
		&b.ID, &b.PemohonID, &b.InstansiID, &b.JenisLayananID, &b.Tanggal, 
		&b.Channel, &b.QRToken, &b.QRExpiresAt, &b.Status, &b.CheckedInAt, &b.CreatedAt, &b.UpdatedAt,
	)
	if err != nil {
		if err == pgx.ErrNoRows {
			return nil, nil // Return nil if it couldn't update (e.g. not BOOKED or already has token)
		}
		return nil, err
	}
	return &b, nil
}

// GetByQRToken retrieves a booking by its QR token
func (r *BookingRepository) GetByQRToken(ctx context.Context, token string) (*domain.Booking, error) {
	query := `
		SELECT id, pemohon_id, instansi_id, jenis_layanan_id, tanggal, channel, qr_token, qr_expires_at, status, checked_in_at, created_at, updated_at
		FROM mpp.booking
		WHERE qr_token = $1 AND deleted_at IS NULL
	`
	var b domain.Booking
	err := r.db.QueryRow(ctx, query, token).Scan(
		&b.ID, &b.PemohonID, &b.InstansiID, &b.JenisLayananID, &b.Tanggal, 
		&b.Channel, &b.QRToken, &b.QRExpiresAt, &b.Status, &b.CheckedInAt, &b.CreatedAt, &b.UpdatedAt,
	)
	if err != nil {
		if err == pgx.ErrNoRows {
			return nil, nil
		}
		return nil, err
	}
	return &b, nil
}

// UpdateStatusCheckIn updates booking status to CHECKED_IN and sets checked_in_at
func (r *BookingRepository) UpdateStatusCheckIn(ctx context.Context, id string) error {
	query := `
		UPDATE mpp.booking
		SET status = 'CHECKED_IN', checked_in_at = NOW(), updated_at = NOW()
		WHERE id = $1 AND status = 'BOOKED' AND deleted_at IS NULL
	`
	_, err := r.db.Exec(ctx, query, id)
	return err
}
