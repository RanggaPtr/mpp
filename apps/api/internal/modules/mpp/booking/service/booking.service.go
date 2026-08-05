package service

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"

	"github.com/ndollem/mpp/apps/api/internal/modules/mpp/booking/domain"
	"github.com/ndollem/mpp/apps/api/internal/modules/mpp/booking/dto"
	catalogDomain "github.com/ndollem/mpp/apps/api/internal/modules/mpp/catalog/domain"
	catalogDto "github.com/ndollem/mpp/apps/api/internal/modules/mpp/catalog/dto"
)

type BookingRepository interface {
	Create(ctx context.Context, b *domain.Booking) error
	GetByID(ctx context.Context, id string) (*domain.Booking, error)
	UpdateStatus(ctx context.Context, id, status string) error
	UpdateQRToken(ctx context.Context, id string, token string, expiresAt time.Time) (*domain.Booking, error)
	GetByQRToken(ctx context.Context, token string) (*domain.Booking, error)
	UpdateStatusCheckIn(ctx context.Context, id string) error
}

type KuotaRepository interface {
	CheckAvailability(ctx context.Context, instansiID, layananID string, date string) (*domain.KuotaBooking, error)
	AtomicIncrementKuota(ctx context.Context, instansiID, layananID string, date string) (*domain.KuotaBooking, error)
	DecrementKuota(ctx context.Context, instansiID, layananID string, date string) error
}

type PemohonRepository interface {
	UpsertByPhone(ctx context.Context, p *domain.Pemohon) error
}

type CatalogRepository interface {
	ListInstansi(ctx context.Context, companyID string) ([]catalogDomain.Instansi, error)
	GetInstansiByID(ctx context.Context, id string) (*catalogDomain.Instansi, error)
	ListLayananByInstansi(ctx context.Context, instansiID string) ([]catalogDomain.JenisLayanan, error)
}

type BookingService struct {
	bookingRepo BookingRepository
	kuotaRepo   KuotaRepository
	pemohonRepo PemohonRepository
	catalogRepo CatalogRepository
}

func NewBookingService(
	bookingRepo BookingRepository,
	kuotaRepo   KuotaRepository,
	pemohonRepo PemohonRepository,
	catalogRepo CatalogRepository,
) *BookingService {
	return &BookingService{
		bookingRepo: bookingRepo,
		kuotaRepo:   kuotaRepo,
		pemohonRepo: pemohonRepo,
		catalogRepo: catalogRepo,
	}
}

// CreateBooking creates a new booking if quota allows
func (s *BookingService) CreateBooking(ctx context.Context, req dto.CreateBookingRequest) (*dto.BookingResponse, error) {
	// 1. Validate tanggal (must be today or future)
	tanggalParsed, err := time.Parse("2006-01-02", req.Tanggal)
	if err != nil {
		return nil, errors.New("invalid tanggal format, expected YYYY-MM-DD")
	}
	
	// Strip time from current date for comparison
	now := time.Now().UTC()
	today := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, time.UTC)
	if tanggalParsed.Before(today) {
		return nil, errors.New("cannot book for a past date")
	}

	// 2. Validate instansi exists & is_active
	instansi, err := s.catalogRepo.GetInstansiByID(ctx, req.InstansiID)
	if err != nil {
		return nil, err
	}
	if instansi == nil || !instansi.IsActive {
		return nil, errors.New("instansi not found or inactive")
	}

	// 3. Validate jenis_layanan exists, belongs to instansi, is_active
	layanans, err := s.catalogRepo.ListLayananByInstansi(ctx, req.InstansiID)
	if err != nil {
		return nil, err
	}
	
	var selectedLayanan *catalogDto.JenisLayananResponse
	for _, l := range layanans {
		if l.ID == req.JenisLayananID {
			if !l.IsActive {
				return nil, errors.New("layanan is inactive")
			}
			
			// Map to DTO for the response later
			dtoLayanan := catalogDto.JenisLayananResponse{
				ID:                     l.ID,
				InstansiID:             l.InstansiID,
				Name:                   l.Name,
				RequiresFoVerification: l.RequiresFoVerification,
				SyaratDokumen:          []catalogDto.SyaratDokumenResponse{},
			}
			for _, sd := range l.SyaratDokumen {
				dtoLayanan.SyaratDokumen = append(dtoLayanan.SyaratDokumen, catalogDto.SyaratDokumenResponse{
					ID:         sd.ID,
					Name:       sd.Name,
					IsRequired: sd.IsRequired,
					Notes:      sd.Notes,
					Sort:       sd.Sort,
				})
			}
			selectedLayanan = &dtoLayanan
			break
		}
	}
	if selectedLayanan == nil {
		return nil, errors.New("layanan not found or does not belong to the specified instansi")
	}

	// 4. ⚡ Atomic kuota increment (BR-06)
	_, err = s.kuotaRepo.AtomicIncrementKuota(ctx, req.InstansiID, req.JenisLayananID, req.Tanggal)
	if err != nil {
		return nil, errors.New("QUOTA_FULL") // Special error string to return 409
	}

	// 5. Upsert pemohon (find by phone, or create new)
	pemohon := &domain.Pemohon{
		Name:  req.Name,
		Phone: &req.Phone,
	}
	if req.Email != "" {
		pemohon.Email = &req.Email
	}
	err = s.pemohonRepo.UpsertByPhone(ctx, pemohon)
	if err != nil {
		// Try to rollback quota if pemohon fails
		_ = s.kuotaRepo.DecrementKuota(ctx, req.InstansiID, req.JenisLayananID, req.Tanggal)
		return nil, fmt.Errorf("failed to save pemohon: %w", err)
	}

	// 6. Insert booking (status=BOOKED, channel=WEB)
	booking := &domain.Booking{
		PemohonID:      pemohon.ID,
		InstansiID:     req.InstansiID,
		JenisLayananID: req.JenisLayananID,
		Tanggal:        tanggalParsed,
		Channel:        "WEB",
		Status:         "BOOKED",
	}
	err = s.bookingRepo.Create(ctx, booking)
	if err != nil {
		// Rollback quota
		_ = s.kuotaRepo.DecrementKuota(ctx, req.InstansiID, req.JenisLayananID, req.Tanggal)
		return nil, fmt.Errorf("failed to create booking: %w", err)
	}

	// 7. Return BookingResponse with syarat_dokumen
	return &dto.BookingResponse{
		ID:            booking.ID,
		PemohonID:     booking.PemohonID,
		InstansiName:  instansi.Name,
		LayananName:   selectedLayanan.Name,
		Tanggal:       req.Tanggal,
		Channel:       booking.Channel,
		Status:        booking.Status,
		SyaratDokumen: selectedLayanan.SyaratDokumen,
		CreatedAt:     booking.CreatedAt.Format(time.RFC3339),
	}, nil
}

// CancelBooking cancels a booking and restores quota
func (s *BookingService) CancelBooking(ctx context.Context, id string) error {
	// 1. Get booking
	booking, err := s.bookingRepo.GetByID(ctx, id)
	if err != nil {
		return err
	}
	if booking == nil {
		return errors.New("booking not found")
	}

	// 2. Check status
	if booking.Status != "BOOKED" {
		return errors.New("only BOOKED status can be cancelled")
	}

	// 3. Check cancellation cutoff (BR-07) - for now, can cancel if today is before the booking date
	// Alternatively, allow cancellation up to the day of booking. Let's assume valid.

	// 4. Update status = CANCELLED
	err = s.bookingRepo.UpdateStatus(ctx, id, "CANCELLED")
	if err != nil {
		return err
	}

	// 5. Decrement kuota.terpakai
	dateStr := booking.Tanggal.Format("2006-01-02")
	return s.kuotaRepo.DecrementKuota(ctx, booking.InstansiID, booking.JenisLayananID, dateStr)
}

// CheckAvailability queries remaining quota
func (s *BookingService) CheckAvailability(ctx context.Context, instansiID, layananID, date string) (*dto.AvailabilityResponse, error) {
	// Validate date
	_, err := time.Parse("2006-01-02", date)
	if err != nil {
		return nil, errors.New("invalid date format, expected YYYY-MM-DD")
	}

	kuota, err := s.kuotaRepo.CheckAvailability(ctx, instansiID, layananID, date)
	if err != nil {
		return nil, err
	}

	if kuota == nil {
		return &dto.AvailabilityResponse{
			InstansiID:     instansiID,
			JenisLayananID: layananID,
			Tanggal:        date,
			Kuota:          0,
			Terpakai:       0,
			Sisa:           0,
			Available:      false,
		}, nil
	}

	sisa := kuota.Kuota - kuota.Terpakai
	jlID := ""
	if kuota.JenisLayananID != nil {
		jlID = *kuota.JenisLayananID
	}

	return &dto.AvailabilityResponse{
		InstansiID:     kuota.InstansiID,
		JenisLayananID: jlID,
		Tanggal:        date,
		Kuota:          kuota.Kuota,
		Terpakai:       kuota.Terpakai,
		Sisa:           sisa,
		Available:      sisa > 0,
	}, nil
}

// GetBooking retrieves a booking by ID
func (s *BookingService) GetBooking(ctx context.Context, id string) (*domain.Booking, error) {
	return s.bookingRepo.GetByID(ctx, id)
}

// GenerateQRToken generates or retrieves a valid QR token for a booking
func (s *BookingService) GenerateQRToken(ctx context.Context, bookingID string) (*dto.GenerateQRResponse, error) {
	// 1. Get Booking
	booking, err := s.bookingRepo.GetByID(ctx, bookingID)
	if err != nil {
		return nil, err
	}
	if booking == nil {
		return nil, errors.New("booking not found")
	}

	// 2. Validate status == BOOKED
	if booking.Status != "BOOKED" {
		return nil, errors.New("only BOOKED status can generate QR token")
	}

	now := time.Now().UTC()

	// 3. Check if already has a valid token
	if booking.QRToken != nil && booking.QRExpiresAt != nil {
		if booking.QRExpiresAt.After(now) {
			// Return existing valid token (Idempotency)
			return &dto.GenerateQRResponse{
				ID:          booking.ID,
				QRToken:     *booking.QRToken,
				QRExpiresAt: booking.QRExpiresAt.Format(time.RFC3339),
			}, nil
		}
	}

	// 4. Generate random token
	newToken := uuid.New().String()

	// 5. Calculate qr_expires_at (End of the booking date in UTC)
	// For simplicity, let's set it to 23:59:59 of the booking date.
	// Or we can just set it to end of today if booking is today.
	// Assuming the token is generated on the day of the booking.
	// If generated before, it expires at the end of the booking date.
	y, m, d := booking.Tanggal.Date()
	expiresAt := time.Date(y, m, d, 23, 59, 59, 0, time.UTC)

	if expiresAt.Before(now) {
		return nil, errors.New("cannot generate token for past booking date")
	}

	// 6. Update repository
	updatedBooking, err := s.bookingRepo.UpdateQRToken(ctx, booking.ID, newToken, expiresAt)
	if err != nil {
		return nil, err
	}
	if updatedBooking == nil {
		// Could be a race condition where someone else updated it, or it was cancelled
		return nil, errors.New("failed to generate token, status might have changed")
	}

	// 7. Return token
	return &dto.GenerateQRResponse{
		ID:          updatedBooking.ID,
		QRToken:     *updatedBooking.QRToken,
		QRExpiresAt: updatedBooking.QRExpiresAt.Format(time.RFC3339),
	}, nil
}

// CheckIn validates QR token and updates status to CHECKED_IN
func (s *BookingService) CheckIn(ctx context.Context, qrToken string) (*dto.CheckInResponse, error) {
	// 1. Dapatkan booking berdasarkan qrToken
	booking, err := s.bookingRepo.GetByQRToken(ctx, qrToken)
	if err != nil {
		return nil, err
	}

	// 2. Validasi: jika tidak ada = Invalid Token
	if booking == nil {
		return nil, errors.New("invalid QR token")
	}

	// 3. Validasi status: jika bukan BOOKED (misal sudah CHECKED_IN) = Token already used (BR-09)
	if booking.Status != "BOOKED" {
		return nil, errors.New("token already used or booking is not valid for check-in")
	}

	// 4. Validasi tanggal/waktu: jika NOW > qr_expires_at = Expired (BR-09)
	now := time.Now().UTC()
	if booking.QRExpiresAt == nil || booking.QRExpiresAt.Before(now) {
		// Update status to EXPIRED (optional, but good for tracking)
		_ = s.bookingRepo.UpdateStatus(ctx, booking.ID, "EXPIRED")
		return nil, errors.New("token expired")
	}

	// Make sure the booking date is today
	y1, m1, d1 := booking.Tanggal.Date()
	y2, m2, d2 := now.Date()
	if y1 != y2 || m1 != m2 || d1 != d2 {
		return nil, errors.New("check-in is only allowed on the scheduled date")
	}

	// 5. Update status ke CHECKED_IN
	err = s.bookingRepo.UpdateStatusCheckIn(ctx, booking.ID)
	if err != nil {
		return nil, err
	}

	// 6. Return response
	return &dto.CheckInResponse{
		BookingID: booking.ID,
		Status:    "CHECKED_IN",
		Message:   "Check-in successful",
	}, nil
}
