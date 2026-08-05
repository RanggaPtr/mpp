package service

import (
	"context"
	"fmt"
	"time"

	goredis "github.com/redis/go-redis/v9"

	"github.com/ndollem/mpp/apps/api/internal/modules/mpp/antrian/domain"
	"github.com/ndollem/mpp/apps/api/internal/modules/mpp/antrian/dto"
	catalogDomain "github.com/ndollem/mpp/apps/api/internal/modules/mpp/catalog/domain"
)

type AntrianRepository interface {
	Create(ctx context.Context, a *domain.Antrian) error
}

type CatalogRepository interface {
	GetInstansiByID(ctx context.Context, id string) (*catalogDomain.Instansi, error)
}

type AntrianService struct {
	repo        AntrianRepository
	catalogRepo CatalogRepository
	redisClient *goredis.Client
}

func NewAntrianService(repo AntrianRepository, catalogRepo CatalogRepository, redisClient *goredis.Client) *AntrianService {
	return &AntrianService{
		repo:        repo,
		catalogRepo: catalogRepo,
		redisClient: redisClient,
	}
}

// GenerateNomorAntrian generates a queue number and saves it
func (s *AntrianService) GenerateNomorAntrian(ctx context.Context, bookingID *string, pemohonID, instansiID, layananID string, source domain.AntrianSource) (*dto.GenerateAntrianResponse, error) {
	// 1. Get Instansi to get prefix
	instansi, err := s.catalogRepo.GetInstansiByID(ctx, instansiID)
	if err != nil {
		return nil, err
	}
	if instansi == nil {
		return nil, fmt.Errorf("instansi not found")
	}

	prefix := instansi.Prefix
	if prefix == "" {
		prefix = "Q" // Fallback
	}

	now := time.Now().UTC() // Always use UTC for logic, presentation can vary
	dateStr := now.Format("2006-01-02")
	
	// 2. Generate sequence number from Redis (Atomic)
	redisKey := fmt.Sprintf("mpp:seq:%s:%s", layananID, dateStr)
	seq, err := s.redisClient.Incr(ctx, redisKey).Result()
	if err != nil {
		return nil, fmt.Errorf("failed to generate queue number: %w", err)
	}

	// If it's the first sequence of the day, set expiration to 24h
	if seq == 1 {
		s.redisClient.Expire(ctx, redisKey, 24*time.Hour)
	}

	// 3. Format queue number
	nomor := fmt.Sprintf("%s-%03d", prefix, seq)

	// 4. Build and save Antrian
	a := &domain.Antrian{
		BookingID:      bookingID,
		PemohonID:      pemohonID,
		InstansiID:     instansiID,
		JenisLayananID: layananID,
		Nomor:          nomor,
		NomorSeq:       int(seq),
		QueueDate:      now, // Just the date part technically, but DB is DATE
		Source:         source,
		Status:         domain.StatusWaiting,
	}

	err = s.repo.Create(ctx, a)
	if err != nil {
		// Log error, but note that the sequence number is already consumed
		return nil, fmt.Errorf("failed to save antrian: %w", err)
	}

	// 5. Return response
	return &dto.GenerateAntrianResponse{
		AntrianID:      a.ID,
		Nomor:          a.Nomor,
		InstansiID:     a.InstansiID,
		JenisLayananID: a.JenisLayananID,
		Status:         string(a.Status),
		QueuedAt:       a.QueuedAt,
	}, nil
}
