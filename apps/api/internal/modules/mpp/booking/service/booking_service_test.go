package service

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/ndollem/mpp/apps/api/internal/modules/mpp/booking/domain"
	"github.com/ndollem/mpp/apps/api/internal/modules/mpp/booking/dto"
	catalogDomain "github.com/ndollem/mpp/apps/api/internal/modules/mpp/catalog/domain"
)

// MockBookingRepo
type mockBookingRepo struct {
	createFn       func(ctx context.Context, b *domain.Booking) error
	getByIDFn      func(ctx context.Context, id string) (*domain.Booking, error)
	updateStatusFn func(ctx context.Context, id, status string) error
	updateQRTokenFn func(ctx context.Context, id string, token string, expiresAt time.Time) (*domain.Booking, error)
	getByQRTokenFn func(ctx context.Context, token string) (*domain.Booking, error)
	updateStatusCheckInFn func(ctx context.Context, id string) error
}

func (m *mockBookingRepo) Create(ctx context.Context, b *domain.Booking) error {
	return m.createFn(ctx, b)
}
func (m *mockBookingRepo) GetByID(ctx context.Context, id string) (*domain.Booking, error) {
	return m.getByIDFn(ctx, id)
}
func (m *mockBookingRepo) UpdateStatus(ctx context.Context, id, status string) error {
	return m.updateStatusFn(ctx, id, status)
}
func (m *mockBookingRepo) UpdateQRToken(ctx context.Context, id string, token string, expiresAt time.Time) (*domain.Booking, error) {
	return m.updateQRTokenFn(ctx, id, token, expiresAt)
}
func (m *mockBookingRepo) GetByQRToken(ctx context.Context, token string) (*domain.Booking, error) {
	return m.getByQRTokenFn(ctx, token)
}
func (m *mockBookingRepo) UpdateStatusCheckIn(ctx context.Context, id string) error {
	return m.updateStatusCheckInFn(ctx, id)
}

// MockKuotaRepo
type mockKuotaRepo struct {
	checkAvailabilityFn    func(ctx context.Context, instansiID, layananID string, date string) (*domain.KuotaBooking, error)
	atomicIncrementKuotaFn func(ctx context.Context, instansiID, layananID string, date string) (*domain.KuotaBooking, error)
	decrementKuotaFn       func(ctx context.Context, instansiID, layananID string, date string) error
}

func (m *mockKuotaRepo) CheckAvailability(ctx context.Context, instansiID, layananID string, date string) (*domain.KuotaBooking, error) {
	return m.checkAvailabilityFn(ctx, instansiID, layananID, date)
}
func (m *mockKuotaRepo) AtomicIncrementKuota(ctx context.Context, instansiID, layananID string, date string) (*domain.KuotaBooking, error) {
	return m.atomicIncrementKuotaFn(ctx, instansiID, layananID, date)
}
func (m *mockKuotaRepo) DecrementKuota(ctx context.Context, instansiID, layananID string, date string) error {
	return m.decrementKuotaFn(ctx, instansiID, layananID, date)
}

// MockPemohonRepo
type mockPemohonRepo struct {
	upsertByPhoneFn func(ctx context.Context, p *domain.Pemohon) error
}

func (m *mockPemohonRepo) UpsertByPhone(ctx context.Context, p *domain.Pemohon) error {
	return m.upsertByPhoneFn(ctx, p)
}

// MockCatalogRepo
type mockCatalogRepo struct {
	getInstansiByIDFn       func(ctx context.Context, id string) (*catalogDomain.Instansi, error)
	listLayananByInstansiFn func(ctx context.Context, instansiID string) ([]catalogDomain.JenisLayanan, error)
}

func (m *mockCatalogRepo) ListInstansi(ctx context.Context, companyID string) ([]catalogDomain.Instansi, error) {
	return nil, nil
}
func (m *mockCatalogRepo) GetInstansiByID(ctx context.Context, id string) (*catalogDomain.Instansi, error) {
	return m.getInstansiByIDFn(ctx, id)
}
func (m *mockCatalogRepo) ListLayananByInstansi(ctx context.Context, instansiID string) ([]catalogDomain.JenisLayanan, error) {
	return m.listLayananByInstansiFn(ctx, instansiID)
}

func TestCreateBooking_Success(t *testing.T) {
	ctx := context.Background()

	catRepo := &mockCatalogRepo{
		getInstansiByIDFn: func(ctx context.Context, id string) (*catalogDomain.Instansi, error) {
			return &catalogDomain.Instansi{ID: id, Name: "Instansi A", IsActive: true}, nil
		},
		listLayananByInstansiFn: func(ctx context.Context, instansiID string) ([]catalogDomain.JenisLayanan, error) {
			return []catalogDomain.JenisLayanan{
				{ID: "layanan-1", InstansiID: instansiID, Name: "Layanan 1", IsActive: true},
			}, nil
		},
	}

	kuotaRepo := &mockKuotaRepo{
		atomicIncrementKuotaFn: func(ctx context.Context, instansiID, layananID, date string) (*domain.KuotaBooking, error) {
			return &domain.KuotaBooking{ID: "kuota-1"}, nil
		},
	}

	pemohonRepo := &mockPemohonRepo{
		upsertByPhoneFn: func(ctx context.Context, p *domain.Pemohon) error {
			p.ID = "pemohon-1"
			return nil
		},
	}

	bookingRepo := &mockBookingRepo{
		createFn: func(ctx context.Context, b *domain.Booking) error {
			b.ID = "booking-1"
			return nil
		},
	}

	svc := NewBookingService(bookingRepo, kuotaRepo, pemohonRepo, catRepo)

	futureDate := time.Now().AddDate(0, 0, 1).Format("2006-01-02")
	req := dto.CreateBookingRequest{
		Name:           "Budi",
		Phone:          "08123456789",
		InstansiID:     "instansi-1",
		JenisLayananID: "layanan-1",
		Tanggal:        futureDate,
	}

	resp, err := svc.CreateBooking(ctx, req)
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if resp == nil || resp.ID != "booking-1" {
		t.Fatalf("expected booking-1, got %v", resp)
	}
}

func TestCreateBooking_QuotaFull(t *testing.T) {
	ctx := context.Background()

	catRepo := &mockCatalogRepo{
		getInstansiByIDFn: func(ctx context.Context, id string) (*catalogDomain.Instansi, error) {
			return &catalogDomain.Instansi{ID: id, Name: "Instansi A", IsActive: true}, nil
		},
		listLayananByInstansiFn: func(ctx context.Context, instansiID string) ([]catalogDomain.JenisLayanan, error) {
			return []catalogDomain.JenisLayanan{
				{ID: "layanan-1", InstansiID: instansiID, Name: "Layanan 1", IsActive: true},
			}, nil
		},
	}

	kuotaRepo := &mockKuotaRepo{
		atomicIncrementKuotaFn: func(ctx context.Context, instansiID, layananID, date string) (*domain.KuotaBooking, error) {
			return nil, errors.New("pgx: no rows in result set")
		},
	}

	svc := NewBookingService(nil, kuotaRepo, nil, catRepo)

	futureDate := time.Now().AddDate(0, 0, 1).Format("2006-01-02")
	req := dto.CreateBookingRequest{
		Name:           "Budi",
		Phone:          "08123456789",
		InstansiID:     "instansi-1",
		JenisLayananID: "layanan-1",
		Tanggal:        futureDate,
	}

	_, err := svc.CreateBooking(ctx, req)
	if err == nil {
		t.Fatalf("expected error QUOTA_FULL")
	}
	if err.Error() != "QUOTA_FULL" {
		t.Fatalf("expected QUOTA_FULL, got %v", err)
	}
}

func TestCreateBooking_PastDate(t *testing.T) {
	ctx := context.Background()
	svc := NewBookingService(nil, nil, nil, nil)
	
	pastDate := time.Now().AddDate(0, 0, -1).Format("2006-01-02")
	req := dto.CreateBookingRequest{
		Name:           "Budi",
		Phone:          "08123456789",
		InstansiID:     "instansi-1",
		JenisLayananID: "layanan-1",
		Tanggal:        pastDate,
	}

	_, err := svc.CreateBooking(ctx, req)
	if err == nil {
		t.Fatalf("expected error past date")
	}
}

func TestGenerateQRToken_Success(t *testing.T) {
	ctx := context.Background()

	futureDate := time.Now().UTC().AddDate(0, 0, 1)

	bookingRepo := &mockBookingRepo{
		getByIDFn: func(ctx context.Context, id string) (*domain.Booking, error) {
			return &domain.Booking{
				ID:      id,
				Status:  "BOOKED",
				Tanggal: futureDate,
			}, nil
		},
		updateQRTokenFn: func(ctx context.Context, id string, token string, expiresAt time.Time) (*domain.Booking, error) {
			return &domain.Booking{
				ID:          id,
				Status:      "BOOKED",
				QRToken:     &token,
				QRExpiresAt: &expiresAt,
			}, nil
		},
	}

	svc := NewBookingService(bookingRepo, nil, nil, nil)

	resp, err := svc.GenerateQRToken(ctx, "booking-1")
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if resp == nil || resp.QRToken == "" {
		t.Fatalf("expected QR token to be generated")
	}
}

func TestGenerateQRToken_NotBooked(t *testing.T) {
	ctx := context.Background()

	bookingRepo := &mockBookingRepo{
		getByIDFn: func(ctx context.Context, id string) (*domain.Booking, error) {
			return &domain.Booking{
				ID:     id,
				Status: "CANCELLED",
			}, nil
		},
	}

	svc := NewBookingService(bookingRepo, nil, nil, nil)

	_, err := svc.GenerateQRToken(ctx, "booking-1")
	if err == nil {
		t.Fatalf("expected error for non-BOOKED status")
	}
	if err.Error() != "only BOOKED status can generate QR token" {
		t.Fatalf("expected only BOOKED status error, got %v", err)
	}
}

func TestGenerateQRToken_AlreadyExists(t *testing.T) {
	ctx := context.Background()

	futureDate := time.Now().UTC().AddDate(0, 0, 1)
	existingToken := "existing-token"
	
	bookingRepo := &mockBookingRepo{
		getByIDFn: func(ctx context.Context, id string) (*domain.Booking, error) {
			return &domain.Booking{
				ID:          id,
				Status:      "BOOKED",
				QRToken:     &existingToken,
				QRExpiresAt: &futureDate,
			}, nil
		},
	}

	svc := NewBookingService(bookingRepo, nil, nil, nil)

	resp, err := svc.GenerateQRToken(ctx, "booking-1")
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if resp == nil || resp.QRToken != existingToken {
		t.Fatalf("expected existing token to be returned")
	}
}

func TestCheckIn_Success(t *testing.T) {
	ctx := context.Background()

	now := time.Now().UTC()
	futureDate := now.AddDate(0, 0, 1) // Just for QRExpiresAt
	token := "valid-token"

	bookingRepo := &mockBookingRepo{
		getByQRTokenFn: func(ctx context.Context, token string) (*domain.Booking, error) {
			return &domain.Booking{
				ID:          "booking-1",
				Status:      "BOOKED",
				Tanggal:     now,
				QRToken:     &token,
				QRExpiresAt: &futureDate,
			}, nil
		},
		updateStatusCheckInFn: func(ctx context.Context, id string) error {
			return nil
		},
	}

	svc := NewBookingService(bookingRepo, nil, nil, nil)

	resp, err := svc.CheckIn(ctx, token)
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if resp == nil || resp.Status != "CHECKED_IN" {
		t.Fatalf("expected CHECKED_IN status, got %v", resp)
	}
}

func TestCheckIn_InvalidToken(t *testing.T) {
	ctx := context.Background()

	bookingRepo := &mockBookingRepo{
		getByQRTokenFn: func(ctx context.Context, token string) (*domain.Booking, error) {
			return nil, nil // Not found
		},
	}

	svc := NewBookingService(bookingRepo, nil, nil, nil)

	_, err := svc.CheckIn(ctx, "invalid")
	if err == nil || err.Error() != "invalid QR token" {
		t.Fatalf("expected invalid QR token error, got %v", err)
	}
}

func TestCheckIn_AlreadyUsed(t *testing.T) {
	ctx := context.Background()

	bookingRepo := &mockBookingRepo{
		getByQRTokenFn: func(ctx context.Context, token string) (*domain.Booking, error) {
			return &domain.Booking{
				ID:     "booking-1",
				Status: "CHECKED_IN",
			}, nil
		},
	}

	svc := NewBookingService(bookingRepo, nil, nil, nil)

	_, err := svc.CheckIn(ctx, "used-token")
	if err == nil || err.Error() != "token already used or booking is not valid for check-in" {
		t.Fatalf("expected token already used error, got %v", err)
	}
}

func TestCheckIn_Expired(t *testing.T) {
	ctx := context.Background()

	pastDate := time.Now().UTC().AddDate(0, 0, -1)
	token := "expired-token"

	bookingRepo := &mockBookingRepo{
		getByQRTokenFn: func(ctx context.Context, token string) (*domain.Booking, error) {
			return &domain.Booking{
				ID:          "booking-1",
				Status:      "BOOKED",
				Tanggal:     time.Now().UTC(),
				QRToken:     &token,
				QRExpiresAt: &pastDate,
			}, nil
		},
		updateStatusFn: func(ctx context.Context, id, status string) error {
			return nil
		},
	}

	svc := NewBookingService(bookingRepo, nil, nil, nil)

	_, err := svc.CheckIn(ctx, token)
	if err == nil || err.Error() != "token expired" {
		t.Fatalf("expected token expired error, got %v", err)
	}
}

func TestCheckIn_WrongDate(t *testing.T) {
	ctx := context.Background()

	tomorrow := time.Now().UTC().AddDate(0, 0, 1)
	futureDate := time.Now().UTC().AddDate(0, 0, 2)
	token := "future-token"

	bookingRepo := &mockBookingRepo{
		getByQRTokenFn: func(ctx context.Context, token string) (*domain.Booking, error) {
			return &domain.Booking{
				ID:          "booking-1",
				Status:      "BOOKED",
				Tanggal:     tomorrow,
				QRToken:     &token,
				QRExpiresAt: &futureDate,
			}, nil
		},
	}

	svc := NewBookingService(bookingRepo, nil, nil, nil)

	_, err := svc.CheckIn(ctx, token)
	if err == nil || err.Error() != "check-in is only allowed on the scheduled date" {
		t.Fatalf("expected wrong date error, got %v", err)
	}
}
