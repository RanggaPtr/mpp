package service

import (
	"context"
	"errors"

	antrianDomain "github.com/ndollem/mpp/apps/api/internal/modules/mpp/antrian/domain"
	"github.com/ndollem/mpp/apps/api/internal/modules/mpp/loket/domain"
	"github.com/ndollem/mpp/apps/api/internal/modules/mpp/loket/dto"
)

type LoketRepository interface {
	GetLoketByID(ctx context.Context, id string) (*domain.Loket, error)
	GetNextAntrian(ctx context.Context, instansiID string) (*antrianDomain.Antrian, error)
	CreateServingSession(ctx context.Context, session *domain.ServingSession) error
}

type AntrianRepository interface {
	UpdateStatusCall(ctx context.Context, id string, loketID string) error
}

type LoketService struct {
	loketRepo   LoketRepository
	antrianRepo AntrianRepository
}

func NewLoketService(loketRepo LoketRepository, antrianRepo AntrianRepository) *LoketService {
	return &LoketService{
		loketRepo:   loketRepo,
		antrianRepo: antrianRepo,
	}
}

// CallNext calls the next waiting person in the queue for the loket's instansi
func (s *LoketService) CallNext(ctx context.Context, loketID string) (*dto.CallResponse, error) {
	// 1. Get Loket info to know InstansiID
	loket, err := s.loketRepo.GetLoketByID(ctx, loketID)
	if err != nil {
		return nil, err
	}
	if loket == nil || !loket.IsActive {
		return nil, errors.New("loket not found or inactive")
	}

	// 2. Find next antrian (WAITING status, FIFO by queued_at) with row lock
	antrian, err := s.loketRepo.GetNextAntrian(ctx, loket.InstansiID)
	if err != nil {
		return nil, err
	}
	if antrian == nil {
		return nil, errors.New("no one is waiting")
	}

	// 3. Update Antrian: Status = SERVING, LoketID = loketID, CalledAt = NOW
	err = s.antrianRepo.UpdateStatusCall(ctx, antrian.ID, loketID)
	if err != nil {
		return nil, err
	}

	// 4. Create ServingSession
	session := &domain.ServingSession{
		AntrianID: antrian.ID,
		LoketID:   loketID,
	}
	err = s.loketRepo.CreateServingSession(ctx, session)
	if err != nil {
		return nil, err
	}

	return &dto.CallResponse{
		SessionID:  session.ID,
		AntrianID:  antrian.ID,
		Nomor:      antrian.Nomor,
		InstansiID: antrian.InstansiID,
		LoketID:    loketID,
		CalledAt:   session.StartedAt,
	}, nil
}
