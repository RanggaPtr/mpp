package service

import (
	"context"
	"testing"
	"time"

	antrianDomain "github.com/ndollem/mpp/apps/api/internal/modules/mpp/antrian/domain"
	"github.com/ndollem/mpp/apps/api/internal/modules/mpp/loket/domain"
)

type mockLoketRepo struct {
	getLoketByIDFn         func(ctx context.Context, id string) (*domain.Loket, error)
	getNextAntrianFn       func(ctx context.Context, instansiID string) (*antrianDomain.Antrian, error)
	createServingSessionFn func(ctx context.Context, session *domain.ServingSession) error
}

func (m *mockLoketRepo) GetLoketByID(ctx context.Context, id string) (*domain.Loket, error) {
	if m.getLoketByIDFn != nil {
		return m.getLoketByIDFn(ctx, id)
	}
	return nil, nil
}
func (m *mockLoketRepo) GetNextAntrian(ctx context.Context, instansiID string) (*antrianDomain.Antrian, error) {
	if m.getNextAntrianFn != nil {
		return m.getNextAntrianFn(ctx, instansiID)
	}
	return nil, nil
}
func (m *mockLoketRepo) CreateServingSession(ctx context.Context, session *domain.ServingSession) error {
	if m.createServingSessionFn != nil {
		return m.createServingSessionFn(ctx, session)
	}
	return nil
}

type mockAntrianRepo struct {
	updateStatusCallFn func(ctx context.Context, id string, loketID string) error
}

func (m *mockAntrianRepo) UpdateStatusCall(ctx context.Context, id string, loketID string) error {
	if m.updateStatusCallFn != nil {
		return m.updateStatusCallFn(ctx, id, loketID)
	}
	return nil
}

func TestCallNext_Success(t *testing.T) {
	ctx := context.Background()

	loketRepo := &mockLoketRepo{
		getLoketByIDFn: func(ctx context.Context, id string) (*domain.Loket, error) {
			return &domain.Loket{
				ID:         id,
				InstansiID: "instansi-1",
				IsActive:   true,
			}, nil
		},
		getNextAntrianFn: func(ctx context.Context, instansiID string) (*antrianDomain.Antrian, error) {
			return &antrianDomain.Antrian{
				ID:         "antrian-1",
				Nomor:      "A-001",
				InstansiID: instansiID,
				Status:     antrianDomain.StatusWaiting,
			}, nil
		},
		createServingSessionFn: func(ctx context.Context, session *domain.ServingSession) error {
			session.ID = "session-1"
			session.StartedAt = time.Now()
			return nil
		},
	}

	antrianRepo := &mockAntrianRepo{
		updateStatusCallFn: func(ctx context.Context, id string, loketID string) error {
			return nil
		},
	}

	svc := NewLoketService(loketRepo, antrianRepo)

	resp, err := svc.CallNext(ctx, "loket-1")
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if resp.SessionID != "session-1" {
		t.Fatalf("expected session-1, got %v", resp.SessionID)
	}
	if resp.AntrianID != "antrian-1" {
		t.Fatalf("expected antrian-1, got %v", resp.AntrianID)
	}
}

func TestCallNext_NoOneWaiting(t *testing.T) {
	ctx := context.Background()

	loketRepo := &mockLoketRepo{
		getLoketByIDFn: func(ctx context.Context, id string) (*domain.Loket, error) {
			return &domain.Loket{
				ID:         id,
				InstansiID: "instansi-1",
				IsActive:   true,
			}, nil
		},
		getNextAntrianFn: func(ctx context.Context, instansiID string) (*antrianDomain.Antrian, error) {
			return nil, nil // No one waiting
		},
	}

	svc := NewLoketService(loketRepo, nil)

	_, err := svc.CallNext(ctx, "loket-1")
	if err == nil || err.Error() != "no one is waiting" {
		t.Fatalf("expected no one is waiting error, got %v", err)
	}
}
