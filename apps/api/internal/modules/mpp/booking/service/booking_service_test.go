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
