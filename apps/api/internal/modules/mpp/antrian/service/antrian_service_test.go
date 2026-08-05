package service

import (
	"context"
	"testing"

	"github.com/alicebob/miniredis/v2"
	goredis "github.com/redis/go-redis/v9"

	"github.com/ndollem/mpp/apps/api/internal/modules/mpp/antrian/domain"
	catalogDomain "github.com/ndollem/mpp/apps/api/internal/modules/mpp/catalog/domain"
)

type mockAntrianRepo struct {
	createFn func(ctx context.Context, a *domain.Antrian) error
}

func (m *mockAntrianRepo) Create(ctx context.Context, a *domain.Antrian) error {
	if m.createFn != nil {
		return m.createFn(ctx, a)
	}
	return nil
}

type mockCatalogRepo struct {
	getInstansiByIDFn func(ctx context.Context, id string) (*catalogDomain.Instansi, error)
}

func (m *mockCatalogRepo) GetInstansiByID(ctx context.Context, id string) (*catalogDomain.Instansi, error) {
	if m.getInstansiByIDFn != nil {
		return m.getInstansiByIDFn(ctx, id)
	}
	return nil, nil
}
func (m *mockCatalogRepo) ListInstansi(ctx context.Context, companyID string) ([]catalogDomain.Instansi, error) { return nil, nil }
func (m *mockCatalogRepo) ListLayananByInstansi(ctx context.Context, instansiID string) ([]catalogDomain.JenisLayanan, error) { return nil, nil }

func setupRedis(t *testing.T) (*miniredis.Miniredis, *goredis.Client) {
	s, err := miniredis.Run()
	if err != nil {
		t.Fatalf("failed to start miniredis: %v", err)
	}
	
	client := goredis.NewClient(&goredis.Options{
		Addr: s.Addr(),
	})
	
	return s, client
}

func TestGenerateNomorAntrian_Success(t *testing.T) {
	ctx := context.Background()
	
	s, redisClient := setupRedis(t)
	defer s.Close()
	defer redisClient.Close()

	antrianRepo := &mockAntrianRepo{
		createFn: func(ctx context.Context, a *domain.Antrian) error {
			a.ID = "antrian-123"
			return nil
		},
	}
	
	catalogRepo := &mockCatalogRepo{
		getInstansiByIDFn: func(ctx context.Context, id string) (*catalogDomain.Instansi, error) {
			return &catalogDomain.Instansi{
				ID:     id,
				Prefix: "A",
			}, nil
		},
	}
	
	svc := NewAntrianService(antrianRepo, catalogRepo, redisClient)
	
	bookingID := "booking-1"
	
	// Call 1
	resp1, err := svc.GenerateNomorAntrian(ctx, &bookingID, "pemohon-1", "instansi-1", "layanan-1", domain.SourceBooking)
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if resp1.Nomor != "A-001" {
		t.Fatalf("expected A-001, got %v", resp1.Nomor)
	}
	
	// Call 2
	resp2, err := svc.GenerateNomorAntrian(ctx, &bookingID, "pemohon-2", "instansi-1", "layanan-1", domain.SourceWalkIn)
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if resp2.Nomor != "A-002" {
		t.Fatalf("expected A-002, got %v", resp2.Nomor)
	}
}
