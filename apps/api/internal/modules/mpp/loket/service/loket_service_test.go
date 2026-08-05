package service

import (
	"context"
	"testing"
	"time"

	antrianDomain "github.com/ndollem/mpp/apps/api/internal/modules/mpp/antrian/domain"
	"github.com/ndollem/mpp/apps/api/internal/modules/mpp/loket/domain"
	"github.com/ndollem/mpp/apps/api/internal/modules/mpp/loket/dto"
)

type mockLoketRepo struct {
	getLoketByIDFn         func(ctx context.Context, id string) (*domain.Loket, error)
	getNextAntrianFn       func(ctx context.Context, instansiID string) (*antrianDomain.Antrian, error)
	createServingSessionFn func(ctx context.Context, session *domain.ServingSession) error
	getServingSessionByIDFn func(ctx context.Context, id string) (*domain.ServingSession, error)
	finishServingSessionFn  func(ctx context.Context, id, outcome string) error
	updateLoketIdleFn       func(ctx context.Context, id string) error
	getActiveCallsFn        func(ctx context.Context) ([]*dto.ActiveCall, error)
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
func (m *mockLoketRepo) GetServingSessionByID(ctx context.Context, id string) (*domain.ServingSession, error) {
	if m.getServingSessionByIDFn != nil {
		return m.getServingSessionByIDFn(ctx, id)
	}
	return nil, nil
}
func (m *mockLoketRepo) FinishServingSession(ctx context.Context, id, outcome string) error {
	if m.finishServingSessionFn != nil {
		return m.finishServingSessionFn(ctx, id, outcome)
	}
	return nil
}
func (m *mockLoketRepo) UpdateLoketIdle(ctx context.Context, id string) error {
	if m.updateLoketIdleFn != nil {
		return m.updateLoketIdleFn(ctx, id)
	}
	return nil
}
func (m *mockLoketRepo) GetActiveCalls(ctx context.Context) ([]*dto.ActiveCall, error) {
	if m.getActiveCallsFn != nil {
		return m.getActiveCallsFn(ctx)
	}
	return nil, nil
}

type mockAntrianRepo struct {
	updateStatusCallFn func(ctx context.Context, id string, loketID string) error
	updateStatusDoneFn func(ctx context.Context, id, status string) error
}

func (m *mockAntrianRepo) UpdateStatusCall(ctx context.Context, id string, loketID string) error {
	if m.updateStatusCallFn != nil {
		return m.updateStatusCallFn(ctx, id, loketID)
	}
	return nil
}
func (m *mockAntrianRepo) UpdateStatusDone(ctx context.Context, id, status string) error {
	if m.updateStatusDoneFn != nil {
		return m.updateStatusDoneFn(ctx, id, status)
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

func TestFinish_Success(t *testing.T) {
	ctx := context.Background()

	loketRepo := &mockLoketRepo{
		getServingSessionByIDFn: func(ctx context.Context, id string) (*domain.ServingSession, error) {
			return &domain.ServingSession{
				ID:        id,
				AntrianID: "antrian-1",
				LoketID:   "loket-1",
				StartedAt: time.Now(),
			}, nil
		},
		finishServingSessionFn: func(ctx context.Context, id, outcome string) error {
			return nil
		},
		updateLoketIdleFn: func(ctx context.Context, id string) error {
			return nil
		},
	}

	antrianRepo := &mockAntrianRepo{
		updateStatusDoneFn: func(ctx context.Context, id, status string) error {
			return nil
		},
	}

	svc := NewLoketService(loketRepo, antrianRepo)

	req := dto.FinishRequest{
		SessionID: "session-1",
		Outcome:   "DONE",
	}

	err := svc.Finish(ctx, req)
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
}

func TestGetActiveCalls_Success(t *testing.T) {
	ctx := context.Background()
	loketRepo := &mockLoketRepo{
		getActiveCallsFn: func(ctx context.Context) ([]*dto.ActiveCall, error) {
			return []*dto.ActiveCall{
				{
					AntrianID: "a1",
					Nomor:     "A-001",
				},
			}, nil
		},
	}
	svc := NewLoketService(loketRepo, nil)
	calls, err := svc.GetActiveCalls(ctx)
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if len(calls) != 1 || calls[0].Nomor != "A-001" {
		t.Fatalf("expected A-001, got %v", calls)
	}
}
